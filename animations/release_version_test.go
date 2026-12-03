package animations

import (
	"os"
	"testing"
)

// TestLibraryVersionMatchesReleaseTag is the release gate for issue #180:
// release.yml exports SYSC_GO_RELEASE_VERSION from the pushed tag so a release
// cannot ship with a stale LibraryVersion. Outside the release workflow the
// variable is unset and this test skips.
func TestLibraryVersionMatchesReleaseTag(t *testing.T) {
	want := os.Getenv("SYSC_GO_RELEASE_VERSION")
	if want == "" {
		t.Skip("SYSC_GO_RELEASE_VERSION not set; only the release workflow sets it")
	}
	if LibraryVersion != want {
		t.Fatalf("LibraryVersion = %q, want %q: bump animations/registry.go before tagging (issue #180)", LibraryVersion, want)
	}
}
