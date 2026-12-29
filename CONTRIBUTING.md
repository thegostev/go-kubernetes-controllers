# Make a small change

1. Reproduce the problem. Write down what you expected and what happened.
2. Create a branch. Add a test that fails for the same reason.
3. Make the smallest fix. Run `make fmt check` and review `git diff`.
4. Open a pull request. Include the reason, the checks you ran and anything you couldn’t verify.

For concurrency changes, run `go test -race ./...`. For chart changes, run `make chart`.

When upgrading [controller-runtime](https://github.com/kubernetes-sigs/controller-runtime#compatibility), match the Kubernetes libraries, envtest and kind to the same Kubernetes minor release.

Keep examples anonymous. Never commit a kubeconfig, an access token or internal links.
