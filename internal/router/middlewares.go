package router

import (
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/BrunoPolaski/go-logger/logger"
	"github.com/BrunoPolaski/go-rest-err/rest_err"
	"golang.org/x/time/rate"
)

var limiter = rate.NewLimiter(1, 5)

func LoggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		logger.Info(
			fmt.Sprintf(
				"----------------- Received request ----------------- \nMethod: %s\nPath: %s\nHeaders: %v\n",
				r.Method,
				r.URL.Path,
				r.Header,
			),
		)
		next.ServeHTTP(w, r)
	})
}

func RateLimitMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := limiter.Wait(r.Context()); err != nil {
			restErr := rest_err.NewRestErr(
				"Too many requests, try again later",
				"Rate limit exceeded",
				http.StatusTooManyRequests,
				[]rest_err.Causes{},
			)

			w.WriteHeader(restErr.Code)
			json.NewEncoder(w).Encode(restErr)
			return
		}

		next.ServeHTTP(w, r)
	})
}
