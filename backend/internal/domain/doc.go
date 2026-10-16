// Package domain holds pure game rules: exercise types, tunable limits,
// sequence generation, and answer checking. It depends on the standard
// library only; randomness arrives as a Rand parameter, and it never
// touches storage, time, or HTTP.
//
// Limits holds everything tunable without recompiling. NumbersDomain is the
// exclusive upper bound (values 0..NumbersDomain-1), and Sanitized replaces
// any invalid value with its built-in default so bad config cannot break
// validation or generation. Generation repeats freely for numbers and
// colors; cards are dealt from a Fisher-Yates shuffle without repeats and
// cannot exceed the deck size. Diff marks a position true when it
// mismatches, counting positions missing from a short actual as mismatches.
// Answer checking enforces numbers in range, colors from the palette, and
// cards well-formed and unique.
//
// A Round is single-use: the first check stamps CheckedAt and hides it from
// later reads. A User's identity key is (Provider, ProviderSub); email is
// informational and never links identities across providers (anti-takeover).
// A Session stores only the sha256 hex of the token, the raw token lives
// only in the cookie, and it is expired past either the sliding or the
// absolute deadline.
package domain
