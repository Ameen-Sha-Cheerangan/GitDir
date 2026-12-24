// Package repourl parses the web URLs that Git hosts use for repositories,
// directories and files.
package repourl

import (
	"errors"
	"fmt"
	"net/url"
	"slices"
	"strings"
)

// Repo holds the parsed components of a repository URL.
type Repo struct {
	CloneURL string // URL passed to git
	FullName string // owner/repo, or group/subgroup/repo on GitLab
	Name     string // repository name, without a .git suffix

	// RefPath is everything after the /tree/ or /blob/ marker: the ref
	// followed by the path. Refs may contain slashes, so the boundary between
	// the two can only be found by asking the remote. Empty for a plain
	// repository URL.
	RefPath []string
}

// Parse extracts repository information from a GitHub, GitLab or Bitbucket
// URL. Unknown hosts are treated as GitHub Enterprise, unless the URL looks
// like a self-hosted GitLab.
func Parse(rawURL string) (*Repo, error) {
	if !strings.Contains(rawURL, "://") {
		rawURL = "https://" + rawURL
	}
	u, err := url.Parse(rawURL)
	if err != nil {
		return nil, err
	}
	if u.Scheme != "https" && u.Scheme != "http" {
		return nil, fmt.Errorf("unsupported scheme %q (expected https)", u.Scheme)
	}

	scheme, host := u.Scheme, strings.ToLower(u.Host)
	switch h := strings.TrimPrefix(host, "www."); h {
	case "github.com", "gitlab.com", "bitbucket.org":
		scheme, host = "https", h
	}
	if !strings.Contains(host, ".") && u.Port() == "" {
		return nil, errors.New("missing host (expected something like https://github.com/owner/repo)")
	}

	var parts []string
	for _, p := range strings.Split(u.Path, "/") {
		switch {
		case p == "":
			continue
		case p == "." || p == ".." || strings.ContainsAny(p, "\n\r\x00"):
			return nil, fmt.Errorf("invalid path segment %q", p)
		}
		parts = append(parts, p)
	}

	project, refPath, err := split(host, parts)
	if err != nil {
		return nil, err
	}

	last := len(project) - 1
	project[last] = strings.TrimSuffix(project[last], ".git")
	if project[last] == "" {
		return nil, errors.New("invalid repository URL")
	}
	fullName := strings.Join(project, "/")
	clone := url.URL{Scheme: scheme, Host: host, Path: "/" + fullName + ".git"}

	return &Repo{
		CloneURL: clone.String(),
		FullName: fullName,
		Name:     project[last],
		RefPath:  refPath,
	}, nil
}

// split separates the project path from the ref and path that follow it.
func split(host string, parts []string) (project, refPath []string, err error) {
	markers := []string{"tree", "blob"}
	projectLen := 2
	rest := []string(nil)

	dash := slices.Index(parts, "-")
	switch {
	case strings.Contains(host, "gitlab") || isSelfHostedGitLab(host, parts, dash):
		// GitLab: /group[/subgroup...]/repo/-/tree/<ref>/<path>
		projectLen = len(parts)
		if dash >= 0 {
			projectLen = dash
			rest = parts[dash+1:]
		}
	case len(parts) > 2:
		rest = parts[2:]
		if host == "bitbucket.org" {
			markers = []string{"src"}
		}
	}

	if projectLen < 2 || len(parts) < 2 {
		return nil, nil, errors.New("invalid repository URL (expected <host>/<owner>/<repo>)")
	}
	project = slices.Clone(parts[:projectLen])
	if len(rest) == 0 {
		return project, nil, nil
	}
	if len(rest) < 2 || !slices.Contains(markers, rest[0]) {
		return nil, nil, fmt.Errorf("URL does not point to a directory or file (expected /%s/<branch>/<path>)",
			strings.Join(markers, "/ or /"))
	}
	return project, rest[1:], nil
}

// isSelfHostedGitLab reports whether a URL on an unrecognised host has
// GitLab's "/-/tree/" form. "-" is also a valid directory name, so a "-" that
// follows a GitHub-style /owner/repo/tree/ does not count.
func isSelfHostedGitLab(host string, parts []string, dash int) bool {
	if host == "github.com" || host == "bitbucket.org" || dash < 2 {
		return false
	}
	return dash == 2 || (parts[2] != "tree" && parts[2] != "blob")
}
