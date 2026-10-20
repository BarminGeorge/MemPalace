// Package session owns the browser session cookie and the RequireSession
// middleware. Cookies are HttpOnly, SameSite=Lax, and Secure unless env is
// dev. The acting user is stored on the gin context under "user".
package session
