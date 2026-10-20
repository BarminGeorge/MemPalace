// Package rounds owns the round HTTP endpoints. Handlers bind strict JSON,
// delegate to the rounds service, and map the result to JSON; no game rule
// lives here. Ranges are validated manually because they come from runtime
// config.
package rounds
