// Package config loads MemPalace settings. Precedence is built-in defaults
// < appsettings.json < environment. A bad file value is reported as a
// warning and the default is kept, and game limits are sanitized. An
// explicitly empty DATABASE_URL fails fast. The resolved source path is
// exposed in Config.Source and logged at startup.
package config
