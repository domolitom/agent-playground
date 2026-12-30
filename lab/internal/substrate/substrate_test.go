package substrate

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestOpenRefusesOtherClusters(t *testing.T) {
	root := t.TempDir()
	os.MkdirAll(filepath.Join(root, ".state"), 0o755)
	os.WriteFile(filepath.Join(root, ".state", "template"), []byte("noir-x\n"), 0o644)
	good := filepath.Join(root, ".state", "kubeconfig")
	for _, c := range []struct {
		config, context string
		ok              bool
	}{
		{good, Context, true},
		{good, "other-cluster", false},
		{filepath.Join(os.Getenv("HOME"), ".kube", "config"), Context, false},
		{"", "", false},
	} {
		t.Setenv("KUBECONFIG", c.config)
		t.Setenv("KUBECTL_CONTEXT", c.context)
		if _, err := Open(root); (err == nil) != c.ok {
			t.Errorf("config %q context %q: err = %v", c.config, c.context, err)
		}
	}
}

func TestEveryCommandIsPinnedToTheLab(t *testing.T) {
	l := &Lab{kubeconfig: "/lab/kubeconfig"}
	want := []string{"kubectl", "--kubeconfig", "/lab/kubeconfig", "--context", Context, "get", "pods"}
	if got := l.command("kubectl", "get", "pods").Args; !slices.Equal(got, want) {
		t.Fatalf("got %v", got)
	}
}

func TestCleanLeavesGoldenSnapshotsAlone(t *testing.T) {
	out := "ATESPACE   NAME   TEMPLATE\n" +
		"noir   vera   t\nnoir   vera-copy-01af   t\nnoir   janus-00ff-twin-snapshot   t\n" +
		"noir   3f0c9c1e-6a0e-4f43-9d55-0a1b2c3d4e5f   t\nother   otto   t\n"
	want := []string{"vera", "vera-copy-01af", "janus-00ff-twin-snapshot"}
	if got := names(out); !slices.Equal(got, want) {
		t.Fatalf("got %v", got)
	}
}
