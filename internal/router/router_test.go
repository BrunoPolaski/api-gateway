package router

import (
	"net/http"
	"net/http/httptest"
	"os"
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

func TestInitMissingRouteTable(t *testing.T) {
	r, err := Init()
	if err == nil || r != nil {
		t.Fatalf("expected error and nil router, got %v %v", r, err)
	}
	if !strings.Contains(err.Error(), routeTablePath) {
		t.Fatalf("error does not name the file: %v", err)
	}
}

func TestInitInvalidRouteTable(t *testing.T) {
	chdirRoot(t)
	orig, err := os.ReadFile(routeTablePath)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.WriteFile(routeTablePath, orig, 0o644) })
	if err := os.WriteFile(routeTablePath, []byte("{"), 0o644); err != nil {
		t.Fatal(err)
	}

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
