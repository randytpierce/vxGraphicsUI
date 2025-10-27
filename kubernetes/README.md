# Kubernetes Manifests for vxFormsUI

This directory contains Kubernetes manifests for deploying the **vxFormsUI** application.

## Contents

- **deployment.yaml**
  Defines the Deployment for the vxFormsUI application, specifying the container image, environment variables, and volume mounts.

- **service.yaml**
  Exposes the vxFormsUI Deployment as a Kubernetes Service, allowing internal or external access to the application.

- **ingress.yaml**
  (Optional) Configures an NGINX Ingress resource to route external HTTP/HTTPS traffic to the vxFormsUI Service.

- **pv.yaml** and **pvc.yaml**
  (Optional) Define a PersistentVolume and PersistentVolumeClaim for mounting local files or secrets into the pod.

- **secret.yaml**
  (Optional) Stores sensitive data (credentials) as a Kubernetes Secret, which can be mounted into the pod.

## Usage

### Authorize your kubeconfig for Rancher

To do this you need to log into the Rancher GUI and in the top menu to the right of the name space there is a "Copy KubeConfig to Clipboard" icon that is a standard copy icon.

Use this to create a kubeConfig in your `${HOME}/.kube/development.yaml` file. (file name can be something else). Paste the copied contents into the file, it contains an authorized token. Then when you use kubectl include the `"--kubeconfig=${HOME}/.kube/development.yaml"` parameter along with any other parameters (like `--namespace`...).

Example Usage:

```console
kubectl --kubeconfig=${HOME}/.kube/development.yaml --namespace vxingest-dev get all
```

### Updating the deployment

After you've merged a PR and CI has pushed a new container image you'll want to restart the deployment in Rancher for the change to show up. You can do so with:

```console
kubectl --kubeconfig=${HOME}/.kube/development.yaml --namespace vxingest-dev rollout restart deployments/vxformsui
```

### Example of customizing the workspace

1. **Customize the manifests**

   - Update image names, environment variables, and volume mounts as needed.
   - Ensure any referenced secrets or volumes exist.

2. **Apply the manifests**

   ```console
   cd .../VxFormsUI/kubernetes
   kubectl --kubeconfig=${HOME}/.kube/development.yaml --namespace vxingest-dev
   kubectl --kubeconfig=${HOME}/.kube/development.yaml --namespace vxingest-dev apply -f deployment.yaml
   kubectl --kubeconfig=${HOME}/.kube/development.yaml --namespace vxingest-dev apply -f service.yaml
   # (Optional)
   kubectl --kubeconfig=${HOME}/.kube/development.yaml --namespace vxingest-dev apply -f ingress.yaml
   kubectl --kubeconfig=${HOME}/.kube/development.yaml --namespace vxingest-dev apply -f secret.yaml
   ```
