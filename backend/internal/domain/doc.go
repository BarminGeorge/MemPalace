// Package domain is the pure rules layer of MemPalace. It is split into
// game (exercise types, limits, generation, answer checking, rounds) and
// identity (users, providers, sessions). Both subpackages depend on the
// standard library only, randomness arrives as a Rand parameter, and they
// never touch storage, time, or HTTP.
package domain
