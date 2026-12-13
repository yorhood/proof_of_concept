package controller

import (
	"context"

	"k8s.io/apimachinery/pkg/runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"

	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/util/intstr"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/controller/controllerutil"
	logf "sigs.k8s.io/controller-runtime/pkg/log"

	appsv1alpha1 "github.com/yorhood/k8s-operator-webapp/02-scaffolding-crd/api/v1alpha1"
)

// containerName is the name of the single container run in each pod.
const containerName = "webapp"

// WebAppReconciler reconciles a WebApp object
type WebAppReconciler struct {
	client.Client
	Scheme *runtime.Scheme
}

// RBAC markers.
//
// `make manifests` turns these comments into config/rbac/role.yaml (a ClusterRole).
// When the operator runs INSIDE the cluster it only has the permissions listed here:
// any API call outside this list is rejected with "forbidden".
// (With `make run` you use your own kubeconfig, so you never noticed.)
//
// Principle of least privilege: we only ask for what the code really does.

// Our own resource: read it, and write its status.
// +kubebuilder:rbac:groups=apps.yorhood.com,resources=webapps,verbs=get;list;watch;create;update;patch;delete
// +kubebuilder:rbac:groups=apps.yorhood.com,resources=webapps/status,verbs=get;update;patch

// "webapps/finalizers: update" is required by SetControllerReference. The owner
// reference is written with blockOwnerDeletion=true, and the API server only accepts
// it if the client may update the finalizers of the owner (admission plugin
// OwnerReferencesPermissionEnforcement, enabled on many clusters, e.g. OpenShift).
// +kubebuilder:rbac:groups=apps.yorhood.com,resources=webapps/finalizers,verbs=update

// Children: get/list/watch feed the cache used by Owns(); create/update/patch are used
// by CreateOrUpdate. There is no "delete": child cleanup is done by the Kubernetes
// garbage collector thanks to the owner references, not by the operator.
// +kubebuilder:rbac:groups=apps,resources=deployments,verbs=get;list;watch;create;update;patch
// +kubebuilder:rbac:groups="",resources=services,verbs=get;list;watch;create;update;patch

// Reconcile drives the cluster toward the state described by a WebApp.
//
// It is idempotent and level-based (see step 03), triggered by events on the WebApp
// AND on the Deployment and Service it owns (see step 04), and it reports what it
// observed in WebApp.status.

func (r *WebAppReconciler) Reconcile(ctx context.Context, req ctrl.Request) (ctrl.Result, error) {
	log := logf.FromContext(ctx)

	// 1. Fetch the WebApp.
	// Thanks to Owns(), req may come from a child event: controller-runtime has
	// already mapped the Deployment/Service back to its owner WebApp for us.
	var webapp appsv1alpha1.WebApp
	if err := r.Get(ctx, req.NamespacedName, &webapp); err != nil {
		if apierrors.IsNotFound(err) {
			// Deleted: nothing to clean up. The children carry an owner
			// reference, so the Kubernetes garbage collector removes them.
			log.Info("WebApp not found, probably deleted: nothing to do")
			return ctrl.Result{}, nil
		}
		return ctrl.Result{}, err
	}

	// 2. Make sure the Deployment matches the spec.
	deploy, err := r.reconcileDeployment(ctx, &webapp)
	if err != nil {
		return ctrl.Result{}, err
	}

	// 3. Make sure the Service matches the spec.
	if err := r.reconcileService(ctx, &webapp); err != nil {
		return ctrl.Result{}, err
	}

	// 4. Report the observed state in WebApp.status.
	if err := r.updateStatus(ctx, &webapp, deploy); err != nil {
		return ctrl.Result{}, err
	}

	return ctrl.Result{}, nil
}

// reconcileDeployment creates the Deployment if it is missing, or updates it
// if it drifted from the WebApp spec. It returns the Deployment as last seen
// on the API server, so the caller can read its status.
func (r *WebAppReconciler) reconcileDeployment(ctx context.Context, webapp *appsv1alpha1.WebApp) (*appsv1.Deployment, error) {
	log := logf.FromContext(ctx)

	deploy := &appsv1.Deployment{
		ObjectMeta: metav1.ObjectMeta{
			Name:      webapp.Name,
			Namespace: webapp.Namespace,
		},
	}

	op, err := controllerutil.CreateOrUpdate(ctx, r.Client, deploy, func() error {
		labels := labelsFor(webapp)

		replicas := int32(1)
		if webapp.Spec.Replicas != nil {
			replicas = *webapp.Spec.Replicas
		}

		deploy.Labels = labels
		deploy.Spec.Replicas = &replicas

		// The selector is immutable: derived from the WebApp name only.
		deploy.Spec.Selector = &metav1.LabelSelector{MatchLabels: labels}
		deploy.Spec.Template.Labels = labels

		// Edit the existing container instead of replacing the slice, to keep
		// the defaults filled by the API server (no false diff, no useless update).
		if len(deploy.Spec.Template.Spec.Containers) == 0 {
			deploy.Spec.Template.Spec.Containers = []corev1.Container{{}}
		}
		container := &deploy.Spec.Template.Spec.Containers[0]
		container.Name = containerName
		container.Image = webapp.Spec.Image
		container.Ports = []corev1.ContainerPort{{
			ContainerPort: webapp.Spec.Port,
			Protocol:      corev1.ProtocolTCP,
		}}

		// Owner reference: garbage collection, event mapping for Owns(),
		// and protection against two controllers owning the same object.
		return controllerutil.SetControllerReference(webapp, deploy, r.Scheme)
	})
	if err != nil {
		return nil, err
	}

	log.Info("Deployment reconciled", "deployment", deploy.Name, "operation", op)
	return deploy, nil
}

// reconcileService creates the Service if it is missing, or updates it
// if it drifted from the WebApp spec.
func (r *WebAppReconciler) reconcileService(ctx context.Context, webapp *appsv1alpha1.WebApp) error {
	log := logf.FromContext(ctx)

	svc := &corev1.Service{
		ObjectMeta: metav1.ObjectMeta{
			Name:      webapp.Name,
			Namespace: webapp.Namespace,
		},
	}

	op, err := controllerutil.CreateOrUpdate(ctx, r.Client, svc, func() error {
		labels := labelsFor(webapp)

		svc.Labels = labels

		// Never touch spec.clusterIP: assigned by the API server and immutable.
		svc.Spec.Type = corev1.ServiceTypeClusterIP
		svc.Spec.Selector = labels
		svc.Spec.Ports = []corev1.ServicePort{{
			Name:       "http",
			Port:       webapp.Spec.Port,
			TargetPort: intstr.FromInt32(webapp.Spec.Port),
			Protocol:   corev1.ProtocolTCP,
		}}

		// Same owner reference as for the Deployment.
		return controllerutil.SetControllerReference(webapp, svc, r.Scheme)
	})
	if err != nil {
		return err
	}

	log.Info("Service reconciled", "service", svc.Name, "operation", op)
	return nil
}

// updateStatus copies what the Deployment reports into WebApp.status.
// The status is OBSERVED state: it is computed from the cluster, never from the spec.
func (r *WebAppReconciler) updateStatus(ctx context.Context, webapp *appsv1alpha1.WebApp, deploy *appsv1.Deployment) error {
	// Keep a copy of the object before modification: the patch is computed
	// as the diff between this copy and the modified object.
	base := webapp.DeepCopy()

	webapp.Status.AvailableReplicas = deploy.Status.AvailableReplicas
	webapp.Status.Ready = isDeploymentReady(deploy)

	// Only write when something changed. A status write triggers a new event
	// on the WebApp (and so a new reconciliation): without this guard we would
	// loop forever on no-op updates.
	if webapp.Status == base.Status {
		return nil
	}

	// A merge patch on the /status subresource sends only the changed fields.
	// Unlike Update(), it cannot fail with a "conflict" error when the
	// WebApp was modified by someone else since we read it.
	return r.Status().Patch(ctx, webapp, client.MergeFrom(base))
}


// isDeploymentReady tells whether the Deployment has fully converged on the
// current spec. Checking only availableReplicas is not enough:
//   - during a rollout with a broken image, the OLD pods stay available, so
//     availableReplicas would equal the desired count while the new version is stuck;
//   - right after a spec change, the Deployment controller has not updated
//     the status yet (observedGeneration < generation).
func isDeploymentReady(deploy *appsv1.Deployment) bool {
	desired := int32(1)
	if deploy.Spec.Replicas != nil {
		desired = *deploy.Spec.Replicas
	}

	return deploy.Status.ObservedGeneration >= deploy.Generation &&
		deploy.Status.UpdatedReplicas == desired &&
		deploy.Status.AvailableReplicas == desired
}

// labelsFor returns the labels shared by the Deployment, its pods and the Service.
// The Service selector and the Deployment selector use the same set, which is
// what links the Service to the pods.
func labelsFor(webapp *appsv1alpha1.WebApp) map[string]string {
	return map[string]string{
		"app.kubernetes.io/name":       "webapp",
		"app.kubernetes.io/instance":   webapp.Name,
		"app.kubernetes.io/managed-by": "webapp-operator",
	}
}

// SetupWithManager sets up the controller with the Manager.
//   - For():  primary resource. Any change on a WebApp enqueues a request.
//   - Owns(): secondary resources. Any change on a Deployment or Service whose
//     controller owner is a WebApp enqueues a request for THAT WebApp
//     (found through the owner reference). This is what makes self-healing work:
//     delete or edit a child by hand, and the operator reacts within milliseconds.
//     It also fires when the Deployment status changes, which keeps
//     WebApp.status up to date.
func (r *WebAppReconciler) SetupWithManager(mgr ctrl.Manager) error {
	return ctrl.NewControllerManagedBy(mgr).
		For(&appsv1alpha1.WebApp{}).
		Owns(&appsv1.Deployment{}).
		Owns(&corev1.Service{}).
		Named("webapp").
		Complete(r)
}
