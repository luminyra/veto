package veto

import (
	"strings"
	"testing"
)

func TestHTTPS(t *testing.T) {
	literal := func(host string) bool { return host == "127.0.0.1" }
	for name, tc := range map[string]struct {
		rule      Rule[string]
		good, bad []string
	}{
		"https only": {HTTPS(),
			[]string{"https://example.com", "HTTPS://example.com:8443/a?b#c", "https://127.0.0.1", "https://[::1]:8443"},
			[]string{"http://example.com", "http://localhost", "http://127.0.0.1"},
		},
		"loopback": {HTTPS(Loopback),
			[]string{"https://example.com", "http://localhost", "http://localhost:8080/keys", "http://127.0.0.1:1", "http://127.8.9.1", "http://[::1]:8080", "http://[::ffff:127.0.0.1]"},
			[]string{"http://example.com", "http://10.0.0.1", "http://0.0.0.0", "http://app.localhost", "http://localhost.example.com", "http://127.0.0.1.example.com", "http://localhost@example.com", "http://notlocalhost", "http://LOCALHOST", "http://localhost.", "http://[::1%25lo0]", "http://2130706433"},
		},
		"localhost names": {HTTPS(Loopback, Localhost),
			[]string{"http://localhost", "http://ward.localhost:8080", "http://a.b.localhost", "http://127.0.0.1", "http://[::1]", "http://[::1]:8080", "http://[::ffff:127.0.0.1]:8080"},
			[]string{"http://example.com", "http://evillocalhost", "http://ward.localhost.example.com",
				"http://[2001:db8::1%25x.localhost]", "http://[2001:db8::1%25x.localhost]:8080", "http://[::1%25x.localhost]", "http://a%25b.localhost"},
		},
		"custom": {HTTPS(literal),
			[]string{"https://example.com", "http://127.0.0.1"},
			[]string{"http://localhost", "http://[::1]"},
		},
	} {
		t.Run(name, func(t *testing.T) {
			for _, s := range tc.good {
				if err := tc.rule(s); err != nil {
					t.Errorf("%q: %v", s, err)
				}
			}
			for _, s := range append(tc.bad, "", "example.com", "//example.com", "https://", "https://:443", "https:example.com", "ftp://localhost",
				"https://user:password@example.com", "http://user@localhost", "https://example.com/%zz", "https://example.com/"+strings.Repeat("a", 2048)) {
				err := tc.rule(s)
				if err == nil {
					t.Errorf("%q was accepted", s)
				} else if e := err.(*Error); e.Violations[0].Reason != "HTTPS" || s != "" && strings.Contains(e.Error(), s) {
					t.Errorf("%q: %+v", s, e.Violations)
				}
			}
		})
	}
}

func TestHTTPSCopiesItsArguments(t *testing.T) {
	plain := []func(string) bool{Loopback}
	rule := HTTPS(plain...)
	plain[0] = func(string) bool { return true }
	if rule("http://example.com") == nil {
		t.Error("a later change of the arguments changed the rule")
	}
}
