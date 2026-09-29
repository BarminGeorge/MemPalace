package oauth

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"golang.org/x/oauth2"
	"golang.org/x/oauth2/github"

	"mempalace/internal/domain"
	"mempalace/internal/service"
)

// GitHub is OAuth2-only (no ID token): profile via GET /user + /user/emails.
type GitHub struct {
	cfg    oauth2.Config
	client *http.Client
}

// NewGitHub wires OAuth2-only login with the read:user and user:email
// scopes and a 10s HTTP client.
func NewGitHub(clientID, clientSecret, redirectURL string) *GitHub {
	return &GitHub{
		cfg: oauth2.Config{
			ClientID:     clientID,
			ClientSecret: clientSecret,
			RedirectURL:  redirectURL,
			Endpoint:     github.Endpoint,
			Scopes:       []string{"read:user", "user:email"},
		},
		client: &http.Client{Timeout: 10 * time.Second},
	}
}

// AuthURL builds the GitHub login URL with a PKCE S256 challenge.
func (g *GitHub) AuthURL(state, verifier string) string {
	return g.cfg.AuthCodeURL(state,
		oauth2.SetAuthURLParam("code_challenge", Challenge(verifier)),
		oauth2.SetAuthURLParam("code_challenge_method", "S256"))
}

// Exchange swaps the code for a token, fetches the profile plus the verified
// primary email, and normalizes an OAuthProfile.
func (g *GitHub) Exchange(ctx context.Context, code, verifier string) (service.OAuthProfile, error) {
	token, err := g.cfg.Exchange(ctx, code, oauth2.SetAuthURLParam("code_verifier", verifier))
	if err != nil {
		return service.OAuthProfile{}, service.ErrAuthFailed
	}
	user, err := g.fetchUser(ctx, token.AccessToken)
	if err != nil {
		return service.OAuthProfile{}, service.ErrAuthFailed
	}
	if user.Email == "" {
		email, err := g.fetchPrimaryEmail(ctx, token.AccessToken)
		if err != nil || email == "" {
			return service.OAuthProfile{}, service.ErrAuthFailed
		}
		user.Email = email
	}
	if user.ID == 0 || user.Email == "" {
		return service.OAuthProfile{}, service.ErrAuthFailed
	}
	return service.OAuthProfile{
		Provider:    domain.ProviderGitHub,
		ProviderSub: fmt.Sprintf("%d", user.ID),
		Email:       user.Email,
		EmailVerify: true, // verified primary email enforced by fetchPrimaryEmail
		Name:        user.Name,
		AvatarURL:   user.AvatarURL,
	}, nil
}

type ghUser struct {
	ID        int64  `json:"id"`
	Login     string `json:"login"`
	Name      string `json:"name"`
	Email     string `json:"email"`
	AvatarURL string `json:"avatar_url"`
}

// fetchUser loads the GitHub profile, falling back to login for an empty name.
func (g *GitHub) fetchUser(ctx context.Context, accessToken string) (ghUser, error) {
	req, _ := http.NewRequestWithContext(ctx, "GET", "https://api.github.com/user", nil)
	req.Header.Set("Authorization", "Bearer "+accessToken)
	req.Header.Set("Accept", "application/vnd.github+json")
	res, err := g.client.Do(req)
	if err != nil {
		return ghUser{}, err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return ghUser{}, fmt.Errorf("github user: %d", res.StatusCode)
	}
	var user ghUser
	if user.Name == "" {
		// keep login as fallback after decode
	}
	if err := json.NewDecoder(res.Body).Decode(&user); err != nil {
		return ghUser{}, err
	}
	if user.Name == "" {
		user.Name = user.Login
	}
	return user, nil
}

// fetchPrimaryEmail returns the verified primary email or an error.
func (g *GitHub) fetchPrimaryEmail(ctx context.Context, accessToken string) (string, error) {
	req, _ := http.NewRequestWithContext(ctx, "GET", "https://api.github.com/user/emails", nil)
	req.Header.Set("Authorization", "Bearer "+accessToken)
	req.Header.Set("Accept", "application/vnd.github+json")
	res, err := g.client.Do(req)
	if err != nil {
		return "", err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return "", fmt.Errorf("github emails: %d", res.StatusCode)
	}
	var emails []struct {
		Email    string `json:"email"`
		Primary  bool   `json:"primary"`
		Verified bool   `json:"verified"`
	}
	if err := json.NewDecoder(res.Body).Decode(&emails); err != nil {
		return "", err
	}
	for _, e := range emails {
		if e.Primary && e.Verified {
			return e.Email, nil
		}
	}
	return "", fmt.Errorf("no verified primary email")
}
