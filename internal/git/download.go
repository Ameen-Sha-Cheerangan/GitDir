// Package git downloads parts of remote repositories using the git binary.
package git

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"strings"
	"time"

	"github.com/Ameen-Sha-Cheerangan/GitDir/internal/repourl"
)

// Options controls how Download behaves.
type Options struct {
	// Output is the destination. For a single repo it is the exact path to
	// create; for several it is the directory that receives each of them.
	// Empty means the current directory, using each item's own name.
	Output string
	// Force writes into destinations that already exist, overwriting files
	// with the same name and leaving all others alone.
	Force bool
	// Progress shows git's progress output.
	Progress bool
	// Stderr receives git's messages.
	Stderr io.Writer
}

// item is one thing to download.
type item struct {
	path string // path in the repository; empty for all of it
	dest string
}

// source identifies a commit that one or more items come from.
type source struct {
	cloneURL string
	ref      string
}

// Download fetches every repo, directory or file described by repos. Nothing
// is downloaded unless all destinations are usable, and items from the same
// repository and ref share one fetch.
func Download(ctx context.Context, repos []*repourl.Repo, opts Options) error {
	if _, err := exec.LookPath("git"); err != nil {
		return errors.New("git was not found; please install it first: https://git-scm.com/downloads")
	}
	r := runner{stderr: opts.Stderr, progress: opts.Progress}

	var order []source
	groups := map[source][]item{}
	seen := map[string]bool{}
	for _, repo := range repos {
		ref, repoPath, err := r.resolve(ctx, repo.CloneURL, repo.RefPath)
		if err != nil {
			return err
		}

		dest := repo.Name
		if repoPath != "" {
			dest = path.Base(repoPath)
		}
		if opts.Output != "" {
			if len(repos) == 1 {
				dest = opts.Output
			} else {
				dest = filepath.Join(opts.Output, dest)
			}
		}
		if seen[dest] {
			return fmt.Errorf("more than one URL would be saved as '%s'; download them separately using the -o flag", dest)
		}
		seen[dest] = true
		if _, err := os.Lstat(dest); err == nil && !opts.Force {
			return fmt.Errorf("destination '%s' already exists.\n💡 Tip: Provide a different name using the -o flag (e.g., gitdir <url> -o new_folder)\n   or use --force to overwrite files in it", dest)
		} else if err != nil && !errors.Is(err, os.ErrNotExist) {
			return err
		}

		src := source{repo.CloneURL, ref}
		if _, ok := groups[src]; !ok {
			order = append(order, src)
		}
		groups[src] = append(groups[src], item{repoPath, dest})
	}

	for _, src := range order {
		if err := r.download(ctx, src, groups[src]); err != nil {
			return err
		}
	}
	return nil
}

// download fetches one commit and copies items out of it.
func (r runner) download(ctx context.Context, src source, items []item) error {
	tmpDir, err := os.MkdirTemp("", "gitdir-*")
	if err != nil {
		return fmt.Errorf("failed to create temp directory: %w", err)
	}
	defer os.RemoveAll(tmpDir)
	r.dir = tmpDir

	// Step 1: Fetch the commit and its trees, but no file contents.
	// init + fetch is used rather than clone because it also accepts SHAs.
	for _, args := range [][]string{
		{"init", "--quiet"},
		{"remote", "add", "origin", src.cloneURL},
		{"config", "core.sparseCheckout", "true"},
		{"config", "core.sparseCheckoutCone", "false"},
		{"fetch", r.progressFlag(), "--depth=1", "--no-tags", "--filter=blob:none", "origin", src.ref},
	} {
		if err := r.run(ctx, args...); err != nil {
			return explainAccess(src.cloneURL, fmt.Errorf("git %s failed: %w", args[0], err))
		}
	}

	// Step 2: Limit the checkout to the requested paths.
	var patterns strings.Builder
	for _, it := range items {
		if it.path == "" {
			patterns.WriteString("/*\n")
			continue
		}
		entry, err := r.output(ctx, "ls-tree", "FETCH_HEAD", "--", it.path)
		if err != nil {
			return fmt.Errorf("git ls-tree failed: %w", err)
		}
		if entry == "" {
			return fmt.Errorf("path '%s' does not exist in the repository", it.path)
		}
		if strings.HasPrefix(entry, "160000 ") {
			return fmt.Errorf("'%s' is a submodule; download it from its own repository", it.path)
		}
		patterns.WriteString(sparsePattern(it.path) + "\n")
	}
	infoDir := filepath.Join(tmpDir, ".git", "info")
	if err := os.MkdirAll(infoDir, 0o755); err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(infoDir, "sparse-checkout"), []byte(patterns.String()), 0o644); err != nil {
		return err
	}

	// Step 3: Check out, which downloads the contents of just those files.
	if err := r.run(ctx, "-c", "advice.detachedHead=false", "checkout", r.progressFlag(), "--detach", "FETCH_HEAD"); err != nil {
		return fmt.Errorf("git checkout failed: %w", err)
	}

	// Step 4: Copy the results to their destinations.
	for _, it := range items {
		if err := place(ctx, filepath.Join(tmpDir, filepath.FromSlash(it.path)), it.dest); err != nil {
			return fmt.Errorf("failed to write '%s': %w", it.dest, err)
		}
	}
	return nil
}

// sparsePattern returns a gitignore-style pattern matching exactly path.
func sparsePattern(path string) string {
	escaped := strings.NewReplacer(`\`, `\\`, `*`, `\*`, `?`, `\?`, `[`, `\[`).Replace(path)
	if strings.HasSuffix(escaped, " ") {
		escaped = strings.TrimSuffix(escaped, " ") + `\ `
	}
	return "/" + escaped
}

// runner runs git commands.
type runner struct {
	dir      string
	stderr   io.Writer
	progress bool
}

func (r runner) progressFlag() string {
	if r.progress {
		return "--progress"
	}
	return "--quiet"
}

func (r runner) run(ctx context.Context, args ...string) error {
	_, err := r.output(ctx, args...)
	return err
}

// output runs a git command and returns its stdout. Failures are reported as
// a *commandError.
func (r runner) output(ctx context.Context, args ...string) (string, error) {
	var stdout, stderr bytes.Buffer
	cmd := exec.CommandContext(ctx, "git", args...)
	cmd.Dir = r.dir
	cmd.Env = append(os.Environ(), "LC_ALL=C") // explainAccess matches English messages
	cmd.Stdin = os.Stdin                       // for credential prompts
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	if r.stderr != nil {
		cmd.Stderr = io.MultiWriter(r.stderr, &stderr)
	}
	// A credential helper may leave a daemon behind that holds stderr open.
	// Do not wait for it once git itself has exited.
	cmd.WaitDelay = 2 * time.Second

	if err := cmd.Run(); err != nil && !errors.Is(err, exec.ErrWaitDelay) {
		return "", &commandError{err, stderr.String()}
	}
	return stdout.String(), nil
}
