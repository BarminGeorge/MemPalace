// Package metrics owns the Prometheus registry and the pull endpoint for the
// application. It exposes Go runtime, process, and HTTP metrics on a
// dedicated listener that is not part of the public HTTP service.
//
// Business metrics are added here once their names and label sets are fixed;
// the API layer only reports request lifecycle events, and the service layer
// never imports Prometheus.
package metrics
