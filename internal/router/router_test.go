package router

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/BrunoPolaski/go-logger/logger"
)

func chdirRoot(t *testing.T) {
	t.Helper()
	old, _ := os.Getwd()
	if err := os.Chdir("../.."); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.Chdir(old) })
}

func useRouteTable(t *testing.T, path string) {
	t.Helper()
	old := routeTablePath
	routeTablePath = path
	t.Cleanup(func() { routeTablePath = old })
}

func TestInitMissingRouteTable(t *testing.T) {
	useRouteTable(t, filepath.Join(t.TempDir(), "missing.json"))

	r, err := Init()
	if err == nil || r != nil {
		t.Fatalf("expected error and nil router, got %v %v", r, err)
	}
	if !strings.Contains(err.Error(), routeTablePath) {
		t.Fatalf("error does not name the file: %v", err)
	}
}

func TestInitInvalidRouteTable(t *testing.T) {
	path := filepath.Join(t.TempDir(), "route_table.json")
	if err := os.WriteFile(path, []byte("{"), 0o644); err != nil {
		t.Fatal(err)
	}
	useRouteTable(t, path)

	if r, err := Init(); err == nil || r != nil {
		t.Fatalf("expected error and nil router, got %v %v", r, err)
	}
}

func TestInitValidServesHealth(t *testing.T) {
	chdirRoot(t)
	logger.InitLogger()
	r, err := Init()
	if err != nil {
		t.Fatal(err)
	}
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/health", nil))
	if rec.Code != http.StatusOK || rec.Body.String() != "OK" {
		t.Fatalf("got %d %q", rec.Code, rec.Body.String())
	}
}
