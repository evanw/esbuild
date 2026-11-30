package bundler

import (
	"testing"

	"github.com/evanw/esbuild/internal/cache"
	"github.com/evanw/esbuild/internal/config"
	"github.com/evanw/esbuild/internal/fs"
	"github.com/evanw/esbuild/internal/logger"
	"github.com/evanw/esbuild/internal/resolver"
)

func TestRepeatedRequireResolve(t *testing.T) {
	const entry = "/project/entry.js"
	const contents = `try { require.resolve('./dep.js') } catch {}
require.resolve('./dep.js')`
	for _, tc := range []struct {
		name      string
		hasTarget bool
	}{
		{name: "missing target"},
		{name: "local target", hasTarget: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			files := map[string]string{entry: contents}
			if tc.hasTarget {
				files["/project/dep.js"] = "console.log('dep')"
			}
			fileSystem := fs.MockFS(files, fs.MockUnix, "/project")
			log := logger.NewDeferLog(logger.DeferLogNoVerboseOrDebug, nil)
			caches := cache.MakeCacheSet()
			options := config.Options{
				Mode:              config.ModeBundle,
				Platform:          config.PlatformNode,
				OutputFormat:      config.FormatCommonJS,
				ExtensionToLoader: DefaultExtensionToLoaderMap(),
			}
			path := logger.Path{Text: entry, Namespace: "file"}
			results := make(chan parseResult, 1)
			parseFile(parseArgs{
				fs:          fileSystem,
				log:         log,
				caches:      caches,
				res:         resolver.NewResolver(config.BuildCall, fileSystem, log, caches, &options),
				keyPath:     path,
				prettyPaths: resolver.MakePrettyPaths(fileSystem, path),
				options:     options,
				results:     results,
			})

			result := <-results
			if !result.ok || len(result.resolveResults) != 2 {
				t.Fatalf("Expected two parsed imports, got %d (parse succeeded: %t)", len(result.resolveResults), result.ok)
			}
			for i, resolved := range result.resolveResults {
				if resolved != nil {
					t.Errorf("Unexpected resolved path for call %d: %q", i+1, resolved.PathPair.Primary.Text)
				}
			}
			msgs := log.Done()
			if len(msgs) != 1 || msgs[0].Kind != logger.Warning ||
				msgs[0].ID != logger.MsgID_Bundler_RequireResolveNotExternal ||
				msgs[0].Data.Location == nil || msgs[0].Data.Location.Line != 2 {
				t.Errorf("Expected one require-resolve-not-external warning on line 2, got %+v", msgs)
			}
		})
	}
}
