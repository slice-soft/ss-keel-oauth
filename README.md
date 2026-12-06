<img src="https://cdn.slicesoft.dev/boat.svg" width="400" />

# ss-keel-oauth
OAuth2 authentication addon for Keel — Google, GitHub, and GitLab providers with JWT issuance on callback.

[![CI](https://github.com/slice-soft/ss-keel-oauth/actions/workflows/ci.yml/badge.svg)](https://github.com/slice-soft/ss-keel-oauth/actions)
[![Release](https://img.shields.io/github/v/release/slice-soft/ss-keel-oauth)](https://github.com/slice-soft/ss-keel-oauth/releases)
![Go](https://img.shields.io/badge/Go-1.26+-00ADD8?logo=go&logoColor=white)
[![Go Report Card](https://goreportcard.com/badge/github.com/slice-soft/ss-keel-oauth)](https://goreportcard.com/report/github.com/slice-soft/ss-keel-oauth)
[![Go Reference](https://pkg.go.dev/badge/github.com/slice-soft/ss-keel-oauth.svg)](https://pkg.go.dev/github.com/slice-soft/ss-keel-oauth)
![License](https://img.shields.io/badge/License-MIT-green)
![Made in Colombia](https://img.shields.io/badge/Made%20in-Colombia-FCD116?labelColor=003893)


## OAuth2 authentication addon for Keel

`ss-keel-oauth` adds OAuth2 authentication to any Keel application.
After a successful provider flow the addon signs a JWT and returns it to the client — either as JSON or as a redirect with the token in the query string.

**Supported providers:** Google · GitHub · GitLab

Current stable release: `v1.10.0` (2026-04-22)  
Full documentation: [docs.keel-go.dev/en/addons/ss-keel-oauth](https://docs.keel-go.dev/en/addons/ss-keel-oauth/)

---

## 🚀 Installation

```bash
keel add oauth
```

The Keel CLI will:
1. Add `github.com/slice-soft/ss-keel-oauth` as a dependency.
2. Create `cmd/setup_oauth.go` and inject initialization code into `cmd/main.go`.
3. Add OAuth provider environment variable examples to both `.env` and `.env.example`.

Manual install:

```bash
go get github.com/slice-soft/ss-keel-oauth
```

---

## ⚙️ Environment variables

`keel add oauth` generates these settings in `.env` and `application.properties`:

| Variable | Description |
|---|---|
| `OAUTH_GITHUB_CLIENT_ID` | GitHub OAuth2 client ID ([github.com/settings/developers](https://github.com/settings/developers)) |
| `OAUTH_GITHUB_CLIENT_SECRET` | GitHub OAuth2 client secret |
| `OAUTH_GOOGLE_CLIENT_ID` / `OAUTH_GOOGLE_CLIENT_SECRET` | Google credentials; empty disables Google |
| `OAUTH_GITLAB_CLIENT_ID` / `OAUTH_GITLAB_CLIENT_SECRET` | GitLab credentials; empty disables GitLab |
| `OAUTH_GITLAB_BASE_URL` | GitLab instance (default `https://gitlab.com`; set it for self-managed GitLab) |
| `OAUTH_REDIRECT_BASE_URL` | Scheme and host of the callback URLs (e.g. `http://127.0.0.1:7331` in dev, `https://api.myapp.com` in prod). Empty: the host of each request, for one subdomain per tenant |
| `OAUTH_ROUTE_PREFIX` | Route prefix used to expose OAuth login and callback routes (default: `/auth`) |
| `OAUTH_REDIRECT_ON_SUCCESS` | Optional frontend URL used for browser redirect mode after the JWT is signed |
| `OAUTH_REDIRECT_TOKEN_PARAM` | Token parameter name in redirect mode (default: `token`) |

## ⚡️ Quick start

```bash
keel add oauth --yes
```

Create a GitHub OAuth app with the callback URL `http://127.0.0.1:7331/auth/github/callback`.
Set `OAUTH_GITHUB_CLIENT_ID` and `OAUTH_GITHUB_CLIENT_SECRET` in `.env`, start the
app, and open `http://127.0.0.1:7331/auth/github`.

The generated `cmd/setup_oauth.go` registers GitHub routes when both credentials
are present. The CLI installs JWT if needed and wires the signer in `cmd/main.go`.
To add Google or GitLab, supply their credentials and configure the corresponding
fields in `oauth.Config` in your setup code.

---

## 🔌 TokenSigner interface

`ss-keel-oauth` depends on `contracts.TokenSigner` from `ss-keel-core` — not on `ss-keel-jwt` directly.
`ss-keel-jwt` satisfies this interface, but any custom implementation works:

```go
type TokenSigner interface {
    Sign(subject string, data map[string]any) (string, error)
}
```

The signed token's `subject` is `"<provider>:<user-id>"` (e.g. `"google:1234567890"`).
The `data` map includes: `email`, `name`, `avatar_url`, `provider`.

---

## 🔗 Routes

`NewController` registers the following routes for every enabled provider:

| Route | Description |
|---|---|
| `GET /auth/google` | Redirects to Google's authorization page |
| `GET /auth/google/callback` | Exchanges code, signs JWT, returns token |
| `GET /auth/github` | Redirects to GitHub's authorization page |
| `GET /auth/github/callback` | Exchanges code, signs JWT, returns token |
| `GET /auth/gitlab` | Redirects to GitLab's authorization page |
| `GET /auth/gitlab/callback` | Exchanges code, signs JWT, returns token |

---

## ❤️ Callback response modes

**Mode 1 — JSON** (default, recommended for APIs and mobile): the callback returns `{ "token": "<jwt>" }`.

**Mode 2 — Redirect**: set `RedirectOnSuccess` to redirect the browser to your frontend with the token in the URL **fragment**: `https://myapp.com/auth/done#token=<jwt>`. A fragment is never sent to a server, so the token stays out of access logs and `Referer` headers. Read it with `new URLSearchParams(location.hash.slice(1)).get("token")`, then clear it with `history.replaceState`.

When using `keel add oauth`, enable this mode by setting `OAUTH_REDIRECT_ON_SUCCESS` and optionally overriding `OAUTH_REDIRECT_TOKEN_PARAM`. `RedirectTokenInQuery: true` restores `?token=<jwt>` for clients that cannot read the fragment.

```go
oauth.New(oauth.Config{
    Google:            &oauth.ProviderConfig{...},
    Signer:            jwtProvider,
    RedirectOnSuccess: "https://myapp.com/auth/done",
})
```

---

## 👤 Map the login to your own user

By default the JWT has subject `<provider>:<id>` and the profile as claims. To sign in your own users, set `OnLogin`: it receives the provider profile and returns the subject and claims to sign, or an error to refuse the login (a `*core.KError` keeps its status).

```go
OnLogin: func(c *httpx.Ctx, info oauth.UserInfo) (string, map[string]any, error) {
    if !info.EmailVerified {
        return "", nil, core.Forbidden("verify your email with the provider first")
    }
    user, err := users.FindByEmail(c.UserContext(), info.Email)
    if err != nil {
        return "", nil, core.Forbidden("no account for this email")
    }
    return user.ID, map[string]any{"role": user.Role}, nil
},
```

Link accounts only by a **verified** email: `UserInfo.EmailVerified` is false when Google reports `email_verified=false`, GitLab has no `confirmed_at`, or GitHub has not verified the address.

---

## 🛡️ Flow security

- **CSRF (state)**: the login sets a 10-minute `HttpOnly`, `SameSite=Lax` cookie (`Secure` when the callback URL is HTTPS) scoped to the callback path. The callback accepts only the state it holds, then clears it, so a state works once and only in the browser that started the login.
- **PKCE (S256)**: the authorization code is bound to a verifier stored in that cookie; a stolen code cannot be exchanged elsewhere.
- Calls to the provider use the request context with a 10s timeout (`HTTPTimeout`) and appear as client spans (`POST /oauth/token`, `GET …/user`) under the callback when ss-keel-otel is installed — method, host and path only, never codes or tokens.
- Token responses carry `Cache-Control: no-store`; redirects carry `Referrer-Policy: no-referrer`.

---

## 🤚 CI/CD and releases

- **CI** runs on every pull request targeting `main` via `.github/workflows/ci.yml`.
- **Releases** are created automatically on merge to `main` via `.github/workflows/release.yml` using Release Please.

---

## Contributing

See [CONTRIBUTING.md](./CONTRIBUTING.md) for setup and repository-specific rules.
The base workflow, commit conventions, and community standards live in [ss-community](https://github.com/slice-soft/ss-community/blob/main/CONTRIBUTING.md).

## Community

- 💬 **Questions and chat:** [SliceSoft Discord](https://discord.gg/JTTXyX5cEQ), channel `#help`
- 🐛 **Bugs, ideas and proposals:** [open an issue](https://github.com/slice-soft/ss-keel-oauth/issues/new/choose)
- 📜 **Governance:** the rules for every SliceSoft project live in [ss-community](https://github.com/slice-soft/ss-community). Key documents:

| Document | |
|---|---|
| [CONTRIBUTING.md](https://github.com/slice-soft/ss-community/blob/main/CONTRIBUTING.md) | Workflow, commit conventions, and PR guidelines |
| [GOVERNANCE.md](https://github.com/slice-soft/ss-community/blob/main/GOVERNANCE.md) | Decision-making, roles, and release process |
| [CODE_OF_CONDUCT.md](https://github.com/slice-soft/ss-community/blob/main/CODE_OF_CONDUCT.md) | Community standards |
| [VERSIONING.md](https://github.com/slice-soft/ss-community/blob/main/VERSIONING.md) | SemVer policy and breaking changes |
| [SECURITY.md](https://github.com/slice-soft/ss-community/blob/main/SECURITY.md) | How to report vulnerabilities |
| [MAINTAINERS.md](https://github.com/slice-soft/ss-community/blob/main/MAINTAINERS.md) | Active maintainers |

## License

MIT License - see [LICENSE](LICENSE) for details.

## Links

- Website: [keel-go.dev](https://keel-go.dev)
- GitHub: [github.com/slice-soft/ss-keel-oauth](https://github.com/slice-soft/ss-keel-oauth)
- Documentation: [docs.keel-go.dev/en/addons/ss-keel-oauth](https://docs.keel-go.dev/en/addons/ss-keel-oauth/)

---

Made by [SliceSoft](https://slicesoft.dev) — Colombia 💙
