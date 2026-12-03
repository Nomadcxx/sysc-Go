package packaging_test

import (
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

func TestPKGBUILDPinsFetchedSource(t *testing.T) {
	pkgbuild := readRepoFile(t, "PKGBUILD")
	srcinfo := readRepoFile(t, ".SRCINFO")

	ver := mustMatch(t, pkgbuild, `(?m)^pkgver=([0-9.]+)$`)
	sum := mustMatch(t, pkgbuild, `(?m)^sha256sums=\('([0-9a-f]{64})'\)$`)
	goVersion := mustMatch(t, readRepoFile(t, "go.mod"), `(?m)^go ([0-9.]+)$`)
	goDependency := mustMatch(t, pkgbuild, `(?m)^makedepends=\('go>=([0-9.]+)'\)$`)
	if goDependency != goVersion {
		t.Fatalf("PKGBUILD Go dependency = %s, want go.mod requirement %s", goDependency, goVersion)
	}
	if !strings.Contains(pkgbuild, "archive/v${pkgver}.tar.gz") {
		t.Fatal("PKGBUILD source URL does not follow v${pkgver}")
	}

	srcVer := mustMatch(t, srcinfo, `(?m)^\tpkgver = ([0-9.]+)$`)
	srcSum := mustMatch(t, srcinfo, `(?m)^\tsha256sums = ([0-9a-f]{64})$`)
	source := mustMatch(t, srcinfo, `(?m)^\tsource = (.+)$`)
	if srcVer != ver || srcSum != sum {
		t.Fatalf(".SRCINFO pkgver/sha256sums = %s / %s, PKGBUILD has %s / %s", srcVer, srcSum, ver, sum)
	}
	wantSource := "syscgo-" + ver + ".tar.gz::https://github.com/Nomadcxx/sysc-Go/archive/v" + ver + ".tar.gz"
	if source != wantSource {
		t.Fatalf(".SRCINFO source = %s, want %s", source, wantSource)
	}
}

// TestPKGBUILDVersionNotAheadOfLibrary guards issue #180 from the other side:
// packaging must not claim a version newer than the library reports, which
// would mean the PKGBUILD pins a release that does not exist yet. Being behind
// is allowed (the library constant is bumped before the release is tagged).
func TestPKGBUILDVersionNotAheadOfLibrary(t *testing.T) {
	pkgver := mustMatch(t, readRepoFile(t, "PKGBUILD"), `(?m)^pkgver=([0-9.]+)$`)
	registry := readRepoFile(t, filepath.Join("animations", "registry.go"))
	library := mustMatch(t, registry, `LibraryVersion = "([0-9.]+)"`)
	if compareVersions(pkgver, library) > 0 {
		t.Fatalf("PKGBUILD pkgver %s is ahead of animations.LibraryVersion %s; packaging must pin a released version", pkgver, library)
	}
}

func compareVersions(a, b string) int {
	as, bs := strings.Split(a, "."), strings.Split(b, ".")
	n := len(as)
	if len(bs) > n {
		n = len(bs)
	}
	for i := 0; i < n; i++ {
		var av, bv int
		if i < len(as) {
			av, _ = strconv.Atoi(as[i])
		}
		if i < len(bs) {
			bv, _ = strconv.Atoi(bs[i])
		}
		if av != bv {
			if av > bv {
				return 1
			}
			return -1
		}
	}
	return 0
}

func readRepoFile(t *testing.T, name string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("..", name))
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func mustMatch(t *testing.T, text, pattern string) string {
	t.Helper()
	m := regexp.MustCompile(pattern).FindStringSubmatch(text)
	if m == nil {
		t.Fatalf("pattern %s did not match", pattern)
	}
	return m[1]
}
