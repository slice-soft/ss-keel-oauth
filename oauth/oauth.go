package oauth

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"net/url"
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/slice-soft/ss-keel-core/contracts"
	"github.com/slice-soft/ss-keel-core/core/httpx"
	"golang.org/x/oauth2"
)

// OAuth is the main entry point for the ss-keel-oauth addon.
//
// Typical setup in cmd/main.go:
//
//	oauthManager := oauth.New(oauth.Config{
//	    Google: &oauth.ProviderConfig{...},
//	    Signer: jwtAddon,
//	    Logger: appLogger,
//	})
//	app.RegisterController(oauth.NewController(oauthManager))
type OAuth struct {
	cfg       Config
	providers map[ProviderName]provider
	events    chan contracts.PanelEvent
}

// New creates an OAuth manager from the given Config.
// Only providers with a complete ProviderConfig are activated.
// Panics if Config.Signer is nil.
func New(cfg Config) *OAuth {
	if cfg.Signer == nil {
		panic("ss-keel-oauth: Config.Signer is required — pass a TokenSigner (e.g., from ss-keel-jwt)")
	}

	o := &OAuth{
		cfg:       cfg,
		providers: make(map[ProviderName]provider),
		events:    make(chan contracts.PanelEvent, 256),
	}

	if providerConfigReady(cfg.Google) {
		o.providers[ProviderGoogle] = newGoogleProvider(cfg.Google)
	} else if cfg.Google != nil && cfg.Logger != nil {
		cfg.Logger.Warn("oauth[%s]: provider config incomplete; skipping route registration", ProviderGoogle)
	}
	if providerConfigReady(cfg.GitHub) {
		o.providers[ProviderGitHub] = newGitHubProvider(cfg.GitHub)
	} else if cfg.GitHub != nil && cfg.Logger != nil {
		cfg.Logger.Warn("oauth[%s]: provider config incomplete; skipping route registration", ProviderGitHub)
	}
	if providerConfigReady(cfg.GitLab) {
		o.providers[ProviderGitLab] = newGitLabProvider(cfg.GitLab)
	} else if cfg.GitLab != nil && cfg.Logger != nil {
		cfg.Logger.Warn("oauth[%s]: provider config incomplete; skipping route registration", ProviderGitLab)
	}

	return o
}

func providerConfigReady(pc *ProviderConfig) bool {
	if pc == nil {
		return false
	}
	return strings.TrimSpace(pc.ClientID) != "" &&
		strings.TrimSpace(pc.ClientSecret) != "" &&
		strings.TrimSpace(pc.RedirectURL) != ""
}

// LoginHandler returns a handler that redirects the browser to the
// provider's OAuth2 authorization page.
//
// It sets a short-lived cookie with a random state and a PKCE verifier; the
// callback accepts only a request that returns the same state from the same
// browser.
//
// Use NewController to register all routes at once, or call this directly
// if you need a custom route path:
//
//	httpx.GET("/sign-in/google", oauthManager.LoginHandler(oauth.ProviderGoogle))
func (o *OAuth) LoginHandler(name ProviderName) func(*httpx.Ctx) error {
	p, ok := o.providers[name]
	if !ok {
		return providerNotConfigured(name)
	}
	return func(c *httpx.Ctx) error {
		cfg := requestConfig(c, p.config())
		cookie := newFlowCookie(name, cfg.RedirectURL)
		state, err := generateState()
		if err != nil {
			return fiber.NewError(fiber.StatusInternalServerError, "failed to generate oauth state")
		}
		verifier := newVerifier()
		cookie.set(c.Ctx, state, verifier)
		o.emit("login", "info", map[string]any{"provider": string(name), "result": "flow_started"})
		url := cfg.AuthCodeURL(state, oauth2.AccessTypeOnline, oauth2.S256ChallengeOption(verifier))
		return c.Redirect(url)
	}
}

// CallbackHandler returns a handler that:
//  1. Checks the state against the login cookie (CSRF) and clears it.
//  2. Exchanges the authorization code, with the PKCE verifier, for a token.
//  3. Fetches the normalized UserInfo from the provider.
//  4. Signs a JWT via Config.Signer — Config.OnLogin decides its subject and
//     claims; by default subject "<provider>:<user-id>".
//  5. Returns JSON {"token": "<jwt>"} or redirects to
//     Config.RedirectOnSuccess#token=<jwt>.
//
// Use NewController to register all routes at once, or call this directly
// if you need a custom route path:
//
//	httpx.GET("/sign-in/google/callback", oauthManager.CallbackHandler(oauth.ProviderGoogle))
func (o *OAuth) CallbackHandler(name ProviderName) func(*httpx.Ctx) error {
	p, ok := o.providers[name]
	if !ok {
		return providerNotConfigured(name)
	}
	fail := func(status int, reason string) error {
		o.emit("callback", "error", map[string]any{"provider": string(name), "result": "error", "error": reason})
		return fiber.NewError(status, reason)
	}

	return func(c *httpx.Ctx) error {
		cfg := requestConfig(c, p.config())
		wantState, verifier, hasCookie := newFlowCookie(name, cfg.RedirectURL).take(c.Ctx)

		if providerErr := c.Query("error"); providerErr != "" {
			return fail(fiber.StatusBadRequest, "oauth provider returned "+sanitizeProviderError(providerErr))
		}
		code := c.Query("code")
		if code == "" {
			return fail(fiber.StatusBadRequest, "missing oauth code")
		}
		if !hasCookie {
			return fail(fiber.StatusBadRequest, "oauth state cookie missing or expired; start the login again")
		}
		if !statesEqual(c.Query("state"), wantState) {
			return fail(fiber.StatusUnauthorized, "oauth state mismatch")
		}

		ctx, cancel := context.WithTimeout(withTracedClient(c.UserContext()), o.httpTimeout())
		defer cancel()

		token, err := cfg.Exchange(ctx, code, oauth2.VerifierOption(verifier))
		if err != nil {
			o.logWarn("CallbackHandler[%s]: exchange failed: %v", name, err)
			return fail(fiber.StatusUnauthorized, "oauth exchange failed")
		}

		userInfo, err := p.userInfo(ctx, token)
		if err != nil {
			o.logWarn("CallbackHandler[%s]: user info failed: %v", name, err)
			return fail(fiber.StatusBadGateway, "failed to fetch user info")
		}

		subject := fmt.Sprintf("%s:%s", name, userInfo.ID)
		claims := map[string]any{
			"email":          userInfo.Email,
			"email_verified": userInfo.EmailVerified,
			"name":           userInfo.Name,
			"avatar_url":     userInfo.AvatarURL,
			"provider":       string(userInfo.Provider),
		}
		if o.cfg.OnLogin != nil {
			subject, claims, err = o.cfg.OnLogin(c, *userInfo)
			if err != nil {
				o.emit("callback", "warn", map[string]any{"provider": string(name), "user_id": userInfo.ID, "result": "rejected"})
				return err
			}
		}

		jwt, err := o.cfg.Signer.Sign(subject, claims)
		if err != nil {
			o.logWarn("CallbackHandler[%s]: sign failed: %v", name, err)
			return fail(fiber.StatusInternalServerError, "token signing failed")
		}

		o.emit("callback", "info", map[string]any{"provider": string(name), "user_id": userInfo.ID, "result": "ok"})

		if o.cfg.RedirectOnSuccess != "" {
			param := o.cfg.RedirectTokenParam
			if param == "" {
				param = "token"
			}
			sep := "#"
			if o.cfg.RedirectTokenInQuery {
				sep = "?"
				if strings.Contains(o.cfg.RedirectOnSuccess, "?") {
					sep = "&"
				}
			}
			c.Set(fiber.HeaderCacheControl, "no-store")
			c.Set("Referrer-Policy", "no-referrer")
			return c.Redirect(o.cfg.RedirectOnSuccess + sep + url.QueryEscape(param) + "=" + url.QueryEscape(jwt))
		}
		c.Set(fiber.HeaderCacheControl, "no-store")
		return c.JSON(fiber.Map{"token": jwt})
	}
}

// requestConfig resolves a relative RedirectURL ("/auth/google/callback")
// against the request's scheme and host, so one configuration serves every
// host the API answers on — e.g. one subdomain per tenant. Register each
// resulting callback URL with the provider. Behind a proxy, configure
// trusted proxies so the scheme comes from X-Forwarded-Proto.
func requestConfig(c *httpx.Ctx, base *oauth2.Config) *oauth2.Config {
	if !strings.HasPrefix(base.RedirectURL, "/") {
		return base
	}
	cfg := *base
	cfg.RedirectURL = c.Protocol() + "://" + c.Hostname() + base.RedirectURL
	return &cfg
}

func (o *OAuth) httpTimeout() time.Duration {
	if o.cfg.HTTPTimeout > 0 {
		return o.cfg.HTTPTimeout
	}
	return 10 * time.Second
}

func (o *OAuth) emit(label, level string, detail map[string]any) {
	o.tryEmit(contracts.PanelEvent{Timestamp: time.Now(), AddonID: "oauth", Label: label, Level: level, Detail: detail})
}

// sanitizeProviderError keeps the error code a provider sends back (e.g.
// access_denied) short and printable before it reaches a response.
func sanitizeProviderError(s string) string {
	var b strings.Builder
	for _, r := range s {
		if b.Len() >= 64 {
			break
		}
		if r == '_' || r == '-' || r == '.' || (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') {
			b.WriteRune(r)
		}
	}
	return b.String()
}

func (o *OAuth) logWarn(format string, args ...interface{}) {
	if o.cfg.Logger != nil {
		o.cfg.Logger.Warn(format, args...)
	}
}

// tryEmit sends a PanelEvent to the events channel without blocking.
// Events are silently dropped when the channel buffer is full.
func (o *OAuth) tryEmit(e contracts.PanelEvent) {
	select {
	case o.events <- e:
	default:
	}
}

func providerNotConfigured(name ProviderName) func(*httpx.Ctx) error {
	return func(c *httpx.Ctx) error {
		return fiber.NewError(fiber.StatusNotFound, fmt.Sprintf("oauth provider %q not configured", name))
	}
}

// generateState returns a cryptographically random hex string used as the
// OAuth2 state parameter to prevent CSRF attacks.
func generateState() (string, error) {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}
