package kubernetes

import (
	"bytes"
	"encoding/json"
	"fmt"
	"kubecheck/internal/guard"
	"os"
)

func Generate() {
	for _, id := range []string{"base", "K1", "K2", "K3", "K4"} {
		name, host, label, port := "backend", "backend", "backend", "http"
		switch id {
		case "K1":
			name = "orders"
		case "K2":
			label = "orders"
		case "K3":
			port = "web"
		case "K4":
			name = "orders"
			host = name
		}
		d := "scenarios/kubernetes/" + id + "/"
		guard.Check(os.MkdirAll(d, 0755))
		files := map[string]string{
			"server.json": `{"apiVersion":"v1","kind":"Pod","metadata":{"name":"server","labels":{"app":"backend"}},"spec":{"containers":[{"name":"server","image":"nginx:1.27","ports":[{"name":"http","containerPort":80}]}]}}`,
			"route.json":  fmt.Sprintf(`{"apiVersion":"v1","kind":"Service","metadata":{"name":"%s"},"spec":{"selector":{"app":"%s"},"ports":[{"port":80,"targetPort":"%s"}]}}`, name, label, port),
			"client.json": fmt.Sprintf(`{"apiVersion":"v1","kind":"Pod","metadata":{"name":"client"},"spec":{"containers":[{"name":"client","image":"busybox:1.36","command":["sleep","3600"],"env":[{"name":"ENDPOINT","value":"http://%s:80"}]}]}}`, host)}
		for f, s := range files {
			var b bytes.Buffer
			guard.Check(json.Indent(&b, []byte(s), "", "  "))
			guard.Save(d+f, b.String()+"\n")
		}
	}
}
