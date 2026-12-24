package git

import (
	"context"
	"fmt"
	"regexp"
	"strings"
)

var (
	fullSHA  = regexp.MustCompile(`^([0-9a-f]{40}|[0-9a-f]{64})$`)
	shortSHA = regexp.MustCompile(`^[0-9a-f]{7,63}$`)
)

// resolve splits the "<ref>/<path>" part of a URL. Branch and tag names may
// contain slashes, so it asks the remote which prefixes are real refs. The
// returned ref is suitable for git fetch.
func (r runner) resolve(ctx context.Context, cloneURL string, refPath []string) (ref, path string, err error) {
	if len(refPath) == 0 {
		return "HEAD", "", nil
	}
	if first := refPath[0]; first == "HEAD" || fullSHA.MatchString(first) {
		return first, strings.Join(refPath[1:], "/"), nil
	}

	args := []string{"ls-remote", cloneURL}
	for i := range refPath {
		name := strings.Join(refPath[:i+1], "/")
		args = append(args, "refs/heads/"+name, "refs/tags/"+name)
	}
	out, err := r.output(ctx, args...)
	if err != nil {
		return "", "", explainAccess(cloneURL, fmt.Errorf("could not read %s: %w", cloneURL, err))
	}
	refs := map[string]bool{}
	for line := range strings.Lines(out) {
		if _, name, ok := strings.Cut(strings.TrimSpace(line), "\t"); ok {
			refs[name] = true
		}
	}

	// Longest match wins; a branch beats a tag of the same name.
	for i := len(refPath); i > 0; i-- {
		name := strings.Join(refPath[:i], "/")
		for _, ref := range []string{"refs/heads/" + name, "refs/tags/" + name} {
			if refs[ref] {
				return ref, strings.Join(refPath[i:], "/"), nil
			}
		}
	}
	if shortSHA.MatchString(refPath[0]) {
		return "", "", fmt.Errorf("no branch or tag named '%s'; to download a commit, use its full SHA", refPath[0])
	}
	return "", "", fmt.Errorf("no branch or tag in %s matches '%s'", cloneURL, strings.Join(refPath, "/"))
}
