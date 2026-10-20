// Package oauth logs users in through Google OIDC and GitHub OAuth2 with
// PKCE S256, state, and nonce, then normalizes verified profiles for
// service.Login. A nil provider entry means that upstream is disabled.
//
// Google verifies the ID token and its nonce and rejects unverified emails.
// GitHub is OAuth2-only, reading the profile plus the verified primary
// email. Provider rejections return service.ErrAuthFailed; network, 5xx, and
// 429 failures wrap service.ErrUnavailable so an outage is not logged as a
// bad login. Pending stores state to verifier+nonce for 10 minutes and
// consumes each state exactly once (replay protection). Challenge is
// base64url(sha256(verifier)).
//
// ponytail: Pending is in-memory and single replica only; use sticky routing
// or a shared store if replicas ever serve OAuth callbacks.
package oauth
