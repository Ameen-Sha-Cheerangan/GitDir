package git

import (
	"errors"
	"fmt"
	"net/url"
	"strings"
)

// commandError is a failed git command along with what it printed.
type commandError struct {
	err    error
	stderr string
}

func (e *commandError) Error() string { return e.err.Error() }
func (e *commandError) Unwrap() error { return e.err }

// accessMessages are what git prints when it is not allowed to read a
// repository. Hosts answer "not found" for private repositories, so that they
// do not reveal which ones exist.
var accessMessages = []string{
	"could not read Username",
	"could not read Password",
	"Authentication failed",
	"Repository not found",
	"The requested URL returned error: 401",
	"The requested URL returned error: 403",
}

// explainAccess replaces err with advice on logging in if it was caused by a
// repository that is private or missing. Other errors are returned unchanged.
func explainAccess(cloneURL string, err error) error {
	var cmdErr *commandError
	if !errors.As(err, &cmdErr) {
		return err
	}
	denied := strings.Contains(cmdErr.stderr, "fatal: repository '") && strings.Contains(cmdErr.stderr, "' not found")
	for _, msg := range accessMessages {
		denied = denied || strings.Contains(cmdErr.stderr, msg)
	}
	if !denied {
		return err
	}

	tip := "make sure 'git clone' works for it on this computer"
	if u, parseErr := url.Parse(cloneURL); parseErr == nil && u.Host == "github.com" {
		tip = "log in with the GitHub CLI (https://cli.github.com), then try again:\n     gh auth login\n     gh auth setup-git"
	}
	return fmt.Errorf("cannot access %s\n   It is either private or does not exist. Check the URL for typos.\n💡 Tip: If it is private, %s",
		strings.TrimSuffix(cloneURL, ".git"), tip)
}
