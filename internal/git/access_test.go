package git

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// TestAccessErrors runs the real git against a server that refuses access.
func TestAccessErrors(t *testing.T) {
	setup(t)
	t.Setenv("GIT_TERMINAL_PROMPT", "0")
	t.Setenv("GIT_ASKPASS", "")
	t.Setenv("SSH_ASKPASS", "")

	for status, wantAdvice := range map[int]bool{
		http.StatusUnauthorized:        true,
		http.StatusForbidden:           true,
		http.StatusNotFound:            true,
		http.StatusInternalServerError: false,
	} {
		t.Run(http.StatusText(status), func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.Header().Set("WWW-Authenticate", `Basic realm="test"`)
				w.WriteHeader(status)
			}))
			defer srv.Close()

			// With a ref the first contact is ls-remote; without, it is fetch.
			for _, refPath := range []string{"main/docs", ""} {
				err := download(srv.URL+"/o/r.git", Options{}, refPath)
				if err == nil {
					t.Fatal("want an error")
				}
				if got := strings.Contains(err.Error(), "private or does not exist"); got != wantAdvice {
					t.Errorf("refPath %q: advice shown = %v, want %v: %v", refPath, got, wantAdvice, err)
				}
			}
		})
	}
	wantTree(t)
}

func TestExplainAccessTip(t *testing.T) {
	denied := &commandError{errors.New("exit status 128"), "remote: Repository not found."}
	for url, wantGH := range map[string]bool{
		"https://github.com/o/r.git": true,
		"https://gitlab.com/o/r.git": false,
	} {
		if got := strings.Contains(explainAccess(url, denied).Error(), "gh auth login"); got != wantGH {
			t.Errorf("%s: mentions gh = %v, want %v", url, got, wantGH)
		}
	}
}
