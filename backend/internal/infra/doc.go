// Package infra adapts the outside world to the service ports. It is split
// by concern: config (layered settings), postgres (store adapters), memory
// (test-only stores), oauth (provider exchange), janitor (TTL cleanup),
// logging (JSON handler), random (crypto-backed randomness and UUIDs), and
// metrics (Prometheus). Business rules arrive via domain types and are never
// decided here.
package infra
