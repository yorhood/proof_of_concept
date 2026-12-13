## If you are coming from step 03, first clean the old items:

```bash
kubectl delete webapp --all
kubectl delete deployment,service -l app.kubernetes.io/managed-by=webapp-operator
```



--> Terminal 1: Install the CRD and launch the operator:

```bash
make install
make run
```



--> Terminal 2 : Apply and status

### 1. Apply

```bash
kubectl apply -f config/samples/apps_v1alpha1_webapp.yaml
kubectl get webapps -w
```

`READY` changes from `false` to `true` when pods are available. Exit the `watch` with `


### 2. Check the owner reference

```bash
kubectl get deployment webapp-sample -o jsonpath='{.metadata.ownerReferences}{"\n"}'
```

### 3. Self-healing: the removal of a child

Open a watch in a third terminal: `kubectl get deploy,svc -w`.

```bash
# Deployment deleted: it is recreated immediately
kubectl delete deployment webapp-sample
kubectl get deployment webapp-sample

# Service cancellation: same
kubectl delete service webapp-sample
kubectl get service webapp-sample
```

Unlike step 03, **no annotation is necessary**: the operator reacts on its own.

### 4. Self-healing: configuration drift

The `Deployment` is modified manually. The operator restores the desired state:

```bash
# Manual scaling: returns to the number of replicas of the WebApp
kubectl scale deployment webapp-sample --replicas=5
kubectl get deployment webapp-sample

# Manual image change: returns to the WebApp image
kubectl set image deployment/webapp-sample webapp=nginx:1.20
kubectl get deployment webapp-sample -o jsonpath='{.spec.template.spec.containers[0].image}{"\n"}'
```



### 5. The status reflects reality


```bash
kubectl delete pod -l app.kubernetes.io/instance=webapp-sample --wait=false
kubectl get webapps
```

The `Deployment` recreates the pods (that's its job, not the operator's). Because the operator monitors the `Deployment`, `AVAILABLE` and `READY` statuses drop and then reappear.


### 6. Why doesn't `Ready` look at `availableReplicas`

```bash
kubectl patch webapp webapp-sample --type merge -p '{"spec":{"image":"nginx:does-not-exist"}}'
sleep 15
kubectl get webapps
kubectl get pods -l app.kubernetes.io/instance=webapp-sample
```

The new pod is in `ImagePullBackOff` mode, but the two old pods remain available: `AVAILABLE` has a value of `2`, yet `READY` has a value of `false` because the rollout failed.

To fix this:
```bash
kubectl patch webapp webapp-sample --type merge -p '{"spec":{"image":"nginx:1.27"}}'
```



### 7. Garbage collection

```bash
kubectl delete webapp webapp-sample
kubectl get deployment,service,pods -l app.kubernetes.io/instance=webapp-sample
```

Nothing left: the children were deleted by Kubernetes, without a single line of cleanup code.


### Cleaning

```bash
make uninstall
# Ctrl+C in  terminal 1
```

## Expected result

--> Scenario 1 (`kubectl get webapps -w`):

```text
NAME            IMAGE        DESIRED   AVAILABLE   READY   AGE
webapp-sample   nginx:1.27   2                             1s
webapp-sample   nginx:1.27   2         0           false   2s
webapp-sample   nginx:1.27   2         1           false   9s
webapp-sample   nginx:1.27   2         2           true    11s
```


--> Scenario 2 (excerpt):

```text
[{"apiVersion":"apps.example.com/v1alpha1","blockOwnerDeletion":true,"controller":true,"kind":"WebApp","name":"webapp-sample","uid":"..."}]
```

--> Scenario 3: After the `delete`, a brand new `Deployment` (only a few seconds old) is already there, and the logs show:

```text
INFO  Deployment reconciled  {"deployment": "webapp-sample", "operation": "created"}
```

--> Scénario 4 : `kubectl scale` à 5 est annulé aussitôt, on revient à `2/2`. Les logs montrent :

```text
INFO  Deployment reconciled  {"deployment": "webapp-sample", "operation": "updated"}
```

--> Scénario 6 :
```text
NAME            IMAGE                DESIRED   AVAILABLE   READY   AGE
webapp-sample   nginx:does-not-exist 2         2           false   3m
```


## Common Traps

- **Forgetting `.Owns()`**: The controller compiles and runs, but no longer reacts to child deletions.
- **Writing the status on every reconciliation**: Each write operation generates an event on the `WebApp`, resulting in an infinite reconciliation loop. Hence the `webapp.Status == base.Status` test.
- **`Update()` instead of `Patch()` for the status**: Causes `conflict` errors as soon as the object changes between reading and writing.
- **Owner and child in different namespaces**: Forbidden by Kubernetes for namespaced resources. Here, the child is always created in the `WebApp` namespace.
- **HPA on the Deployment**: The operator would reset `replicas` to the value specified. If you want autoscaling, you will need to stop controlling this field.


## Following

➡️ **Step 05: RBAC & Deployment**: markers `+kubebuilder:rbac`, `Dockerfile`, `make docker-build`, `kind load`, `make deploy`. The operator is finally running **in** the cluster with its own `ServiceAccount`.