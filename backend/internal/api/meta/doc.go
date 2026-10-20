// Package meta serves the operational endpoints: public config, version, and
// the database health probe. Config publishes only the public subset of
// game limits, so the UI and backend validation cannot disagree.
package meta
