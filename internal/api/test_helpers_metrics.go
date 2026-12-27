package api

import (
	"net/http"
	"net/http/httptest"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/adaptor"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	dto "github.com/prometheus/client_model/go"
	"job4j.ru/share_trip/internal/observability/metrics"
	"job4j.ru/share_trip/internal/repository"
)

// TestServerSetup creates an isolated server with its own Prometheus registry.
// This prevents metric pollution between tests.
// Returns the fiber app, the registry (for assertions), and a cleanup function.
func TestServerSetup(pool *pgxpool.Pool) (*fiber.App, *prometheus.Registry, func()) {
	// 1. Create an isolated registry — metrics won't leak into the global registry
	registry := prometheus.NewRegistry()

	// 2. Create metrics with this registry (no Go/Process collectors for tests)
	m := metrics.NewForTesting(registry)

	// 3. Create repository with metrics
	repo := repository.NewRepoPg(pool, m)

	// 4. Create server with this registry and metrics
	server := NewServer(repo, pool, registry, m, "sharetrip-api")

	// 5. Create fiber app
	app := fiber.New()

	// 6. Apply metrics middleware
	app.Use(NewHTTPMetricsMiddleware(m))

	// 7. Register routes
	server.Route(app.Group(""))

	// 8. Register /metrics endpoint on the isolated registry
	metricsHandler := promhttp.HandlerFor(
		registry,
		promhttp.HandlerOpts{Registry: registry},
	)
	app.Get("/metrics", adaptor.HTTPHandler(metricsHandler))

	cleanup := func() {
		// The registry is automatically garbage-collected.
		// If you need to manually reset metrics between tests, use:
		// registry.Unregister(m.HTTPRequestTotal)
		// registry.Unregister(m.HTTPRequestDuration)
		// etc.
	}

	return app, registry, cleanup
}

// GatherMetricValue is a helper to extract a metric value from the registry by name.
// Returns the first matching metric's value, or 0 if not found.
func GatherMetricValue(registry *prometheus.Registry, metricName string) (float64, error) {
	metricFamilies, err := registry.Gather()
	if err != nil {
		return 0, err
	}

	for _, mf := range metricFamilies {
		if mf.GetName() == metricName {
			for _, m := range mf.GetMetric() {
				if v := m.GetCounter(); v != nil {
					return v.GetValue(), nil
				}
			}
		}
	}
	return 0, nil
}

// HTTPRequestTotal returns the total number of HTTP requests for a given method, path, and status.
func HTTPRequestTotal(registry *prometheus.Registry, method, path, status string) (float64, error) {
	metricFamilies, err := registry.Gather()
	if err != nil {
		return 0, err
	}

	for _, mf := range metricFamilies {
		if mf.GetName() == "sharetrip_http_requests_total" {
			for _, m := range mf.GetMetric() {
				labels := labelPairsToMap(m.GetLabel())
				if labels["method"] == method && labels["path"] == path && labels["status"] == status {
					return m.GetCounter().GetValue(), nil
				}
			}
		}
	}
	return 0, nil
}

// TripCreateTotal returns the total number of trip create attempts for a given result.
func TripCreateTotal(registry *prometheus.Registry, result string) (float64, error) {
	metricFamilies, err := registry.Gather()
	if err != nil {
		return 0, err
	}

	for _, mf := range metricFamilies {
		if mf.GetName() == "sharetrip_trip_create_total" {
			for _, m := range mf.GetMetric() {
				labels := labelPairsToMap(m.GetLabel())
				if labels["result"] == result {
					return m.GetCounter().GetValue(), nil
				}
			}
		}
	}
	return 0, nil
}

func labelPairsToMap(pairs []*dto.LabelPair) map[string]string {
	m := make(map[string]string, len(pairs))
	for _, p := range pairs {
		m[p.GetName()] = p.GetValue()
	}
	return m
}

// NewTestRequest creates an HTTP request for testing against the fiber app.
func NewTestRequest(method, path string, body interface{}) *http.Request {
	if body == nil {
		return httptest.NewRequest(method, path, nil)
	}
	// For simplicity, return a basic request
	return httptest.NewRequest(method, path, nil)
}
