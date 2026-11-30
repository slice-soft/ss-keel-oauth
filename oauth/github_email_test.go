package oauth

import "testing"

func TestPickGitHubEmail(t *testing.T) {
	emails := []githubEmailEntry{
		{Email: "old@example.org", Verified: false},
		{Email: "main@example.org", Primary: true, Verified: true},
		{Email: "work@example.org", Verified: true},
	}
	cases := []struct {
		public, want string
		verified     bool
	}{
		{"work@example.org", "work@example.org", true},  // public and verified
		{"old@example.org", "main@example.org", true},   // public but unverified: fall back to primary
		{"", "main@example.org", true},                  // private email: primary
		{"ghost@example.org", "main@example.org", true}, // public address GitHub does not list
	}
	for _, c := range cases {
		got, verified := pickGitHubEmail(c.public, emails)
		if got != c.want || verified != c.verified {
			t.Errorf("public %q: got %q/%v, want %q/%v", c.public, got, verified, c.want, c.verified)
		}
	}
	if got, verified := pickGitHubEmail("x@example.org", []githubEmailEntry{{Email: "x@example.org"}}); got != "x@example.org" || verified {
		t.Errorf("no verified address: got %q/%v", got, verified)
	}
}
