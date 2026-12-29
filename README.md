# Go Kubernetes controllers

[Joining a new team? Start with the one-page checklist.](ONBOARDING.md)

This example shows three ways to inspect Deployments in one namespace. Use it to trace a command from the CLI to the Kubernetes API.

## Start without a cluster

Use [Go](https://go.dev/dl/) 1.26 and Make. Run this from the repository root.

```sh
make check
```

The tests and vet checks should pass. The build prints help for `./controller`.
Without Make, run `go test ./...`, `go vet ./...` and `go build -o controller .`.

## Inspect a sandbox

Ask the team which context and namespace to use. Check the context before continuing.

```sh
kubectl config current-context
```

Replace `demo` with the approved namespace. These commands only read Deployments.

```sh
ns=demo
./controller list -n "$ns"
kubectl get deployments -n "$ns"
```

Compare names and ready counts. For example, `2/3` means two replicas are ready and three are desired. An empty namespace is a valid result.

| To see | Run until Ctrl+C |
| --- | --- |
| Add, update and delete events | `./controller watch -n "$ns"` |
| The controller’s work queue in action | `./controller server -n "$ns" --disable-leader-election` |

Both need permission to list and watch Deployments. The server logs each reconciliation and leaves Deployments alone. Without `--disable-leader-election`, it also writes a Lease and events.

## Make your first change

Follow [list](cmd/list.go) to the [API call](pkg/k8s/deployments.go). Try adding an `AVAILABLE` column. Update the [output test](cmd/list_test.go) and run `make check`.

[Contribution guide](CONTRIBUTING.md) · [Optional examples](EXAMPLES.md) · [MIT license](LICENSE)
