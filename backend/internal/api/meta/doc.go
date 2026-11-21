// Package meta serves the operational endpoints: public config, version, and
// the health probes. Config publishes only the public subset of game limits,
// so the UI and backend validation cannot disagree. Readiness (/readyz and
// its /healthz alias) checks the database; liveness (/livez) only proves the
// process can answer, so a database outage drains traffic instead of
// restarting every replica.
package meta
