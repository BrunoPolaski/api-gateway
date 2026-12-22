package router

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"golang.org/x/time/rate"
)

func TestRateLimitMiddlewareReturnsUpstreamResponse(t *testing.T) {
	upstream := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusCreated)
		io.WriteString(w, `{"ok":true}`)
	})
	srv := httptest.NewServer(RateLimitMiddleware(upstream))
	defer srv.Close()

	resp, err := http.Get(srv.URL)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)

	if resp.StatusCode != http.StatusCreated || string(body) != `{"ok":true}` {
		t.Fatalf("got %d %q", resp.StatusCode, body)
	}
}

func TestRateLimitMiddlewareRejectsWhenContextEnds(t *testing.T) {
	old := limiter
	t.Cleanup(func() { limiter = old })
	limiter = rate.NewLimiter(rate.Every(1<<62), 1)
	limiter.Allow()
	called := false
	h := RateLimitMiddleware(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { called = true }))

	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/", nil).WithContext(ctx))

	if rec.Code != http.StatusTooManyRequests || called {
		t.Fatalf("got %d called=%v", rec.Code, called)
	}
}
