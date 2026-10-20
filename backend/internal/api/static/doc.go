// Package static serves the frontend whitelist. Path traversal and directory
// reads are rejected, and HTML is sent Cache-Control: no-store so the Back
// button cannot replay a memorization sequence. Unknown /api paths and wrong
// methods on /api routes return JSON 404/405 instead of the SPA fallback.
package static
