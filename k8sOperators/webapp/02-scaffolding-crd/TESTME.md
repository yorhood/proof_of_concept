## Test the controller using the following instructions


```bash
# 1. Generate the code and the CRD
make manifests generate



# 2. Install the CRD in the cluster
make install

#3. Verify that the API is registered
kubectl get crd webapps.apps.example.com
kubectl api-resources --api-group=apps.example.com

# 4. Launch the operator locally (terminal 1, let it run)
make run

# 5. Create a WebApp (Terminal 2)
kubectl apply -f config/samples/apps_v1alpha1_webapp.yaml
kubectl get webapps
kubectl get wa webapp-sample -o yaml
```


### Testing validation and default values
```bash
# Defaulting: only `image` is provided -> replicas=1 and port=80 are injected
cat <<EOF | kubectl apply -f -
apiVersion: apps.example.com/v1alpha1
kind: WebApp
metadata:
  name: webapp-defaults
spec:
  image: nginx:1.27
EOF
kubectl get wa webapp-defaults -o jsonpath='{.spec}{"\n"}'

# Validation: these three manifestos must be REJECTED
kubectl apply -f - <<EOF
apiVersion: apps.example.com/v1alpha1
kind: WebApp
metadata: { name: bad-replicas }
spec: { image: nginx, replicas: -1 }
EOF

kubectl apply -f - <<EOF
apiVersion: apps.example.com/v1alpha1
kind: WebApp
metadata: { name: bad-port }
spec: { image: nginx, port: 70000 }
EOF

kubectl apply -f - <<EOF
apiVersion: apps.example.com/v1alpha1
kind: WebApp
metadata: { name: no-image }
spec: { replicas: 1 }
EOF
```

### Cleaning
```bash
kubectl delete webapps --all
make uninstall            # removes the CRD
# Press Ctrl+C in terminal 1 to stop the operator
```

## Expected result

`kubectl get webapps` :

```text
NAME              IMAGE        DESIRED   AVAILABLE   READY   AGE
webapp-sample     nginx:1.27   2                             5s
webapp-defaults   nginx:1.27   1                             3s
```

`AVAILABLE` and `READY` are empty: the status has not yet been filled in (step 04).

Defaulting :

```text
{"image":"nginx:1.27","port":80,"replicas":1}
```

Invalid manifests are rejected by the API server (indicative messages):

```text
The WebApp "bad-replicas" is invalid: spec.replicas: Invalid value: -1: spec.replicas in body should be greater than or equal to 0
The WebApp "bad-port" is invalid: spec.port: Invalid value: 70000: spec.port in body should be less than or equal to 65535
The WebApp "no-image" is invalid: spec.image: Required value
```

Post-execution logs `make run` (indicative excerpt) :

```text
INFO  Starting Controller  {"controller": "webapp", ...}
INFO  Starting workers     {"controller": "webapp", "worker count": 1}
INFO  reconcile triggered  {"controller": "webapp", "webapp": "default/webapp-sample"}
```

## Common Traps
- **Modify `webapp_types.go` without regenerating:** Rerun `make manifests generate`, then
`make install` (the CRD is not automatically updated in the cluster).
- **`make run` fails with "no matches for kind WebApp":** The CRD is not installed;
run `make install`.
- **Never edit** `zz_generated.deepcopy.go` or `config/crd/bases/*.yaml` manually.

## Suite
➡️ **Step 03: The reconciliation loop**: The operator creates and updates the
`Deployment` and the `Service` idempotently.