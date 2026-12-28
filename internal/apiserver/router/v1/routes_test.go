package v1

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/cloudwego/hertz/pkg/app/server"
	"github.com/gjing1st/hertz-admin/docs"
)

func TestSwaggerMatchesRoutes(t *testing.T) {
	h := server.New()
	InitApi(h)
	var spec struct {
		BasePath string
		Paths    map[string]map[string]struct{ Security []map[string][]string }
	}
	if err := json.Unmarshal([]byte(docs.SwaggerInfo.ReadDoc()), &spec); err != nil {
		t.Fatal(err)
	}
	public := map[string]bool{"/ping": true, "/init/step": true, "/version": true, "/login-type": true, "/user/login": true, "/user/register": true}
	for _, r := range h.Routes() {
		path := strings.ReplaceAll(strings.TrimPrefix(r.Path, spec.BasePath), ":id", "{id}")
		method := strings.ToLower(r.Method)
		op, ok := spec.Paths[path][method]
		if !ok {
			t.Errorf("undocumented %s %s", method, path)
			continue
		}
		if (len(op.Security) > 0) == public[path] {
			t.Errorf("unexpected security on %s", path)
		}
		delete(spec.Paths[path], method)
	}
	for path, ops := range spec.Paths {
		if len(ops) > 0 {
			t.Errorf("stale Swagger route: %s", path)
		}
	}
}
