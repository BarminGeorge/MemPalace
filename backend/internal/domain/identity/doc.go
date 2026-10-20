// Package identity holds login identity: OAuth providers, users, and
// sessions. It depends on the standard library only.
//
// A User's identity key is (Provider, ProviderSub); email is informational
// and never links identities across providers (anti-takeover). A Session
// stores only the sha256 hex of the token, the raw token lives only in the
// cookie, and it is expired past either the sliding or the absolute
// deadline.
package identity
