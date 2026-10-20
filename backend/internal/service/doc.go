// Package service is the application layer of MemPalace. It is split into
// rounds (create/check use-cases) and auth (login, session lookup, logout).
// Both depend on domain plus the standard library only; storage arrives
// through ports, never as SQL, HTTP codes, or HTML. Shared sentinel errors
// and the IDGen port live here so both modules can use them.
package service
