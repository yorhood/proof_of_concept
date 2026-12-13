## Test the controller using the following instructions

--> Terminal 1: Install the CRD and launch the operator locally:

```bash
make install
make run
```

--> Terminal 2 :

### 1. Apply

```bash
kubectl apply -f config/samples/apps_v1alpha1_webapp.yaml

kubectl get webapps
kubectl get deployments,services,pods -l app.kubernetes.io/instance=webapp-sample
```

### 2. Update (replicas then image)

```bash
kubectl patch webapp webapp-sample --type merge -p '{"spec":{"replicas":3}}'
kubectl get deployment webapp-sample

kubectl patch webapp webapp-sample --type merge -p '{"spec":{"image":"nginx:1.27-alpine"}}'
kubectl rollout status deployment/webapp-sample
kubectl get deployment webapp-sample -o jsonpath='{.spec.template.spec.containers[0].image}{"\n"}'
```

### 3. Idempotence

We trigger a reconciliation **without changing anything** in the spec (a simple annotation):

```bash
kubectl annotate webapp webapp-sample touched="$(date +%s)" --overwrite
```

In the `make run` logs, both operations should be `unchanged`:
no unnecessary writing to the API server.

### 4. Call the application

```bash
kubectl port-forward service/webapp-sample 8080:80 &
curl -s -o /dev/null -w "%{http_code}\n" http://localhost:8080
kill %1
```

### 5. Limit of this step (the teaser for step 04)

The operator only listens for `WebApp`. If someone deletes the `Deployment`, **nothing happens**:

```bash
kubectl delete deployment webapp-sample
kubectl get deployment webapp-sample       # NotFound, and the operator is not responding

# An event on the WebApp restarts the reconciliation -> the Deployment returns
kubectl annotate webapp webapp-sample touched="$(date +%s)" --overwrite
kubectl get deployment webapp-sample
```


This isn't true self-healing: an event needs to occur on the `WebApp`. Step 04
adds `.Owns()` so that the operator directly monitors its `Deployment` and `Service` events.

### Cleaning

```bash
kubectl delete webapp webapp-sample

# No owner reference in this step: children are NOT deleted.
kubectl delete deployment,service -l app.kubernetes.io/managed-by=webapp-operator
make uninstall
# Ctrl+C in terminal 1
```

## Expected result

After the apply (`kubectl get deployments,services,pods -l app.kubernetes.io/instance=webapp-sample`):

```text
NAME                            READY   UP-TO-DATE   AVAILABLE   AGE
deployment.apps/webapp-sample   2/2     2            2           20s

NAME                    TYPE        CLUSTER-IP     EXTERNAL-IP   PORT(S)   AGE
service/webapp-sample   ClusterIP   10.96.123.45   <none>        80/TCP    20s

NAME                                 READY   STATUS    RESTARTS   AGE
pod/webapp-sample-7d9c5b6f4d-abcde   1/1     Running   0          20s
pod/webapp-sample-7d9c5b6f4d-fghij   1/1     Running   0          20s
```

Logs after execute `make run` (indicative excerpt) :

```text
INFO  Deployment reconciled  {"controller": "webapp", "webapp": "default/webapp-sample", "deployment": "webapp-sample", "operation": "created"}
INFO  Service reconciled     {"controller": "webapp", "webapp": "default/webapp-sample", "service": "webapp-sample", "operation": "created"}
...
INFO  Deployment reconciled  {..., "operation": "updated"}     # après le patch des replicas
INFO  Deployment reconciled  {..., "operation": "unchanged"}   # après l'annotation
INFO  Service reconciled     {..., "operation": "unchanged"}
```

`curl` renvoie `200`.

## Common Traps

- **RBAC is not yet generated for `Deployment` / `Service`**: `make run` uses your
kubeconfig (admin rights on `KinD`), so everything works locally. The markers

`+kubebuilder:rbac` for these resources arrive in step 05, when the operator runs

in the cluster with its own `ServiceAccount`.

- **`make test` fails**: the scaffolded test creates a `WebApp` without an `image`, which the validation

`MinLength=1` rejects. Specify `Spec.Image` in `webapp_controller_test.go` before
using it. The tests are not part of this series.

- **Never replace the entire `Containers` list** in the mutation: this would lose the default values
of the API server, and each reconciliation would produce an unnecessary `update`.

- **The selector of a `Deployment` is immutable**: never derive it from a modifiable field in the spec.

## Following

➡️ **Step 04: watch & events**: `.Owns()`, `SetControllerReference`, update of the `Status`
and real self-healing scenario.