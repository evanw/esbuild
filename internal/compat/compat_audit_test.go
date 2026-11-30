package compat

import "testing"

func TestCompareSemverLargeNumericPreRelease(t *testing.T) {
	a := Semver{Parts: []int{1, 0, 0}, PreRelease: "-alpha.10000000000000000000"}
	b := Semver{Parts: []int{1, 0, 0}, PreRelease: "-alpha.9999999999999999999"}
	if comparison := CompareSemver(a, b); comparison <= 0 {
		t.Fatalf("expected %q to be newer than %q, got comparison %d", a, b, comparison)
	}
	if comparison := CompareSemver(b, a); comparison >= 0 {
		t.Fatalf("expected %q to be older than %q, got comparison %d", b, a, comparison)
	}
}
