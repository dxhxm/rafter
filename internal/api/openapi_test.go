package api

import (
	"net/http"
	"os"
	"slices"
	"strings"
	"testing"

	"gopkg.in/yaml.v3"

	"github.com/dxhxm/rafter/internal/release"
)

const specPath = "../../api/openapi.yaml"

type specProperty struct {
	Enum []string `yaml:"enum"`
}

type specSchema struct {
	Properties map[string]specProperty `yaml:"properties"`
}

type specDoc struct {
	OpenAPI    string                    `yaml:"openapi"`
	Paths      map[string]map[string]any `yaml:"paths"`
	Components struct {
		Schemas map[string]specSchema `yaml:"schemas"`
	} `yaml:"components"`
}

func loadSpec(t *testing.T) specDoc {
	t.Helper()
	data, err := os.ReadFile(specPath)
	if err != nil {
		t.Fatalf("read spec: %v", err)
	}
	var doc specDoc
	if err := yaml.Unmarshal(data, &doc); err != nil {
		t.Fatalf("spec is not valid YAML: %v", err)
	}
	return doc
}

func sameSet(a, b []string) bool {
	a = slices.Clone(a)
	b = slices.Clone(b)
	slices.Sort(a)
	slices.Sort(b)
	return slices.Equal(a, b)
}

// Gateways such as WSO2 import 3.0.x most reliably.
func TestOpenAPIVersion(t *testing.T) {
	doc := loadSpec(t)
	if !strings.HasPrefix(doc.OpenAPI, "3.0.") {
		t.Fatalf("expected an OpenAPI 3.0.x document, got %q", doc.OpenAPI)
	}
}

// If someone adds a status or decision in code but not in the spec (or the
// reverse), this fails.
func TestOpenAPIEnumsMatchCode(t *testing.T) {
	doc := loadSpec(t)

	gotStatus := doc.Components.Schemas["Check"].Properties["status"].Enum
	wantStatus := []string{release.StatusPassed, release.StatusFailed, release.StatusSkipped}
	if !sameSet(gotStatus, wantStatus) {
		t.Fatalf("Check.status enum: spec %v, code %v", gotStatus, wantStatus)
	}

	gotDecision := doc.Components.Schemas["Release"].Properties["decision"].Enum
	wantDecision := []string{release.DecisionPass, release.DecisionWarn, release.DecisionFail}
	if !sameSet(gotDecision, wantDecision) {
		t.Fatalf("Release.decision enum: spec %v, code %v", gotDecision, wantDecision)
	}
}

// Every operation documented in the spec must be served by the router.
// A real route answers with JSON (even for 400/404); an unknown route gets
// the mux's plain-text 404, and a wrong method gets 405.
func TestOpenAPIOperationsAreRouted(t *testing.T) {
	doc := loadSpec(t)
	router := newTestRouter(t)

	httpMethods := map[string]bool{"get": true, "post": true, "put": true, "patch": true, "delete": true}

	count := 0
	for path, item := range doc.Paths {
		for method := range item {
			if !httpMethods[method] {
				continue
			}
			count++

			url := strings.ReplaceAll(path, "{id}", "rel-doesnotexist")
			rec := do(t, router, strings.ToUpper(method), url, "")

			ct := rec.Header().Get("Content-Type")
			if rec.Code == http.StatusMethodNotAllowed || !strings.HasPrefix(ct, "application/json") {
				t.Errorf("%s %s is documented but not served as expected (status %d, content-type %q)",
					strings.ToUpper(method), path, rec.Code, ct)
			}
		}
	}

	if count != 5 {
		t.Fatalf("expected 5 documented operations, found %d", count)
	}
}
