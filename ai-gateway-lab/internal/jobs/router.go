package jobs

import (
	"log/slog"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
)

func NewRouter(logger *slog.Logger, requestTimeout time.Duration, appVersion string) http.Handler {
	router := chi.NewRouter()

	router.Use(RequestID)
	router.Use(StructuredLogging(logger))
	router.Use(Timeout(requestTimeout))
	router.Use(Recovery(logger))

	router.Get("/healthz", healthz)
	router.Get("/readyz", readyz)
	router.Get("/version", version(appVersion))
	router.Post("/v1/jobs", submitJob)
	router.Get("/v1/jobs/{jobID}", getJob)

	return router
}
