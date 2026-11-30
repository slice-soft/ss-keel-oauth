package oauth

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	"golang.org/x/oauth2"
	"golang.org/x/oauth2/github"
)

// gitHubAPI is a variable so tests can point it at a fake server.
var gitHubAPI = "https://api.github.com"

type githubProvider struct {
	cfg *oauth2.Config
}

var _ provider = (*githubProvider)(nil)

func newGitHubProvider(pc *ProviderConfig) *githubProvider {
	scopes := pc.Scopes
	if len(scopes) == 0 {
		scopes = []string{"read:user", "user:email"}
	}
	return &githubProvider{
		cfg: &oauth2.Config{
			ClientID:     pc.ClientID,
			ClientSecret: pc.ClientSecret,
			RedirectURL:  pc.RedirectURL,
			Scopes:       scopes,
			Endpoint:     github.Endpoint,
		},
	}
}

func (p *githubProvider) providerName() ProviderName { return ProviderGitHub }
func (p *githubProvider) config() *oauth2.Config     { return p.cfg }

type githubUserResponse struct {
	ID        int    `json:"id"`
	Name      string `json:"name"`
	AvatarURL string `json:"avatar_url"`
	Email     string `json:"email"`
}

type githubEmailEntry struct {
	Email    string `json:"email"`
	Primary  bool   `json:"primary"`
	Verified bool   `json:"verified"`
}

func (p *githubProvider) userInfo(ctx context.Context, token *oauth2.Token) (*UserInfo, error) {
	client := p.cfg.Client(ctx, token)

	resp, err := getWithContext(ctx, client, gitHubAPI+"/user")
	if err != nil {
		return nil, fmt.Errorf("github: fetch user: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("github: user responded %d", resp.StatusCode)
	}

	var u githubUserResponse
	if err := json.NewDecoder(resp.Body).Decode(&u); err != nil {
		return nil, fmt.Errorf("github: decode user: %w", err)
	}

	// /user shows the public email, which may be empty or unverified;
	// /user/emails (scope user:email) says which addresses GitHub verified.
	email, verified := u.Email, false
	if emails, err := gitHubEmails(ctx, client); err == nil {
		email, verified = pickGitHubEmail(u.Email, emails)
	}

	return &UserInfo{
		Provider:      ProviderGitHub,
		ID:            fmt.Sprintf("%d", u.ID),
		Email:         email,
		EmailVerified: verified,
		Name:          u.Name,
		AvatarURL:     u.AvatarURL,
	}, nil
}

// pickGitHubEmail prefers the public email when GitHub verified it, then the
// verified primary one. An address GitHub did not verify is returned as
// unverified.
func pickGitHubEmail(public string, emails []githubEmailEntry) (string, bool) {
	for _, e := range emails {
		if public != "" && strings.EqualFold(e.Email, public) && e.Verified {
			return e.Email, true
		}
	}
	for _, e := range emails {
		if e.Primary && e.Verified {
			return e.Email, true
		}
	}
	return public, false
}

// gitHubEmails lists the user's addresses with their verification state.
func gitHubEmails(ctx context.Context, client *http.Client) ([]githubEmailEntry, error) {
	resp, err := getWithContext(ctx, client, gitHubAPI+"/user/emails")
	if err != nil {
		return nil, fmt.Errorf("github: fetch emails: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("github: emails responded %d", resp.StatusCode)
	}
	var emails []githubEmailEntry
	if err := json.NewDecoder(resp.Body).Decode(&emails); err != nil {
		return nil, fmt.Errorf("github: decode emails: %w", err)
	}
	return emails, nil
}
