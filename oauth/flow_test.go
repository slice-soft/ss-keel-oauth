package oauth_test

import (
	"context"

	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync"
	"testing"
	"time"

	"go.opentelemetry.io/otel"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/sdk/trace/tracetest"

	"github.com/gofiber/fiber/v2"
	"github.com/slice-soft/ss-keel-core/core"
	"github.com/slice-soft/ss-keel-core/core/httpx"
	"github.com/slice-soft/ss-keel-oauth/oauth"
)

// fakeGitLab is a minimal OAuth2 server: it remembers the PKCE challenge of
// each code and refuses an exchange whose verifier does not match it.
type fakeGitLab struct {
	srv         *httptest.Server
	mu          sync.Mutex
	challenge   string
	confirmedAt any
	userDelay   time.Duration
}

func newFakeGitLab(t *testing.T) *fakeGitLab {
	f := &fakeGitLab{confirmedAt: "2026-01-01T00:00:00Z"}
	mux := http.NewServeMux()
	mux.HandleFunc("/oauth/token", func(w http.ResponseWriter, r *http.Request) {
		_ = r.ParseForm()
		sum := sha256.Sum256([]byte(r.Form.Get("code_verifier")))
		f.mu.Lock()
		want := f.challenge
		f.mu.Unlock()
		if r.Form.Get("code") != "good-code" || base64.RawURLEncoding.EncodeToString(sum[:]) != want {
			w.WriteHeader(http.StatusBadRequest)
			_, _ = io.WriteString(w, `{"error":"invalid_grant"}`)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, `{"access_token":"at","token_type":"bearer"}`)
	})
	mux.HandleFunc("/api/v4/user", func(w http.ResponseWriter, r *http.Request) {
		if f.userDelay > 0 {
			select {
			case <-time.After(f.userDelay):
			case <-r.Context().Done():
				return
			}
		}
		if r.Header.Get("Authorization") != "Bearer at" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"id": 42, "name": "Ana Yule", "email": "ana@example.org", "confirmed_at": f.confirmedAt,
		})
	})
	f.srv = httptest.NewServer(mux)
	t.Cleanup(f.srv.Close)
	return f
}

type capturingSigner struct {
	subject string
	claims  map[string]any
}

func (s *capturingSigner) Sign(subject string, claims map[string]any) (string, error) {
	s.subject, s.claims = subject, claims
	return "jwt-for-" + subject, nil
}

type flow struct {
	app    *core.App
	fake   *fakeGitLab
	signer *capturingSigner
}

func newFlow(t *testing.T, mutate func(*oauth.Config)) *flow {
	return newFlowWith(t, mutate, nil)
}

func newFlowWith(t *testing.T, mutate func(*oauth.Config), before fiber.Handler) *flow {
	t.Helper()
	fake := newFakeGitLab(t)
	signer := &capturingSigner{}
	cfg := oauth.Config{
		GitLab: &oauth.ProviderConfig{
			ClientID: "id", ClientSecret: "secret", BaseURL: fake.srv.URL,
			RedirectURL: "https://api.example.org/auth/gitlab/callback",
		},
		Signer: signer,
	}
	if mutate != nil {
		mutate(&cfg)
	}
	app := core.New(core.KConfig{DisableHealth: true})
	if before != nil {
		app.Fiber().Use(before)
	}
	app.RegisterController(oauth.NewController(oauth.New(cfg)))
	return &flow{app: app, fake: fake, signer: signer}
}

func (f *flow) get(t *testing.T, target string, cookies ...*http.Cookie) *http.Response {
	t.Helper()
	req := httptest.NewRequest("GET", target, nil)
	for _, c := range cookies {
		req.AddCookie(c)
	}
	resp, err := f.app.Fiber().Test(req, -1)
	if err != nil {
		t.Fatal(err)
	}
	return resp
}

// login starts a flow and returns the state sent to the provider and the cookie.
func (f *flow) login(t *testing.T) (string, *http.Cookie) {
	t.Helper()
	resp := f.get(t, "/auth/gitlab")
	if resp.StatusCode != http.StatusFound {
		t.Fatalf("login status %d", resp.StatusCode)
	}
	loc, _ := url.Parse(resp.Header.Get("Location"))
	q := loc.Query()
	if q.Get("code_challenge_method") != "S256" || q.Get("code_challenge") == "" || q.Get("state") == "" {
		t.Fatalf("authorize URL lacks state or PKCE: %s", loc)
	}
	if !strings.HasPrefix(loc.String(), f.fake.srv.URL+"/oauth/authorize") {
		t.Fatalf("BaseURL not used: %s", loc)
	}
	f.fake.mu.Lock()
	f.fake.challenge = q.Get("code_challenge")
	f.fake.mu.Unlock()

	var cookie *http.Cookie
	for _, c := range resp.Cookies() {
		if c.Name == "keel_oauth_gitlab" {
			cookie = c
		}
	}
	if cookie == nil || !cookie.HttpOnly || !cookie.Secure || cookie.SameSite != http.SameSiteLaxMode || cookie.Path != "/auth/gitlab/callback" {
		t.Fatalf("flow cookie missing or weak: %+v", cookie)
	}
	if strings.Contains(loc.RawQuery, strings.SplitN(cookie.Value, ".", 2)[1]) {
		t.Fatal("PKCE verifier leaked into the authorize URL")
	}
	return q.Get("state"), cookie
}

func body(t *testing.T, resp *http.Response) map[string]any {
	t.Helper()
	var m map[string]any
	_ = json.NewDecoder(resp.Body).Decode(&m)
	return m
}

func TestFlow_HappyPathWithPKCE(t *testing.T) {
	f := newFlow(t, nil)
	state, cookie := f.login(t)

	resp := f.get(t, "/auth/gitlab/callback?code=good-code&state="+state, cookie)
	if resp.StatusCode != 200 {
		t.Fatalf("callback %d: %v", resp.StatusCode, body(t, resp))
	}
	if got := body(t, resp)["token"]; got != "jwt-for-gitlab:42" {
		t.Fatalf("token = %v", got)
	}
	if f.signer.claims["email_verified"] != true || f.signer.claims["email"] != "ana@example.org" {
		t.Fatalf("claims = %v", f.signer.claims)
	}
	if resp.Header.Get("Cache-Control") != "no-store" {
		t.Fatal("token response must not be cached")
	}
	cleared := false
	for _, c := range resp.Cookies() {
		if c.Name == "keel_oauth_gitlab" && c.Value == "" && (c.MaxAge < 0 || c.Expires.Before(time.Now())) {
			cleared = true
		}
	}
	if !cleared {
		t.Fatal("callback must clear the flow cookie (single use)")
	}
}

// Login CSRF: an attacker sends the victim to the callback with the
// attacker's own code. Without the victim's cookie, or with another state, the
// login must fail.
func TestFlow_RejectsCallbacksWithoutTheBrowsersState(t *testing.T) {
	f := newFlow(t, nil)
	state, cookie := f.login(t)

	if resp := f.get(t, "/auth/gitlab/callback?code=good-code&state="+state); resp.StatusCode != 400 {
		t.Fatalf("no cookie: %d", resp.StatusCode)
	}
	if resp := f.get(t, "/auth/gitlab/callback?code=good-code&state=attacker-state", cookie); resp.StatusCode != 401 {
		t.Fatalf("wrong state: %d", resp.StatusCode)
	}
	if resp := f.get(t, "/auth/gitlab/callback?code=good-code", cookie); resp.StatusCode != 401 {
		t.Fatalf("missing state: %d", resp.StatusCode)
	}
	if f.signer.subject != "" {
		t.Fatalf("a token was signed for a rejected callback: %s", f.signer.subject)
	}
}

func TestFlow_WrongVerifierIsRejectedByTheProvider(t *testing.T) {
	f := newFlow(t, nil)
	state, cookie := f.login(t)
	forged := &http.Cookie{Name: cookie.Name, Value: state + ".a-verifier-the-attacker-made-up-xxxxxxxxxxxxxxxxx"}
	if resp := f.get(t, "/auth/gitlab/callback?code=good-code&state="+state, forged); resp.StatusCode != 401 {
		t.Fatalf("exchange with a wrong verifier: %d", resp.StatusCode)
	}
}

func TestFlow_ProviderErrorIsReported(t *testing.T) {
	f := newFlow(t, nil)
	resp := f.get(t, "/auth/gitlab/callback?error=access_denied%3Cscript%3E&state=x")
	if b := body(t, resp); resp.StatusCode != 400 || b["message"] != "oauth provider returned access_deniedscript" {
		t.Fatalf("got %d %v", resp.StatusCode, b)
	}
}

func TestFlow_UnconfirmedEmailIsNotVerified(t *testing.T) {
	f := newFlow(t, nil)
	f.fake.confirmedAt = nil
	state, cookie := f.login(t)
	if resp := f.get(t, "/auth/gitlab/callback?code=good-code&state="+state, cookie); resp.StatusCode != 200 {
		t.Fatalf("callback %d", resp.StatusCode)
	}
	if f.signer.claims["email_verified"] != false {
		t.Fatalf("unconfirmed email reported as verified: %v", f.signer.claims)
	}
}

func TestFlow_OnLoginMapsOrRejects(t *testing.T) {
	var seen oauth.UserInfo
	f := newFlow(t, func(c *oauth.Config) {
		c.OnLogin = func(_ *httpx.Ctx, info oauth.UserInfo) (string, map[string]any, error) {
			seen = info
			if !info.EmailVerified {
				return "", nil, core.Forbidden("email not verified")
			}
			return "user-7", map[string]any{"role": "EDITOR"}, nil
		}
	})
	state, cookie := f.login(t)
	if resp := f.get(t, "/auth/gitlab/callback?code=good-code&state="+state, cookie); resp.StatusCode != 200 {
		t.Fatalf("callback %d", resp.StatusCode)
	}
	if f.signer.subject != "user-7" || f.signer.claims["role"] != "EDITOR" || seen.ID != "42" {
		t.Fatalf("OnLogin result not used: %s %v", f.signer.subject, f.signer.claims)
	}

	f.fake.confirmedAt = nil
	f.signer.subject = ""
	state, cookie = f.login(t)
	resp := f.get(t, "/auth/gitlab/callback?code=good-code&state="+state, cookie)
	if b := body(t, resp); resp.StatusCode != 403 || b["message"] != "email not verified" || f.signer.subject != "" {
		t.Fatalf("rejection: %d %v signed=%q", resp.StatusCode, b, f.signer.subject)
	}
}

func TestFlow_RedirectPutsTheTokenInTheFragment(t *testing.T) {
	for name, tc := range map[string]struct {
		inQuery bool
		want    string
	}{
		"fragment (default)": {false, "https://app.example.org/done#token=jwt-for-gitlab%3A42"},
		"query (opt-in)":     {true, "https://app.example.org/done?token=jwt-for-gitlab%3A42"},
	} {
		t.Run(name, func(t *testing.T) {
			f := newFlow(t, func(c *oauth.Config) {
				c.RedirectOnSuccess = "https://app.example.org/done"
				c.RedirectTokenInQuery = tc.inQuery
			})
			state, cookie := f.login(t)
			resp := f.get(t, "/auth/gitlab/callback?code=good-code&state="+state, cookie)
			if resp.StatusCode != http.StatusFound || resp.Header.Get("Location") != tc.want {
				t.Fatalf("got %d %q", resp.StatusCode, resp.Header.Get("Location"))
			}
			if resp.Header.Get("Referrer-Policy") != "no-referrer" {
				t.Fatal("missing Referrer-Policy")
			}
		})
	}
}

// One configuration, one subdomain per tenant: the callback URL follows the
// host the login was started on.
func TestFlow_RelativeRedirectURLFollowsTheRequestHost(t *testing.T) {
	f := newFlow(t, func(c *oauth.Config) { c.GitLab.RedirectURL = "/auth/gitlab/callback" })
	req := httptest.NewRequest("GET", "http://cabildo-a.example.org/auth/gitlab", nil)
	resp, err := f.app.Fiber().Test(req, -1)
	if err != nil {
		t.Fatal(err)
	}
	loc, _ := url.Parse(resp.Header.Get("Location"))
	if got := loc.Query().Get("redirect_uri"); got != "http://cabildo-a.example.org/auth/gitlab/callback" {
		t.Fatalf("redirect_uri = %q", got)
	}
	var cookie *http.Cookie
	for _, c := range resp.Cookies() {
		if c.Name == "keel_oauth_gitlab" {
			cookie = c
		}
	}
	if cookie == nil || cookie.Path != "/auth/gitlab/callback" || cookie.Secure {
		t.Fatalf("cookie = %+v (plain HTTP request: not Secure)", cookie)
	}
	f.fake.mu.Lock()
	f.fake.challenge = loc.Query().Get("code_challenge")
	f.fake.mu.Unlock()

	cb := httptest.NewRequest("GET", "http://cabildo-a.example.org/auth/gitlab/callback?code=good-code&state="+loc.Query().Get("state"), nil)
	cb.AddCookie(cookie)
	resp, err = f.app.Fiber().Test(cb, -1)
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != 200 {
		t.Fatalf("callback on the same host: %d", resp.StatusCode)
	}
}

func TestFlow_ProviderCallsAreTracedWithoutSecrets(t *testing.T) {
	spans := tracetest.NewInMemoryExporter()
	tp := sdktrace.NewTracerProvider(sdktrace.WithSyncer(spans))
	prev := otel.GetTracerProvider()
	otel.SetTracerProvider(tp)
	t.Cleanup(func() { otel.SetTracerProvider(prev); _ = tp.Shutdown(context.Background()) })

	// Stands in for ss-keel-otel's middleware: a request span in UserContext.
	requestSpan := func(c *fiber.Ctx) error {
		ctx, span := otel.Tracer("test").Start(c.UserContext(), "request")
		defer span.End()
		c.SetUserContext(ctx)
		return c.Next()
	}
	f := newFlowWith(t, nil, requestSpan)
	state, cookie := f.login(t)
	spans.Reset()
	if resp := f.get(t, "/auth/gitlab/callback?code=good-code&state="+state, cookie); resp.StatusCode != 200 {
		t.Fatalf("callback %d", resp.StatusCode)
	}
	var request tracetest.SpanStub
	for _, s := range spans.GetSpans() {
		if s.Name == "request" {
			request = s
		}
	}
	paths := map[string]bool{}
	for _, s := range spans.GetSpans() {
		for _, a := range s.Attributes {
			if a.Key == "url.path" {
				paths[s.Name+" "+a.Value.AsString()] = true
				if s.Parent.SpanID() != request.SpanContext.SpanID() {
					t.Errorf("%s %s is not a child of the request span", s.Name, a.Value.AsString())
				}
			}
			if v := a.Value.Emit(); strings.Contains(v, "good-code") || strings.Contains(v, state) || strings.Contains(v, "secret") {
				t.Fatalf("span %q leaks %s=%s", s.Name, a.Key, v)
			}
		}
	}
	if !paths["POST /oauth/token"] || !paths["GET /api/v4/user"] {
		t.Fatalf("provider spans = %v", paths)
	}
}

// HTTPTimeout covers the profile call too: a provider that hangs must not
// hold the callback.
func TestFlow_TimeoutAppliesToTheProfileCall(t *testing.T) {
	f := newFlow(t, func(c *oauth.Config) { c.HTTPTimeout = 300 * time.Millisecond })
	f.fake.userDelay = 5 * time.Second
	state, cookie := f.login(t)
	start := time.Now()
	resp := f.get(t, "/auth/gitlab/callback?code=good-code&state="+state, cookie)
	if elapsed := time.Since(start); elapsed > 2*time.Second || resp.StatusCode != http.StatusBadGateway {
		t.Fatalf("got %d after %s, want 502 within ~300ms", resp.StatusCode, elapsed)
	}
}
