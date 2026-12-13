# Understanding the Kubernetes Operator Pattern

Welcome to the companion repository for the LinkedIn series **"Creating a Kubernetes Operator in Go"**.

## 🎯 The goal of this series
Step-by-step construction of a **WebApp Operator**:
- You apply a `WebApp` manifest (specifying a Docker image, a port, and a number of replicas).
- The Operator automatically creates and maintains the associated `Deployment` and Kubernetes `Service`.
- If someone manually deletes or modifies the `Deployment`, the Operator detects and repairs it instantly.

## 🔄 How does an Operator work?
An Operator extends the Kubernetes API using two components:
1. **CRD (Custom Resource Definition)**: a new type of Kubernetes object (`kind: WebApp`).
2. **Controller (Go)**: a program that continuously executes the **reconciliation loop** (*Observe $\rightarrow$ Diff $\rightarrow$ Act*).

## 🛠️ Prerequisites for following the next steps
Make sure you have these tools installed on your machine:

| Tools | Minimal Version | Role |
| :--- | :--- | :--- |
| **Go** | `1.22+` | Operator development language|
| **Docker** | `24.0+` | Run a local cluster and build the image |
| **kubectl** | `1.29+` | Interact with the cluster |
| **kind** (ou minikube) | `0.22+` | lightweight local Kubernetes cluster |
| **Kubebuilder** | `4.0+` | Official framework for generating the Operator structure |

### Quick environmental check
```bash
go version
docker --version
kubectl version --client
kind version
kubebuilder version