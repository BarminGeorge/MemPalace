# Scenarios — API and validation

Scenario: Create round validates sliders
  Given the user sends length 2 and memorize_sec 200
  When they call POST /api/rounds
  Then the API returns 400 with an error message describing the valid ranges

Scenario: Check enforces strict 100 percent match
  Given a round with expected ["red","blue"] exists and is unchecked
  When they call POST /api/rounds/{id}/check with ["red","green"]
  Then the API returns 200 with success false and a per-position diff array

Scenario: Double check is rejected
  Given a round was already checked
  When they call POST /api/rounds/{id}/check again
  Then the API returns 404 with a round-expired error message

Scenario: Health check reports readiness
  Given the Go server and PostgreSQL are running
  When they call GET /healthz
  Then the API returns 200 with ok true
