This series builds a **Kubernetes Operator in Go** step by step, using Kubebuilder v4 and
`controller-runtime`. The running example is a **WebApp Operator**: you declare a `WebApp`,
and the operator creates and maintains a `Deployment` and a `Service` for you.

```yaml
apiVersion: apps.example.com/v1alpha1
kind: WebApp
metadata:
  name: webapp-sample
spec:
  image: nginx:1.27
  replicas: 2
  port: 80
```

## What is an operator?

An operator = **a CRD** + **a controller**.

| Building block | Role |
|----------------|------|
| **CRD** (CustomResourceDefinition) | Adds a new type to the Kubernetes API (`WebApp`). The API server stores it, validates it and serves it, just like a `Pod`. |
| **Controller** | A program that watches these objects and acts so that reality matches what is declared. |

Kubernetes already works this way: the `Deployment` controller compares the desired number of pods
with the actual number, and fixes the difference. An operator applies **the same principle to your
own resources**.

## The control loop

```text
        ┌───────────────┐
        │ Desired state │  ← WebApp.spec (what the user wants)
        └───────┬───────┘
                │  compare
        ┌───────▼───────┐
        │  Actual state │  ← Deployment, Service (what exists)
        └───────┬───────┘
                │  difference?
        ┌───────▼───────┐
        │     Act       │  ← create / update
        └───────┬───────┘
                │
                └──────────▶ repeat (on every event)
```

Two rules drive all the code in this series:

1. **Idempotence**: `Reconcile()` can be called once or 100 times, the result is the same.
2. **Level-based**: the operator does not ask *what changed*, it compares *what is wanted* with *what exists*.

## WebApp Operator architecture

```mermaid
flowchart LR
    U([User]) -- "kubectl apply<br/>WebApp" --> API[API server]
    API <--> ETCD[(etcd)]

    subgraph OP [Operator pod]
        direction TB
        CACHE["Cache / informers<br/>(watch WebApp,<br/>Deployment, Service)"]
        QUEUE[Workqueue]
        REC["Reconcile()"]
        CACHE --> QUEUE --> REC
    end

    API -- "events<br/>(watch)" --> CACHE
    REC -- "create / update<br/>Deployment + Service<br/>patch status" --> API

    API --> DC[Native Kubernetes<br/>Deployment controller]
    DC --> PODS[ReplicaSet + Pods]
```

### The journey of a `WebApp`

```mermaid
sequenceDiagram
    actor U as User
    participant API as API server
    participant OP as Operator (Reconcile)
    participant K8S as Native controllers

    U->>API: kubectl apply WebApp
    API-->>OP: event (watch)
    OP->>API: creates Deployment + Service (owner = WebApp)
    API-->>K8S: Deployment event
    K8S->>API: creates ReplicaSet then Pods
    API-->>OP: Deployment event (status changed)
    OP->>API: patches WebApp.status (ready, availableReplicas)
```

**Key point**: the operator **never** creates pods. It creates a `Deployment`, and the native
controller takes care of the rest. Controllers stack on top of each other, which is what keeps
operators simple.

### The `controller-runtime` components

| Component | Role | Step |
|-----------|------|------|
| **Manager** | Entry point (`cmd/main.go`): starts the controllers, the cache, the probes and leader election. | 02 |
| **Cache / informers** | Watches the API server and keeps a local copy of objects. Reads (`r.Get`) go through this cache, not over the network. | 03 |
| **Workqueue** | Queue of `{namespace, name}` keys. It deduplicates events and handles retries with backoff. | 03 |
| **Reconciler** | Your code: `Reconcile(ctx, req)`. | 03 |
| **`For()` / `Owns()`** | Declares what the controller watches. | 02 / 04 |

## What the series builds

| Step | Folder | Content | Key concept |
|------|--------|---------|-------------|
| 01 | `01-intro-architecture/` | This document | Operator = CRD + controller |
| 02 | `02-scaffolding-crd/` | `kubebuilder init`, `WebApp` types, CRD, sample | Validation and defaulting on the API server side |
| 03 | `03-reconcile-loop/` | `Reconcile()` creates / updates `Deployment` + `Service` | Idempotence, `CreateOrUpdate` |
| 04 | `04-watch-events/` | `.Owns()`, owner references, status | Self-healing, garbage collection |
| 05 | `05-deploy-rbac/` | RBAC markers, `Dockerfile`, deployment on `kind` | Least privilege |

### API contract

| Field | Type | Default | Role |
|-------|------|---------|------|
| `spec.image` | `string` | (required) | Container image |
| `spec.replicas` | `*int32` | `1` | Desired number of pods |
| `spec.port` | `int32` | `80` | Container port and `Service` port |
| `status.availableReplicas` | `int32` | | Available pods (copied from the `Deployment`) |
| `status.ready` | `bool` | | `true` once the `Deployment` has converged |

## Prerequisites

| Tool | Version | Role | Check |
|------|---------|------|-------|
| Go | ≥ 1.23 | Build the operator | `go version` |
| Docker | recent | Build the image, run `kind` | `docker version` |
| kubectl | recent | Talk to the cluster | `kubectl version --client` |
| kind | recent | Local Kubernetes cluster | `kind version` |
| Kubebuilder | ≥ 4.5 | Project scaffolding | `kubebuilder version` |

### Installation

**Kubebuilder** (Linux and macOS):

```bash
curl -L -o kubebuilder "https://go.kubebuilder.io/dl/latest/$(go env GOOS)/$(go env GOARCH)"
chmod +x kubebuilder
sudo mv kubebuilder /usr/local/bin/
```

**kind**:

```bash
# with Go
go install sigs.k8s.io/kind@latest
# or with Homebrew (macOS / Linux)
brew install kind
```

**kubectl**: see <https://kubernetes.io/docs/tasks/tools/>.
**Go**: see <https://go.dev/dl/>.
**Docker**: Docker Desktop or Docker Engine.

> The exact versions of generated files (`controller-gen`, `config/` layout) may vary slightly
> depending on your Kubebuilder v4.x version. The behavior stays the same.

## Test this step

This step contains no code: we only check that your environment is ready.

```bash
# 1. Are the tools installed?
go version
docker version --format '{{.Server.Version}}'
kubectl version --client
kind version
kubebuilder version

# 2. Create the cluster used throughout the series
kind create cluster --name sandbox

# 3. Check that it responds
kubectl cluster-info --context sandbox
kubectl get nodes
```

### Cleanup

Nothing to clean up: keep the cluster, it is used in the next steps. To remove everything at the
end of the series:

```bash
kind delete cluster --name sandbox
```

## Expected result

```text
$ go version
go version go1.23.x linux/amd64

$ kubebuilder version
Version: main.version{KubeBuilderVersion:"4.5.x", ...}

$ kubectl get nodes
NAME                    STATUS   ROLES           AGE    VERSION
sandbox-control-plane   Ready    control-plane   1h     v1.33.1
sandbox-worker          Ready    <none>          1h     v1.33.1
sandbox-worker2         Ready    <none>          1h     v1.33.1
```

The node must be `Ready`. Version numbers vary depending on your installation.

## What the series does not cover

To stay minimal, the series leaves out: finalizers, `metav1.Condition`, admission webhooks,
`envtest` tests, multi-version API management and publishing through OLM. These are good
topics for a follow-up.

## Next

➡️ **Step 02: scaffolding & CRD**: `kubebuilder init`, defining the `WebApp` API
and generating the CRD.