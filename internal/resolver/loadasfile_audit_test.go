package resolver

import (
	"testing"

	"github.com/evanw/esbuild/internal/ast"
	"github.com/evanw/esbuild/internal/config"
	"github.com/evanw/esbuild/internal/fs"
	"github.com/evanw/esbuild/internal/logger"
)

func TestLoadAsFileReturnsActualCase(t *testing.T) {
	mockFS := fs.MockFS(map[string]string{
		"/project/Foo.js": "contents",
	}, fs.MockUnix, "/project")
	r := NewResolver(config.BuildCall, mockFS, logger.NewDeferLog(logger.DeferLogNoVerboseOrDebug, nil), nil, &config.Options{
		ExtensionOrder: []string{".js"},
	})

	result, _ := r.Resolve("/project", "./foo.js", ast.ImportRequire)
	if result == nil {
		t.Fatal("expected a case-insensitive file match")
	}
	if result.PathPair.Primary.Text != "/project/Foo.js" {
		t.Fatalf("expected the path with its on-disk case, got %q", result.PathPair.Primary.Text)
	}
	if contents, err, _ := mockFS.ReadFile(result.PathPair.Primary.Text); err != nil || contents != "contents" {
		t.Fatalf("expected the resolved path to be readable, got contents %q and error %v", contents, err)
	}
}

func TestLoadAsIndexReturnsActualCase(t *testing.T) {
	mockFS := fs.MockFS(map[string]string{
		"/project/dir/Index.js": "contents",
	}, fs.MockUnix, "/project")
	r := NewResolver(config.BuildCall, mockFS, logger.NewDeferLog(logger.DeferLogNoVerboseOrDebug, nil), nil, &config.Options{
		ExtensionOrder: []string{".js"},
	})

	result, _ := r.Resolve("/project", "./dir", ast.ImportRequire)
	if result == nil {
		t.Fatal("expected a case-insensitive index file match")
	}
	if result.PathPair.Primary.Text != "/project/dir/Index.js" {
		t.Fatalf("expected the path with its on-disk case, got %q", result.PathPair.Primary.Text)
	}
	if contents, err, _ := mockFS.ReadFile(result.PathPair.Primary.Text); err != nil || contents != "contents" {
		t.Fatalf("expected the resolved path to be readable, got contents %q and error %v", contents, err)
	}
}
