// Package janitor runs the in-process TTL cleanup loop. It deletes expired
// rounds and sessions each interval and stops with its context; a nil pool
// or a disabled flag runs nothing. Every delete is idempotent, so replicas
// may run it concurrently when needed.
package janitor
