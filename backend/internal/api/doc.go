// Package api is the HTTP edge of MemPalace: route assembly, JSON DTO
// binding, and error-to-status mapping. It owns no business logic and never
// touches storage directly.
//
// Routes are assembled here from focused subpackages: auth (OAuth login),
// session (cookie + RequireSession), rounds (game endpoints), meta (config,
// version, health), static (frontend whitelist), middleware (metrics,
// logging, recovery), and httpx (shared response mapping). Behind the proxy,
// only loopback and RFC1918 peers are trusted, so a spoofed X-Forwarded-For
// is ignored.
package api
