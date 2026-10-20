// Package game holds the pure exercise rules: types, tunable limits,
// sequence generation, answer checking, and rounds. It depends on the
// standard library only; randomness arrives as a Rand parameter.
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
// A Round is single-use: the first check stamps CheckedAt, and the rounds
// service rejects later checks.
package game
