package oauth

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	"golang.org/x/oauth2"
)

const gitlabDefaultBaseURL = "https://gitlab.com"

type gitlabProvider struct {
	cfg     *oauth2.Config
	baseURL string
}

var _ provider = (*gitlabProvider)(nil)

func newGitLabProvider(pc *ProviderConfig) *gitlabProvider {
	scopes := pc.Scopes
	if len(scopes) == 0 {
		scopes = []string{"read_user"}
	}
	base := strings.TrimRight(strings.TrimSpace(pc.BaseURL), "/")
	if base == "" {
		base = gitlabDefaultBaseURL
	}
	return &gitlabProvider{
		baseURL: base,
		cfg: &oauth2.Config{
			ClientID:     pc.ClientID,
			ClientSecret: pc.ClientSecret,
			RedirectURL:  pc.RedirectURL,
			Scopes:       scopes,
			Endpoint: oauth2.Endpoint{
				AuthURL:  base + "/oauth/authorize",
				TokenURL: base + "/oauth/token",
			},
		},
	}
}

func (p *gitlabProvider) providerName() ProviderName { return ProviderGitLab }
func (p *gitlabProvider) config() *oauth2.Config     { return p.cfg }

type gitlabUserResponse struct {
	ID        int    `json:"id"`
	Name      string `json:"name"`
	Email     string `json:"email"`
	AvatarURL string `json:"avatar_url"`
	// ConfirmedAt is null until the user confirms their email.
	ConfirmedAt *string `json:"confirmed_at"`
}

func (p *gitlabProvider) userInfo(ctx context.Context, token *oauth2.Token) (*UserInfo, error) {
	client := p.cfg.Client(ctx, token)
	resp, err := getWithContext(ctx, client, p.baseURL+"/api/v4/user")
	if err != nil {
		return nil, fmt.Errorf("gitlab: fetch user: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("gitlab: user responded %d", resp.StatusCode)
	}

	var u gitlabUserResponse
	if err := json.NewDecoder(resp.Body).Decode(&u); err != nil {
		return nil, fmt.Errorf("gitlab: decode user: %w", err)
	}

	return &UserInfo{
		Provider:      ProviderGitLab,
		ID:            fmt.Sprintf("%d", u.ID),
		Email:         u.Email,
		EmailVerified: u.Email != "" && u.ConfirmedAt != nil && *u.ConfirmedAt != "",
		Name:          u.Name,
		AvatarURL:     u.AvatarURL,
	}, nil
}
