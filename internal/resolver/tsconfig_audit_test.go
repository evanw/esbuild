package resolver

import (
	"testing"

	"github.com/evanw/esbuild/internal/cache"
	"github.com/evanw/esbuild/internal/fs"
	"github.com/evanw/esbuild/internal/logger"
	"github.com/evanw/esbuild/internal/test"
)

func TestTSConfigDuplicatePathsKey(t *testing.T) {
	log := logger.NewDeferLog(logger.DeferLogAll, nil)
	source := test.SourceForTest(`{
		"compilerOptions": {
			"baseUrl": ".",
			"paths": {
				"alias": ["first"],
				"alias": ["second"]
			}
		}
	}`)
	caches := cache.MakeCacheSet()
	parsed := ParseTSConfigJSON(log, source, &caches.JSONCache, fs.MockFS(nil, fs.MockUnix, "/"), "/project", "/project", nil)
	if parsed == nil {
		t.Fatal("failed to parse tsconfig")
	}
	got := parsed.Paths.Map["alias"]
	if len(got) != 1 || got[0].Text != "second" {
		t.Fatalf("duplicate paths key should use the last value, got %#v", got)
	}
}
