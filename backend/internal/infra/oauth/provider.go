package oauth

import (
	"context"

	"mempalace/internal/service"
	authsvc "mempalace/internal/service/auth"
)

type Providers struct {
	Google  *Google
	GitHub  *GitHub
	Pending *Pending
}

func (p *Providers) Enabled(name string) bool {
	switch name {
	case "google":
		return p.Google != nil
	case "github":
		return p.GitHub != nil
	default:
		return false
	}
}

func (p *Providers) Names() []string {
	var out []string
	if p.Google != nil {
		out = append(out, "google")
	}
	if p.GitHub != nil {
		out = append(out, "github")
	}
	return out
}

func (p *Providers) Exchange(ctx context.Context, provider, code, verifier, nonce string) (authsvc.OAuthProfile, error) {
	switch provider {
	case "google":
		if p.Google == nil {
			return authsvc.OAuthProfile{}, service.ErrAuthFailed
		}
		return p.Google.Exchange(ctx, code, verifier, nonce)
	case "github":
		if p.GitHub == nil {
			return authsvc.OAuthProfile{}, service.ErrAuthFailed
		}
		return p.GitHub.Exchange(ctx, code, verifier)
	default:
		return authsvc.OAuthProfile{}, service.ErrAuthFailed
	}
}

func (p *Providers) AuthURL(provider, state, verifier, nonce string) (string, error) {
	switch provider {
	case "google":
		if p.Google == nil {
			return "", service.ErrAuthFailed
		}
		return p.Google.AuthURL(state, verifier, nonce), nil
	case "github":
		if p.GitHub == nil {
			return "", service.ErrAuthFailed
		}
		return p.GitHub.AuthURL(state, verifier), nil
	default:
		return "", service.ErrAuthFailed
	}
}
