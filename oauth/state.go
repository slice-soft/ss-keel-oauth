package oauth

import (
	"crypto/subtle"
	"net/url"
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"
	"golang.org/x/oauth2"
)

const stateTTL = 10 * time.Minute

// flowCookie carries the state and the PKCE verifier of one login between the
// redirect to the provider and the callback. It is HttpOnly, SameSite=Lax
// (sent on the provider's top-level redirect back) and scoped to the
// callback path.
type flowCookie struct {
	name, path string
	secure     bool
}

func newFlowCookie(name ProviderName, redirectURL string) flowCookie {
	fc := flowCookie{name: "keel_oauth_" + string(name), path: "/"}
	if u, err := url.Parse(redirectURL); err == nil {
		if u.Path != "" {
			fc.path = u.Path
		}
		fc.secure = u.Scheme == "https"
	}
	return fc
}

func (fc flowCookie) set(c *fiber.Ctx, state, verifier string) {
	c.Cookie(&fiber.Cookie{
		Name:     fc.name,
		Value:    state + "." + verifier,
		Path:     fc.path,
		MaxAge:   int(stateTTL.Seconds()),
		Expires:  time.Now().Add(stateTTL),
		HTTPOnly: true,
		Secure:   fc.secure,
		SameSite: fiber.CookieSameSiteLaxMode,
	})
}

// take reads and clears the cookie, so a state is usable once.
func (fc flowCookie) take(c *fiber.Ctx) (state, verifier string, ok bool) {
	raw := c.Cookies(fc.name)
	c.Cookie(&fiber.Cookie{
		Name: fc.name, Value: "", Path: fc.path, MaxAge: -1, Expires: time.Unix(0, 0),
		HTTPOnly: true, Secure: fc.secure, SameSite: fiber.CookieSameSiteLaxMode,
	})
	state, verifier, ok = strings.Cut(raw, ".")
	return state, verifier, ok && state != "" && verifier != ""
}

func statesEqual(a, b string) bool {
	return subtle.ConstantTimeCompare([]byte(a), []byte(b)) == 1
}

func newVerifier() string { return oauth2.GenerateVerifier() }
