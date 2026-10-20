package oauth

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"golang.org/x/oauth2"
	"golang.org/x/oauth2/github"

	"mempalace/internal/domain/identity"
	"mempalace/internal/service"
	authsvc "mempalace/internal/service/auth"
)

type GitHub struct {
	cfg    oauth2.Config
	client *http.Client
}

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

func (g *GitHub) AuthURL(state, verifier string) string {
	return g.cfg.AuthCodeURL(state,
		oauth2.SetAuthURLParam("code_challenge", Challenge(verifier)),
		oauth2.SetAuthURLParam("code_challenge_method", "S256"))
}

func (g *GitHub) Exchange(ctx context.Context, code, verifier string) (authsvc.OAuthProfile, error) {
	token, err := g.cfg.Exchange(ctx, code, oauth2.SetAuthURLParam("code_verifier", verifier))
	if err != nil {
		return authsvc.OAuthProfile{}, tokenExchangeError("github", err)
	}
	user, err := g.fetchUser(ctx, token.AccessToken)
	if err != nil {
		return authsvc.OAuthProfile{}, providerRequestError("user", err)
	}
	if user.Email == "" {
		email, err := g.fetchPrimaryEmail(ctx, token.AccessToken)
		if err != nil {
			return authsvc.OAuthProfile{}, providerRequestError("emails", err)
		}
		if email == "" {
			return authsvc.OAuthProfile{}, service.ErrAuthFailed
		}
		user.Email = email
	}
	if user.ID == 0 || user.Email == "" {
		return authsvc.OAuthProfile{}, service.ErrAuthFailed
	}
	return authsvc.OAuthProfile{
		Provider:    identity.ProviderGitHub,
		ProviderSub: fmt.Sprintf("%d", user.ID),
		Email:       user.Email,
		EmailVerify: true,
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

func (g *GitHub) fetchUser(ctx context.Context, accessToken string) (ghUser, error) {
	req, _ := http.NewRequestWithContext(ctx, "GET", "https://api.github.com/user", nil)
	req.Header.Set("Authorization", "Bearer "+accessToken)
	req.Header.Set("Accept", "application/vnd.github+json")
	res, err := g.client.Do(req)
	if err != nil {
		return ghUser{}, err
	}
	defer func() { _ = res.Body.Close() }()
	if res.StatusCode != http.StatusOK {
		return ghUser{}, &statusError{op: "user", status: res.StatusCode}
	}
	var user ghUser
	if err := json.NewDecoder(res.Body).Decode(&user); err != nil {
		return ghUser{}, err
	}
	if user.Name == "" {
		user.Name = user.Login
	}
	return user, nil
}

type ghEmail struct {
	Email    string `json:"email"`
	Primary  bool   `json:"primary"`
	Verified bool   `json:"verified"`
}

func (g *GitHub) fetchPrimaryEmail(ctx context.Context, accessToken string) (string, error) {
	req, _ := http.NewRequestWithContext(ctx, "GET", "https://api.github.com/user/emails", nil)
	req.Header.Set("Authorization", "Bearer "+accessToken)
	req.Header.Set("Accept", "application/vnd.github+json")
	res, err := g.client.Do(req)
	if err != nil {
		return "", err
	}
	defer func() { _ = res.Body.Close() }()
	if res.StatusCode != http.StatusOK {
		return "", &statusError{op: "emails", status: res.StatusCode}
	}
	var emails []ghEmail
	if err := json.NewDecoder(res.Body).Decode(&emails); err != nil {
		return "", err
	}
	return selectPrimaryEmail(emails)
}

// selectPrimaryEmail rejects an account without a verified primary address.
// That is a user-side rejection, not a provider outage.
func selectPrimaryEmail(emails []ghEmail) (string, error) {
	for _, e := range emails {
		if e.Primary && e.Verified {
			return e.Email, nil
		}
	}
	return "", service.ErrAuthFailed
}
