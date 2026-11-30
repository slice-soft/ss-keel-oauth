package oauth

import (
	"context"
	"net/http"

	"golang.org/x/oauth2"
)

// provider is the internal contract every OAuth2 backend must satisfy.
// Each supported provider (Google, GitHub, GitLab) implements this interface.
type provider interface {
	// providerName returns the constant that identifies this provider.
	providerName() ProviderName
	// config returns the underlying golang.org/x/oauth2 configuration.
	config() *oauth2.Config
	// userInfo exchanges an OAuth2 token for the normalized user profile.
	userInfo(ctx context.Context, token *oauth2.Token) (*UserInfo, error)
}

// getWithContext issues a GET bound to ctx, so the callback's timeout and
// trace apply to profile calls (http.Client.Get uses a background context).
func getWithContext(ctx context.Context, client *http.Client, url string) (*http.Response, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	return client.Do(req)
}
