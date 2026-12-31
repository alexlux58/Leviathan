package management

import (
	"encoding/json"
	"leviathan/internal/domain"
	"os"
	"reflect"
	"testing"
)

func TestOpenAPIConfigurationMatchesGoContract(t *testing.T) {
	data, err := os.ReadFile("../../api/openapi/openapi.json")
	if err != nil {
		t.Fatal(err)
	}
	var spec struct {
		OpenAPI    string                     `json:"openapi"`
		Paths      map[string]json.RawMessage `json:"paths"`
		Components struct {
			Schemas map[string]struct {
				Properties map[string]json.RawMessage `json:"properties"`
				Required   []string                   `json:"required"`
			} `json:"schemas"`
		} `json:"components"`
	}
	if err = json.Unmarshal(data, &spec); err != nil {
		t.Fatal(err)
	}
	if spec.OpenAPI != "3.1.0" {
		t.Fatal("unexpected contract version")
	}
	for _, path := range []string{"/v1/health", "/v1/ready", "/v1/status", "/v1/markets", "/v1/strategies", "/v1/experiments", "/v1/experiments/{id}", "/v1/audit", "/v1/operations/emergency-stop", "/v1/operations/reset", "/v1/trading/activation-requests"} {
		if _, ok := spec.Paths[path]; !ok {
			t.Fatalf("missing documented route %s", path)
		}
	}
	schema := spec.Components.Schemas["Config"]
	typ := reflect.TypeOf(domain.Config{})
	required := map[string]bool{}
	for _, name := range schema.Required {
		required[name] = true
	}
	if len(schema.Properties) != typ.NumField() {
		t.Fatal("configuration property count drift")
	}
	for i := 0; i < typ.NumField(); i++ {
		name := typ.Field(i).Tag.Get("json")
		if _, ok := schema.Properties[name]; !ok || !required[name] {
			t.Fatalf("undocumented required field %s", name)
		}
	}
}
