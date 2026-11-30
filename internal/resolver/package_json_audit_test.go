package resolver

import (
	"testing"
)

func TestPackageJSONPatternTargetEncodedDotSegments(t *testing.T) {
	r := resolverQuery{}
	target := pjEntry{kind: pjString, strData: "./*.js"}

	resolved, status, debug := r.esmPackageTargetResolve("/", target, "%2e%2e/secret", true, false, nil)
	if status != pjStatusExact {
		t.Fatalf("unexpected target status: %v", status)
	}
	resolved, status, _ = r.esmHandlePostConditions(resolved, status, debug)
	if status != pjStatusInvalidModuleSpecifier {
		t.Fatalf("expected encoded dot segments to be rejected, got path %q with status %v", resolved, status)
	}
}
