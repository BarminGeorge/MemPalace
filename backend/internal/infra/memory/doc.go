// Package memory provides an in-memory store for tests. MemoryStore
// implements the round, user, and session ports behind one mutex and a
// shared TTL clock; the server never selects it.
package memory
