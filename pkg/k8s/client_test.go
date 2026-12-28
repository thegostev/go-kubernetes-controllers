package k8s

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/thegostev/go-kubernetes-controllers/internal/types"
)

func TestKubeconfigPrecedence(t *testing.T) {
	dir := t.TempDir()
	writeConfig := func(name string) string {
		t.Helper()
		path := filepath.Join(dir, name)
		data := `apiVersion: v1
kind: Config
current-context: demo
contexts:
- name: demo
  context: {cluster: demo, user: demo}
clusters:
- name: demo
  cluster: {server: https://` + name + `.invalid}
users:
- name: demo
  user: {}
`
		if err := os.WriteFile(path, []byte(data), 0600); err != nil {
			t.Fatal(err)
		}
		return path
	}
	t.Setenv("KUBECONFIG", writeConfig("environment"))
	for path, host := range map[string]string{"": "https://environment.invalid", writeConfig("flag"): "https://flag.invalid"} {
		cfg, err := LoadConfig(&types.ClientConfig{KubeconfigPath: path})
		if err != nil {
			t.Fatal(err)
		}
		if cfg.Host != host {
			t.Fatalf("got %q, want %q", cfg.Host, host)
		}
	}
}
