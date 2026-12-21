package version

import (
	"os"
	"path/filepath"
	"regexp"
	"testing"
)

// The installer and the install docs name a release explicitly. They have
// drifted before (install.sh kept installing 0.4.1 until 0.5.1), so every
// version they mention must be the version being built.
func TestPinnedVersionsMatchRelease(t *testing.T) {
	pin := regexp.MustCompile(`(?:topolight[:_]|TOPOLIGHT_VERSION:-v|releases/download/v)([0-9]+\.[0-9]+\.[0-9]+)`)
	for _, name := range []string{
		"install.sh", "Dockerfile", "docker-compose.yml",
		"README.md", "docs/INSTALL.md", "docs/CONCEPTS.md",
	} {
		b, err := os.ReadFile(filepath.Join("..", "..", filepath.FromSlash(name)))
		if err != nil {
			t.Fatal(err)
		}
		found := pin.FindAllStringSubmatch(string(b), -1)
		if len(found) == 0 {
			t.Errorf("%s: no pinned version found; update this test if that is intended", name)
		}
		for _, m := range found {
			if m[1] != Version {
				t.Errorf("%s names %s, but this build is %s", name, m[1], Version)
			}
		}
	}
}
