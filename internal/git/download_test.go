package git

import (
	"context"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"

	"github.com/Ameen-Sha-Cheerangan/GitDir/internal/repourl"
)

func gitCmd(t *testing.T, dir string, args ...string) string {
	t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
	return strings.TrimSpace(string(out))
}

func write(t *testing.T, root string, files map[string]string) {
	t.Helper()
	for name, content := range files {
		p := filepath.Join(root, name)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

// setup creates a remote repository, moves to an empty working directory, and
// returns the clone URL and the SHA of the first commit.
func setup(t *testing.T) (cloneURL, firstSHA string) {
	t.Helper()
	t.Setenv("GIT_CONFIG_GLOBAL", os.DevNull)
	t.Setenv("GIT_CONFIG_NOSYSTEM", "1")
	for _, who := range []string{"AUTHOR", "COMMITTER"} {
		t.Setenv("GIT_"+who+"_NAME", "test")
		t.Setenv("GIT_"+who+"_EMAIL", "test@example.com")
	}

	remote := t.TempDir()
	gitCmd(t, remote, "init", "-q")
	gitCmd(t, remote, "symbolic-ref", "HEAD", "refs/heads/main")
	gitCmd(t, remote, "config", "uploadpack.allowFilter", "true")
	write(t, remote, map[string]string{
		"root.txt":            "root",
		"docs/a.txt":          "a1",
		"docs/deep/b.txt":     "b",
		"other/c.txt":         "c",
		"app/[id]/page.txt":   "literal",
		"app/i/page.txt":      "not requested",
		"with space/file.txt": "space",
	})
	gitCmd(t, remote, "add", ".")
	gitCmd(t, remote, "commit", "-qm", "one")
	firstSHA = gitCmd(t, remote, "rev-parse", "HEAD")

	write(t, remote, map[string]string{"docs/a.txt": "a2"})
	gitCmd(t, remote, "commit", "-qam", "two")
	gitCmd(t, remote, "tag", "v1")

	gitCmd(t, remote, "checkout", "-qb", "feature/x")
	write(t, remote, map[string]string{"docs/a.txt": "feature"})
	gitCmd(t, remote, "commit", "-qam", "three")
	gitCmd(t, remote, "checkout", "-q", "main")

	t.Chdir(t.TempDir())
	return "file:///" + strings.TrimPrefix(filepath.ToSlash(remote), "/"), firstSHA
}

func download(cloneURL string, opts Options, refPaths ...string) error {
	var repos []*repourl.Repo
	for _, rp := range refPaths {
		repo := &repourl.Repo{CloneURL: cloneURL, FullName: "o/repo", Name: "repo"}
		if rp != "" {
			repo.RefPath = strings.Split(rp, "/")
		}
		repos = append(repos, repo)
	}
	return Download(context.Background(), repos, opts)
}

// tree lists every file below the working directory as "path=content".
func tree(t *testing.T) []string {
	t.Helper()
	var got []string
	err := filepath.WalkDir(".", func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		b, err := os.ReadFile(p)
		got = append(got, filepath.ToSlash(p)+"="+string(b))
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	slices.Sort(got)
	return got
}

func wantTree(t *testing.T, want ...string) {
	t.Helper()
	slices.Sort(want)
	if got := tree(t); !slices.Equal(got, want) {
		t.Errorf("files:\n got %q\nwant %q", got, want)
	}
}

func TestDownload(t *testing.T) {
	tests := []struct {
		name     string
		refPaths []string
		opts     Options
		want     []string
	}{
		{"directory", []string{"main/docs"}, Options{}, []string{"docs/a.txt=a2", "docs/deep/b.txt=b"}},
		{"nested directory", []string{"main/docs/deep"}, Options{}, []string{"deep/b.txt=b"}},
		{"file", []string{"main/docs/a.txt"}, Options{}, []string{"a.txt=a2"}},
		{"file with output", []string{"main/docs/a.txt"}, Options{Output: "x/y.txt"}, []string{"x/y.txt=a2"}},
		{"nested output", []string{"main/other"}, Options{Output: "x/y/z"}, []string{"x/y/z/c.txt=c"}},
		{"glob characters", []string{"main/app/[id]"}, Options{}, []string{"[id]/page.txt=literal"}},
		{"space", []string{"main/with space"}, Options{}, []string{"with space/file.txt=space"}},
		{"branch with slash", []string{"feature/x/docs/a.txt"}, Options{}, []string{"a.txt=feature"}},
		{"tag", []string{"v1/docs/a.txt"}, Options{}, []string{"a.txt=a2"}},
		{"HEAD", []string{"HEAD/docs/a.txt"}, Options{}, []string{"a.txt=a2"}},
		{"several", []string{"main/docs", "main/docs/deep", "feature/x/docs/a.txt"}, Options{Output: "out"},
			[]string{"out/docs/a.txt=a2", "out/docs/deep/b.txt=b", "out/deep/b.txt=b", "out/a.txt=feature"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			url, _ := setup(t)
			if err := download(url, tt.opts, tt.refPaths...); err != nil {
				t.Fatal(err)
			}
			wantTree(t, tt.want...)
		})
	}
}

func TestDownloadWholeRepo(t *testing.T) {
	for _, refPath := range []string{"", "main"} {
		url, _ := setup(t)
		if err := download(url, Options{}, refPath); err != nil {
			t.Fatal(err)
		}
		// Also checks that .git is left out.
		wantTree(t, "repo/root.txt=root", "repo/docs/a.txt=a2", "repo/docs/deep/b.txt=b", "repo/other/c.txt=c",
			"repo/app/[id]/page.txt=literal", "repo/app/i/page.txt=not requested", "repo/with space/file.txt=space")
	}
}

func TestDownloadCommit(t *testing.T) {
	url, sha := setup(t)
	if err := download(url, Options{}, sha+"/docs/a.txt"); err != nil {
		t.Fatal(err)
	}
	wantTree(t, "a.txt=a1")
}

func TestDownloadErrors(t *testing.T) {
	url, sha := setup(t)
	for refPath, want := range map[string]string{
		"main/nope":        "does not exist",
		"nope/docs":        "no branch or tag",
		sha[:10] + "/docs": "full SHA",
	} {
		if err := download(url, Options{}, refPath); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%s: got error %v, want one containing %q", refPath, err, want)
		}
	}
	if err := download(url, Options{}, "main/docs", "feature/x/docs"); err == nil || !strings.Contains(err.Error(), "more than one") {
		t.Errorf("clashing names: got %v", err)
	}
	wantTree(t)
}

func TestExistingDestination(t *testing.T) {
	url, _ := setup(t)
	mine := map[string]string{"docs/a.txt": "old", "docs/mine.txt": "keep"}
	write(t, ".", mine)

	if err := download(url, Options{}, "main/docs"); err == nil {
		t.Error("want an error without Force")
	}
	wantTree(t, "docs/a.txt=old", "docs/mine.txt=keep")

	if err := download(url, Options{Force: true}, "main/docs"); err != nil {
		t.Fatal(err)
	}
	wantTree(t, "docs/a.txt=a2", "docs/deep/b.txt=b", "docs/mine.txt=keep")
}

func TestForceDoesNotFollowSymlinks(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("creating symlinks needs extra privileges on Windows")
	}
	url, _ := setup(t)
	outside := t.TempDir()
	write(t, outside, map[string]string{"target.txt": "safe"})
	write(t, ".", map[string]string{"docs/mine.txt": "keep"})

	// A symlinked file is replaced, not written through.
	if err := os.Symlink(filepath.Join(outside, "target.txt"), "docs/a.txt"); err != nil {
		t.Fatal(err)
	}
	if err := download(url, Options{Force: true}, "main/docs"); err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(filepath.Join(outside, "target.txt")); string(b) != "safe" {
		t.Errorf("file outside the destination was changed to %q", b)
	}

	// A symlinked directory is refused.
	if err := os.RemoveAll("docs/deep"); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, "docs/deep"); err != nil {
		t.Fatal(err)
	}
	if err := download(url, Options{Force: true}, "main/docs"); err == nil {
		t.Error("want an error for a symlinked directory")
	}
	if _, err := os.Stat(filepath.Join(outside, "b.txt")); err == nil {
		t.Error("wrote through a symlinked directory")
	}
}
