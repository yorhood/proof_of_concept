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

// +kubebuilder:rbac:groups=apps.yorhood.com,resources=webapps,verbs=get;list;watch;create;update;patch;delete
// +kubebuilder:rbac:groups=apps.yorhood.com,resources=webapps/status,verbs=get;update;patch
// +kubebuilder:rbac:groups=apps.yorhood.com,resources=webapps/finalizers,verbs=update

// Reconcile is part of the main kubernetes reconciliation loop which aims to
// move the current state of the cluster closer to the desired state.
// TODO(user): Modify the Reconcile function to compare the state specified by
// the WebApp object against the actual cluster state, and then
// perform operations to make the cluster state reflect the state specified by
// the user.
//
// For more details, check Reconcile and its Result here:
// - https://pkg.go.dev/sigs.k8s.io/controller-runtime@v0.25.0/pkg/reconcile
func (r *WebAppReconciler) Reconcile(ctx context.Context, req ctrl.Request) (ctrl.Result, error) {
	log := logf.FromContext(ctx)

	// 1. Fetch the WebApp that triggered this reconciliation.
	var webapp appsv1alpha1.WebApp
	if err := r.Get(ctx, req.NamespacedName, &webapp); err != nil {
		if apierrors.IsNotFound(err) {
			// The object was deleted between the event and now: nothing to do.
			// Returning nil (not the error) avoids a pointless retry.
			log.Info("WebApp not found, probably deleted: nothing to do")
			return ctrl.Result{}, nil
		}
		// Any other error (API server unreachable...): returning it makes
		// controller-runtime retry with exponential backoff.
		return ctrl.Result{}, err
	}

	// 2. Make sure the Deployment matches the spec.
	if err := r.reconcileDeployment(ctx, &webapp); err != nil {
		return ctrl.Result{}, err
	}

	// 3. Make sure the Service matches the spec.
	if err := r.reconcileService(ctx, &webapp); err != nil {
		return ctrl.Result{}, err
	}

	// Empty result = success, no requeue. We will be called again on the
	// next WebApp event.
	return ctrl.Result{}, nil
}

// reconcileDeployment creates the Deployment if it is missing, or updates it
// if it drifted from the WebApp spec.
func (r *WebAppReconciler) reconcileDeployment(ctx context.Context, webapp *appsv1alpha1.WebApp) error {
	log := logf.FromContext(ctx)

	// Only identity (name + namespace) is set here. Everything else is filled
	// in the mutate function below.
	deploy := &appsv1.Deployment{
		ObjectMeta: metav1.ObjectMeta{
			Name:      webapp.Name,
			Namespace: webapp.Namespace,
		},
	}

	// CreateOrUpdate does: GET -> mutate -> CREATE (if not found) or UPDATE
	// (only if the object actually changed). If nothing changed, no write
	// is sent to the API server and the result is OperationResultNone.
	op, err := controllerutil.CreateOrUpdate(ctx, r.Client, deploy, func() error {
		labels := labelsFor(webapp)

		// Replicas is a pointer: nil means "not set". The CRD default (1)
		// normally fills it, but we stay defensive.
		replicas := int32(1)
		if webapp.Spec.Replicas != nil {
			replicas = *webapp.Spec.Replicas
		}

		deploy.Labels = labels
		deploy.Spec.Replicas = &replicas

		// The selector is immutable on a Deployment: it must never change
		// after creation. Our labels are derived from the WebApp name, which
		// is itself immutable, so this value is always the same.
		deploy.Spec.Selector = &metav1.LabelSelector{MatchLabels: labels}
		deploy.Spec.Template.Labels = labels

		// IMPORTANT: we only set the fields we own, and we edit the existing
		// container instead of replacing the whole slice. Replacing it would
		// wipe the defaults added by the API server (imagePullPolicy,
		// terminationMessagePath...) and produce a useless update on every
		// reconciliation, which would break idempotence.
		if len(deploy.Spec.Template.Spec.Containers) == 0 {
			deploy.Spec.Template.Spec.Containers = []corev1.Container{{}}
		}
		container := &deploy.Spec.Template.Spec.Containers[0]
		container.Name = containerName
		container.Image = webapp.Spec.Image
		container.Ports = []corev1.ContainerPort{{
			ContainerPort: webapp.Spec.Port,
			Protocol:      corev1.ProtocolTCP, // explicit = same as the server default, so no false diff
		}}

		// NOTE (step 04): this is where we will call
		// controllerutil.SetControllerReference(webapp, deploy, r.Scheme)
		// so that the Deployment is garbage-collected with the WebApp.
		return nil
	})
	if err != nil {
		return err
	}

	// op is one of: created / updated / unchanged.
	log.Info("Deployment reconciled", "deployment", deploy.Name, "operation", op)
	return nil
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

		// We never touch spec.clusterIP: it is assigned by the API server and
		// immutable. Overwriting it would make every update fail.
		svc.Spec.Type = corev1.ServiceTypeClusterIP
		svc.Spec.Selector = labels
		svc.Spec.Ports = []corev1.ServicePort{{
			Name:       "http",
			Port:       webapp.Spec.Port,
			TargetPort: intstr.FromInt32(webapp.Spec.Port),
			Protocol:   corev1.ProtocolTCP,
		}}

		// NOTE (step 04): SetControllerReference will be added here too.
		return nil
	})
	if err != nil {
		return err
	}

	log.Info("Service reconciled", "service", svc.Name, "operation", op)
	return nil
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
// For() declares the primary resource: any change on a WebApp enqueues a request.
// Owns() will be added in step 04 so that changes on the Deployment and the
// Service also trigger a reconciliation (self-healing).
func (r *WebAppReconciler) SetupWithManager(mgr ctrl.Manager) error {
	return ctrl.NewControllerManagedBy(mgr).
		For(&appsv1alpha1.WebApp{}).
		Named("webapp").
		Complete(r)
}
