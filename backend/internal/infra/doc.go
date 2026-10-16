// Package infra adapts the outside world to the service ports: layered
// config, crypto randomness, TTL cleanup, the PostgreSQL-backed helpers,
// and a test-only memory store. Business rules arrive via domain.Limits
// and are never decided here.
//
// Config precedence is built-in defaults < appsettings.json < environment.
// A bad file value is reported as a warning and the default is kept, and
// Limits are sanitized. An explicitly empty DATABASE_URL fails fast. The
// janitor deletes expired rounds and sessions each interval and stops with
// its context; a nil pool or a disabled flag runs nothing. MemoryStore is
// test-only and implements the round, user, and session ports. CryptoRand
// and UUIDv7Gen draw from crypto/rand and fall back to time/uuid4 if it
// fails. The JSON log handler emits timestamp/level/message keys and tags
// every line with ServiceName.
package infra
