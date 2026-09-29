package oauth

import (
	"context"

	"github.com/coreos/go-oidc/v3/oidc"
	"golang.org/x/oauth2"
	"golang.org/x/oauth2/google"

	"mempalace/internal/domain"
	"mempalace/internal/service"
)

// Google is an OIDC Relying Party for accounts.google.com.
type Google struct {
	cfg      oauth2.Config
	verifier *oidc.IDTokenVerifier
}

// NewGoogle discovers Google OIDC and wires a Relying Party for clientID.
func NewGoogle(ctx context.Context, clientID, clientSecret, redirectURL string) (*Google, error) {
	provider, err := oidc.NewProvider(ctx, "https://accounts.google.com")
	if err != nil {
		return nil, err
	}
	return &Google{
		cfg: oauth2.Config{
			ClientID:     clientID,
			ClientSecret: clientSecret,
			RedirectURL:  redirectURL,
			Endpoint:     google.Endpoint,
			Scopes:       []string{oidc.ScopeOpenID, "profile", "email"},
		},
		verifier: provider.Verifier(&oidc.Config{ClientID: clientID}),
	}, nil
}

// NewGoogleForTest builds a Google RP without discovery (tests inject verifier).
func newGoogleWith(cfg oauth2.Config, verifier *oidc.IDTokenVerifier) *Google {
	return &Google{cfg: cfg, verifier: verifier}
}

// AuthURL builds the Google login URL with a PKCE S256 challenge and nonce.
func (g *Google) AuthURL(state, verifier, nonce string) string {
	return g.cfg.AuthCodeURL(state,
		oauth2.SetAuthURLParam("code_challenge", Challenge(verifier)),
		oauth2.SetAuthURLParam("code_challenge_method", "S256"),
		oauth2.SetAuthURLParam("nonce", nonce))
}

// Exchange swaps the code for tokens, verifies the ID token and nonce, and
// normalizes an OAuthProfile; unverified emails are rejected.
func (g *Google) Exchange(ctx context.Context, code, verifier, nonce string) (service.OAuthProfile, error) {
	token, err := g.cfg.Exchange(ctx, code, oauth2.SetAuthURLParam("code_verifier", verifier))
	if err != nil {
		return service.OAuthProfile{}, service.ErrAuthFailed
	}
	raw, ok := token.Extra("id_token").(string)
	if !ok || raw == "" {
		return service.OAuthProfile{}, service.ErrAuthFailed
	}
	idToken, err := g.verifier.Verify(ctx, raw)
	if err != nil {
		return service.OAuthProfile{}, service.ErrAuthFailed
	}
	if idToken.Nonce != nonce {
		return service.OAuthProfile{}, service.ErrAuthFailed
	}
	var claims struct {
		Sub           string `json:"sub"`
		Email         string `json:"email"`
		EmailVerified bool   `json:"email_verified"`
		Name          string `json:"name"`
		Picture       string `json:"picture"`
	}
	if err := idToken.Claims(&claims); err != nil {
		return service.OAuthProfile{}, service.ErrAuthFailed
	}
	if claims.Sub == "" || claims.Email == "" || !claims.EmailVerified {
		return service.OAuthProfile{}, service.ErrAuthFailed
	}
	return service.OAuthProfile{
		Provider:    domain.ProviderGoogle,
		ProviderSub: claims.Sub,
		Email:       claims.Email,
		EmailVerify: claims.EmailVerified,
		Name:        claims.Name,
		AvatarURL:   claims.Picture,
	}, nil
}
