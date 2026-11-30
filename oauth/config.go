package oauth

import (
	"time"

	"github.com/slice-soft/ss-keel-core/contracts"
	"github.com/slice-soft/ss-keel-core/core/httpx"
)

// ProviderName identifies an OAuth2 provider.
type ProviderName string

const (
	ProviderGoogle ProviderName = "google"
	ProviderGitHub ProviderName = "github"
	ProviderGitLab ProviderName = "gitlab"
)

// ProviderConfig holds the OAuth2 credentials for a single provider.
type ProviderConfig struct {
	// ClientID is the OAuth2 application client ID.
	ClientID string
	// ClientSecret is the OAuth2 application client secret.
	ClientSecret string
	// RedirectURL is the callback URL registered in the provider's console.
	// Example: "https://myapp.com/auth/google/callback". A path such as
	// "/auth/google/callback" is resolved against each request's scheme and
	// host (one subdomain per tenant); register every resulting URL with the
	// provider.
	RedirectURL string
	// Scopes overrides the default scopes for this provider.
	// Leave nil to use provider defaults.
	Scopes []string
	// BaseURL points GitLab at a self-managed instance, e.g.
	// "https://gitlab.example.com". Empty uses gitlab.com. Ignored by Google
	// and GitHub.
	BaseURL string
}

// LoginFunc maps a provider identity to the application's own user. It runs
// in the callback after the provider confirmed the user. Return the subject
// and claims of the JWT to issue, or an error to refuse the login (a
// *core.KError keeps its status, e.g. core.Forbidden).
type LoginFunc func(c *httpx.Ctx, info UserInfo) (subject string, claims map[string]any, err error)

// Config is the top-level configuration for the OAuth addon.
type Config struct {
	// Google, GitHub, GitLab — configure only the providers you need.
	// A provider is skipped when its config is nil or incomplete.
	Google *ProviderConfig
	GitHub *ProviderConfig
	GitLab *ProviderConfig

	// Signer signs the JWT returned to the client after a successful OAuth flow.
	// Typically satisfied by ss-keel-jwt. Required — New panics if nil.
	Signer contracts.TokenSigner

	// Logger is optional. Warn-level output is suppressed when nil.
	Logger contracts.Logger

	// OnLogin, when set, decides the JWT issued after a successful flow — for
	// example to find the local user by a verified email. When nil the JWT has
	// subject "<provider>:<id>" and the profile as claims.
	OnLogin LoginFunc

	// RedirectOnSuccess, when non-empty, causes the callback handler to redirect
	// the browser to this URL with the signed JWT in the URL fragment
	// (https://myapp.com/auth/done#token=<jwt>): a fragment is never sent to a
	// server, so the token stays out of access logs and Referer headers.
	// When empty the handler returns JSON: {"token": "<jwt>"}.
	RedirectOnSuccess string

	// RedirectTokenParam is the parameter name in the redirect URL.
	// Defaults to "token".
	RedirectTokenParam string

	// RedirectTokenInQuery puts the token in the query string instead of the
	// fragment (?token=<jwt>), the behaviour before v1.12. Only for clients
	// that cannot read the fragment.
	RedirectTokenInQuery bool

	// HTTPTimeout bounds each call to the provider (token exchange, profile).
	// Defaults to 10s.
	HTTPTimeout time.Duration
}
