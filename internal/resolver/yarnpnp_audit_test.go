package resolver

import (
	"testing"

	"github.com/evanw/esbuild/internal/config"
	"github.com/evanw/esbuild/internal/fs"
	"github.com/evanw/esbuild/internal/logger"
)

func TestYarnPnPUNCPath(t *testing.T) {
	manifestDir := `\\server\share\project`
	manifest := &pnpData{
		absDirPath: manifestDir,
		packageRegistryData: map[string]map[string]pnpPackage{
			"": {
				"": {packageDependencies: map[string]pnpIdentAndReference{
					"dep": {reference: "npm:1.0.0"},
				}},
			},
			"dep": {"npm:1.0.0": {packageLocation: "./dep/"}},
		},
		packageLocatorsByLocations: map[string]pnpPackageLocatorByLocation{
			"./":     {locator: pnpIdentAndReference{}},
			"./dep/": {locator: pnpIdentAndReference{ident: "dep", reference: "npm:1.0.0"}},
		},
	}
	r := resolverQuery{Resolver: NewResolver(config.BuildCall, fs.MockFS(nil, fs.MockUnix, "/"), logger.NewDeferLog(logger.DeferLogNoVerboseOrDebug, nil), nil, &config.Options{})}
	result := r.resolveToUnqualified("dep", manifestDir, manifest)
	if result.status != pnpSuccess {
		t.Fatalf("expected success, got status %d", result.status)
	}
	want := `\\server\share\project\dep`
	if result.pkgDirPath != want {
		t.Fatalf("expected package path %q, got %q", want, result.pkgDirPath)
	}
}
