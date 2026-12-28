# Optional lab

Use Docker, kind, kubectl and Helm. Run `make check` first. Use a fresh shell in the repository root and keep it open for the entire lab.

## Run the chart

Check `kind get clusters`. Stop if `controller-lab` already exists. Keep the lab credentials separate from your usual kubeconfig.

```sh
lab=$(mktemp -d)
export KUBECONFIG="$lab/config"
kind create cluster --name controller-lab --kubeconfig "$KUBECONFIG"
make docker-build
kind load docker-image go-kubernetes-controllers:dev --name controller-lab
helm install demo charts/app --namespace demo --create-namespace \
  --set image.repository=go-kubernetes-controllers,image.tag=dev --wait
kubectl -n demo logs deploy/demo-go-kubernetes-controllers
```

Look for a reconciliation of the controller’s own Deployment. Use one release per namespace because replicas share a leader election Lease.

## Try a custom resource

Install the sample API in the lab. Run a second controller in `default` to count the page components and write status.

```sh
kubectl apply -f config/crd
kubectl wait --for=condition=Established crd/frontendpages.frontend.thegostev.com
kubectl apply -f config/samples
./controller server -n default --disable-leader-election --frontend-pages &
pid=$!
kubectl wait --for=jsonpath='{.status.phase}'=Observed frontendpage/example-dashboard -n default --timeout=60s
./controller frontendpage list -n default
kill "$pid"
```

Expect `example-dashboard`, three components and phase `Observed`. The example records status without hosting a web page.

## Clean up

Delete only the lab you created. Close this shell afterwards.

```sh
kind delete cluster --name controller-lab --kubeconfig "$KUBECONFIG"
rm -f "$lab/config"
rmdir "$lab"
```
