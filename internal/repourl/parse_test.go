package repourl

import (
	"strings"
	"testing"
)

func TestParse(t *testing.T) {
	tests := []struct {
		url, clone, name, refPath string
	}{
		{"https://github.com/o/r", "https://github.com/o/r.git", "r", ""},
		{"https://github.com/o/r/", "https://github.com/o/r.git", "r", ""},
		{"https://github.com/o/r.git", "https://github.com/o/r.git", "r", ""},
		{"github.com/o/r", "https://github.com/o/r.git", "r", ""},
		{"http://www.GitHub.com/o/r", "https://github.com/o/r.git", "r", ""},
		{"https://github.com/o/r/tree/main", "https://github.com/o/r.git", "r", "main"},
		{"https://github.com/o/r/tree/main/a/b/", "https://github.com/o/r.git", "r", "main/a/b"},
		{"https://github.com/o/r/blob/main/a.txt?plain=1#L3", "https://github.com/o/r.git", "r", "main/a.txt"},
		{"https://github.com/o/r/tree/main/my%20dir/%5Bid%5D", "https://github.com/o/r.git", "r", "main/my dir/[id]"},
		{"https://git.corp.example/o/r/tree/main/a", "https://git.corp.example/o/r.git", "r", "main/a"},
		{"http://git.corp.example:8080/o/r", "http://git.corp.example:8080/o/r.git", "r", ""},
		{"https://gitlab.com/g/sub/r", "https://gitlab.com/g/sub/r.git", "r", ""},
		{"https://gitlab.com/g/sub/r/-/tree/main/a?ref_type=heads", "https://gitlab.com/g/sub/r.git", "r", "main/a"},
		{"https://code.example.org/g/s/r/-/blob/main/a.txt", "https://code.example.org/g/s/r.git", "r", "main/a.txt"},
		{"https://bitbucket.org/o/r/src/master/a/", "https://bitbucket.org/o/r.git", "r", "master/a"},
		// "-" is an ordinary directory name on GitHub.
		{"https://github.com/o/r/tree/main/x", "https://github.com/o/r.git", "r", "main/x"},
		{"https://github.com/o/r/tree/main/-/x", "https://github.com/o/r.git", "r", "main/-/x"},
	}
	for _, tt := range tests {
		t.Run(tt.url, func(t *testing.T) {
			got, err := Parse(tt.url)
			if err != nil {
				t.Fatal(err)
			}
			if got.CloneURL != tt.clone || got.Name != tt.name || strings.Join(got.RefPath, "/") != tt.refPath {
				t.Errorf("got %+v, want clone=%s name=%s refPath=%s", got, tt.clone, tt.name, tt.refPath)
			}
		})
	}
}

func TestParseErrors(t *testing.T) {
	for _, u := range []string{
		"",
		"owner/repo",
		"https://github.com",
		"https://github.com/owner",
		"https://github.com/o/.git",
		"https://github.com/o/r/issues/1",
		"https://github.com/o/r/tree",
		"https://github.com/o/r/tree/main/../../x",
		"https://github.com/o/r/tree/main/a%0Ab",
		"https://gitlab.com/g/-/tree/main",
		"https://bitbucket.org/o/r/tree/main/a",
		"ssh://git@github.com/o/r",
		"git@github.com:o/r.git",
	} {
		if got, err := Parse(u); err == nil {
			t.Errorf("Parse(%q) = %+v, want error", u, got)
		}
	}
}
