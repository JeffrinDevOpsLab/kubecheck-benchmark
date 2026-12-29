package kubernetes

import (
	"bytes"
	"encoding/json"
	"kubecheck/internal/guard"
	"os"
	"testing"
)

func TestFixtures(t *testing.T) {
	root, _ := os.Getwd()
	guard.Check(os.Chdir(t.TempDir()))
	defer os.Chdir(root)
	Generate()
	for _, id := range []string{"base", "K1", "K2", "K3", "K4"} {
		for _, name := range []string{"client", "route", "server"} {
			b, e := os.ReadFile("scenarios/kubernetes/" + id + "/" + name + ".json")
			want, err := os.ReadFile(root + "/../../scenarios/kubernetes/" + id + "/" + name + ".json")
			guard.Check(err)
			if !bytes.Equal(bytes.ReplaceAll(want, []byte("\r\n"), []byte("\n")), b) {
				t.Fatal("fixture drift", id, name)
			}
			if e != nil || !json.Valid(b) {
				t.Fatal(id, name)
			}
		}
	}
}
