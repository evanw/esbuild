package api

import (
	"fmt"
	"io/ioutil"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/evanw/esbuild/internal/fs"
	"github.com/evanw/esbuild/internal/test"
)

func TestStripDirPrefix(t *testing.T) {
	expectSuccess := func(path string, prefix string, allowedSlashes string, expected string) {
		t.Helper()
		t.Run(fmt.Sprintf("path=%s prefix=%s slashes=%s", path, prefix, allowedSlashes), func(t *testing.T) {
			t.Helper()
			observed, ok := stripDirPrefix(path, prefix, allowedSlashes)
			if !ok {
				t.Fatalf("Unexpected failure")
			}
			test.AssertEqualWithDiff(t, observed, expected)
		})
	}

	expectFailure := func(path string, prefix string, allowedSlashes string) {
		t.Helper()
		t.Run(fmt.Sprintf("path=%s prefix=%s slashes=%s", path, prefix, allowedSlashes), func(t *testing.T) {
			t.Helper()
			_, ok := stripDirPrefix(path, prefix, allowedSlashes)
			if ok {
				t.Fatalf("Unexpected success")
			}
		})
	}

	// Note: People sometimes set "outdir" to "/" and expect that to work:
	// https://github.com/evanw/esbuild/issues/3027

	expectSuccess(`/foo/bar/baz`, ``, `/`, `/foo/bar/baz`)
	expectSuccess(`/foo/bar/baz`, `/`, `/`, `foo/bar/baz`)
	expectSuccess(`/foo/bar/baz`, `/foo`, `/`, `bar/baz`)
	expectSuccess(`/foo/bar/baz`, `/foo/bar`, `/`, `baz`)
	expectSuccess(`/foo/bar/baz`, `/foo/bar/baz`, `/`, ``)
	expectSuccess(`/foo/bar//baz`, `/foo/bar`, `/`, `/baz`)
	expectSuccess(`C:\foo\bar\baz`, ``, `\/`, `C:\foo\bar\baz`)
	expectSuccess(`C:\foo\bar\baz`, `C:`, `\/`, `foo\bar\baz`)
	expectSuccess(`C:\foo\bar\baz`, `C:\`, `\/`, `foo\bar\baz`)
	expectSuccess(`C:\foo\bar\baz`, `C:\foo`, `\/`, `bar\baz`)
	expectSuccess(`C:\foo\bar\baz`, `C:\foo\bar`, `\/`, `baz`)
	expectSuccess(`C:\foo\bar\baz`, `C:\foo\bar\baz`, `\/`, ``)
	expectSuccess(`C:\foo\bar\\baz`, `C:\foo\bar`, `\/`, `\baz`)
	expectSuccess(`C:\foo\bar/baz`, `C:\foo\bar`, `\/`, `baz`)

	expectFailure(`/foo/bar`, `/foo/ba`, `/`)
	expectFailure(`/foo/bar`, `/fo`, `/`)
	expectFailure(`C:\foo\bar`, `C:\foo\ba`, `\/`)
	expectFailure(`C:\foo\bar`, `C:\fo`, `\/`)
	expectFailure(`C:/foo/bar`, `C:\foo`, `\/`)
}

func TestPluginResolveDirectoryCache(t *testing.T) {
	dir, err := ioutil.TempDir("", "esbuild")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(dir)

	// These lookups share the same directory but must have independent logs.
	var results [8]ResolveResult
	var resolve func() ResolveResult
	ctx, errors := contextImpl(BuildOptions{
		AbsWorkingDir: dir,
		Bundle:        true,
		Stdin:         &StdinOptions{Contents: "import 'test'"},
		Plugins: []Plugin{{Name: "test", Setup: func(build PluginBuild) {
			resolve = func() ResolveResult {
				return build.Resolve("./target", ResolveOptions{Kind: ResolveJSImportStatement, ResolveDir: dir})
			}
			build.OnResolve(OnResolveOptions{Filter: "^test$"}, func(args OnResolveArgs) (OnResolveResult, error) {
				var wg sync.WaitGroup
				for i := range results {
					wg.Add(1)
					go func(i int) {
						defer wg.Done()
						results[i] = resolve()
					}(i)
				}
				wg.Wait()
				return OnResolveResult{External: true}, nil
			})
		}}},
	})
	if ctx == nil {
		t.Fatal(errors)
	}
	defer ctx.Dispose()

	// Collect watch data synchronously, without starting the polling goroutine.
	ctx.args.options.WatchMode = true
	dir = ctx.realFS.Cwd()
	write := func(name string, contents string) {
		t.Helper()
		if err := ioutil.WriteFile(ctx.realFS.Join(dir, name), []byte(contents), 0644); err != nil {
			t.Fatal(err)
		}
	}
	write("package.json", `{"type":"invalid"}`)
	write("target.js", "")
	state := ctx.rebuild()
	if len(state.result.Errors) != 0 {
		t.Fatal(state.result.Errors)
	}
	for _, result := range results {
		if result.Path != ctx.realFS.Join(dir, "target.js") || len(result.Errors) != 0 || len(result.Warnings) != 1 ||
			result.Warnings[0].Text != `"invalid" is not a valid value for the "type" field` || len(result.Warnings[0].Notes) != 1 {
			t.Fatalf("Unexpected result: %+v", result)
		}
	}

	// The next build must pick up a new higher-priority file and a new error.
	write("target.ts", "")
	if check := state.watchData.Paths[dir]; check == nil || check() != ctx.realFS.Join(dir, "target.ts") {
		t.Fatal("Expected the plugin's directory lookup to be watched")
	}
	// A call between builds must not use the previous scan's cache either.
	test.AssertEqual(t, resolve().Path, ctx.realFS.Join(dir, "target.ts"))

	write("package.json", "{ invalid }")
	if result := ctx.Rebuild(); len(result.Errors) != 0 {
		t.Fatal(result.Errors)
	}
	for _, result := range results {
		if result.Path != ctx.realFS.Join(dir, "target.ts") || len(result.Warnings) != 0 || len(result.Errors) != 1 ||
			result.Errors[0].Text != `Expected string in JSON but found "invalid"` {
			t.Fatalf("Unexpected result: %+v", result)
		}
	}
}

func TestPluginResolveWatchENOTDIR(t *testing.T) {
	t.Run("ReadFileThenReadDirectory", func(t *testing.T) {
		dir, err := ioutil.TempDir("", "esbuild")
		if err != nil {
			t.Fatal(err)
		}
		defer os.RemoveAll(dir)

		ctx, errors := contextImpl(BuildOptions{
			AbsWorkingDir: dir,
			EntryPoints:   []string{"entry.js"},
			Bundle:        true,
			Plugins: []Plugin{{Name: "test", Setup: func(build PluginBuild) {
				build.OnResolve(OnResolveOptions{Filter: "^probe$"}, func(args OnResolveArgs) (OnResolveResult, error) {
					// Probing a subpath beneath an existing watched file calls
					// ReadDirectory(helper.js) -> ENOTDIR, which must not clobber
					// the file's watch entry.
					_ = build.Resolve("./helper.js/sub", ResolveOptions{
						Kind:       ResolveJSImportStatement,
						ResolveDir: args.ResolveDir,
					})
					return OnResolveResult{Path: "probe", Namespace: "virtual"}, nil
				})
				build.OnLoad(OnLoadOptions{Filter: "^probe$", Namespace: "virtual"}, func(args OnLoadArgs) (OnLoadResult, error) {
					contents := `export default "ok"`
					return OnLoadResult{Contents: &contents}, nil
				})
			}}},
		})
		if ctx == nil {
			t.Fatal(errors)
		}
		defer ctx.Dispose()

		ctx.args.options.WatchMode = true
		dir = ctx.realFS.Cwd()
		helperPath := ctx.realFS.Join(dir, "helper.js")
		entryPath := ctx.realFS.Join(dir, "entry.js")
		write := func(path string, contents string) {
			t.Helper()
			if err := ioutil.WriteFile(path, []byte(contents), 0644); err != nil {
				t.Fatal(err)
			}
		}

		// First test with a recently written file (stateFileUnusableModKey).
		write(helperPath, `import p from "probe"; export default "v1_" + p`)
		write(entryPath, `import h from "./helper.js"; console.log(h)`)

		state := ctx.rebuild()
		if len(state.result.Errors) != 0 {
			t.Fatal(state.result.Errors)
		}
		check := state.watchData.Paths[helperPath]
		if check == nil {
			t.Fatal("Expected helper.js to be watched")
		}
		test.AssertEqual(t, check(), "")

		write(helperPath, `import p from "probe"; export default "v2_updated_" + p`)
		test.AssertEqual(t, check(), helperPath)

		// Now age helper.js so ModKey is usable (stateFileHasModKey) and rebuild.
		oldTime := time.Now().Add(-10 * time.Second)
		if err := os.Chtimes(helperPath, oldTime, oldTime); err != nil {
			t.Fatal(err)
		}
		state = ctx.rebuild()
		if len(state.result.Errors) != 0 {
			t.Fatal(state.result.Errors)
		}
		check = state.watchData.Paths[helperPath]
		if check == nil {
			t.Fatal("Expected helper.js to be watched after aged rebuild")
		}
		test.AssertEqual(t, check(), "")

		write(helperPath, `import p from "probe"; export default "v3_updated_again_" + p`)
		test.AssertEqual(t, check(), helperPath)
	})

	t.Run("ReadDirectoryThenModKey", func(t *testing.T) {
		dir, err := ioutil.TempDir("", "esbuild")
		if err != nil {
			t.Fatal(err)
		}
		defer os.RemoveAll(dir)

		var resolvedDir string
		ctx, errors := contextImpl(BuildOptions{
			AbsWorkingDir: dir,
			EntryPoints:   []string{"entry.js"},
			Bundle:        true,
			Plugins: []Plugin{{Name: "test", Setup: func(build PluginBuild) {
				build.OnResolve(OnResolveOptions{Filter: "^probe$"}, func(args OnResolveArgs) (OnResolveResult, error) {
					// Runs before helper.js is loaded, storing stateDirUnreadable.
					_ = build.Resolve("./helper.js/sub", ResolveOptions{
						Kind:       ResolveJSImportStatement,
						ResolveDir: args.ResolveDir,
					})
					return OnResolveResult{Path: "probe", Namespace: "virtual"}, nil
				})
				build.OnLoad(OnLoadOptions{Filter: "^probe$", Namespace: "virtual"}, func(args OnLoadArgs) (OnLoadResult, error) {
					contents := `import h from "./helper.js"; export default h`
					return OnLoadResult{Contents: &contents, ResolveDir: resolvedDir}, nil
				})
			}}},
		})
		if ctx == nil {
			t.Fatal(errors)
		}
		defer ctx.Dispose()

		ctx.args.options.WatchMode = true
		resolvedDir = ctx.realFS.Cwd()
		helperPath := ctx.realFS.Join(resolvedDir, "helper.js")
		entryPath := ctx.realFS.Join(resolvedDir, "entry.js")
		write := func(path string, contents string) {
			t.Helper()
			if err := ioutil.WriteFile(path, []byte(contents), 0644); err != nil {
				t.Fatal(err)
			}
		}

		write(helperPath, `export default "old_v1"`)
		write(entryPath, `import x from "probe"; console.log(x)`)
		oldTime := time.Now().Add(-10 * time.Second)
		if err := os.Chtimes(helperPath, oldTime, oldTime); err != nil {
			t.Fatal(err)
		}

		// Build #1 populates FSCache with a usable ModKey for helper.js.
		state := ctx.rebuild()
		if len(state.result.Errors) != 0 {
			t.Fatal(state.result.Errors)
		}
		if len(state.result.OutputFiles) != 1 || !strings.Contains(string(state.result.OutputFiles[0].Contents), "old_v1") {
			t.Fatalf("Unexpected Build #1 output: %+v", state.result.OutputFiles)
		}

		// Build #2 runs ReadDirectory(helper.js) -> ENOTDIR (stateDirUnreadable)
		// before FSCache hits via ModKey(helper.js) without calling ReadFile.
		state = ctx.rebuild()
		if len(state.result.Errors) != 0 {
			t.Fatal(state.result.Errors)
		}
		check := state.watchData.Paths[helperPath]
		if check == nil {
			t.Fatal("Expected helper.js to be watched on warm-FSCache rebuild")
		}
		test.AssertEqual(t, check(), "")

		write(helperPath, `export default "new_v2_updated"`)
		test.AssertEqual(t, check(), helperPath)

		// Build #3 must pick up the edited contents.
		state = ctx.rebuild()
		if len(state.result.Errors) != 0 {
			t.Fatal(state.result.Errors)
		}
		if len(state.result.OutputFiles) != 1 || !strings.Contains(string(state.result.OutputFiles[0].Contents), "new_v2_updated") {
			t.Fatalf("Unexpected Build #3 output: %+v", state.result.OutputFiles)
		}
	})

	t.Run("DirectReadFileThenReadDirectory", func(t *testing.T) {
		dir, err := ioutil.TempDir("", "esbuild")
		if err != nil {
			t.Fatal(err)
		}
		defer os.RemoveAll(dir)

		realFS, err := fs.RealFS(fs.RealFSOptions{
			AbsWorkingDir: dir,
			WantWatchData: true,
		})
		if err != nil {
			t.Fatal(err)
		}
		filePath := realFS.Join(realFS.Cwd(), "file.js")
		if err := ioutil.WriteFile(filePath, []byte("v1"), 0644); err != nil {
			t.Fatal(err)
		}

		// ReadFile sets stateFileNeedModKey; a subsequent ENOTDIR ReadDirectory
		// must not overwrite it with stateDirUnreadable.
		if _, err, _ := realFS.ReadFile(filePath); err != nil {
			t.Fatal(err)
		}
		if _, err, _ := realFS.ReadDirectory(filePath); err == nil {
			t.Fatal("Expected ReadDirectory on a file to fail")
		}
		check := realFS.WatchData().Paths[filePath]
		if check == nil {
			t.Fatal("Expected file.js to be watched")
		}
		test.AssertEqual(t, check(), "")
		if err := ioutil.WriteFile(filePath, []byte("v2_updated"), 0644); err != nil {
			t.Fatal(err)
		}
		test.AssertEqual(t, check(), filePath)
	})
}

func TestPluginResolveOnStartCodegen(t *testing.T) {
	t.Run("SinglePlugin", func(t *testing.T) {
		dir, err := ioutil.TempDir("", "esbuild")
		if err != nil {
			t.Fatal(err)
		}
		defer os.RemoveAll(dir)

		realFS, err := fs.RealFS(fs.RealFSOptions{AbsWorkingDir: dir})
		if err != nil {
			t.Fatal(err)
		}
		dir = realFS.Cwd()
		srcDir := realFS.Join(dir, "src")
		if err := os.MkdirAll(srcDir, 0755); err != nil {
			t.Fatal(err)
		}
		if err := ioutil.WriteFile(realFS.Join(srcDir, "existing.js"), []byte(`export default 1`), 0644); err != nil {
			t.Fatal(err)
		}
		if err := ioutil.WriteFile(realFS.Join(dir, "entry.js"), []byte(`import g from "./src/generated"; console.log(g)`), 0644); err != nil {
			t.Fatal(err)
		}

		var beforeRes, afterRes ResolveResult
		result := Build(BuildOptions{
			AbsWorkingDir: dir,
			EntryPoints:   []string{"entry.js"},
			Bundle:        true,
			Plugins: []Plugin{{Name: "codegen", Setup: func(build PluginBuild) {
				build.OnStart(func() (OnStartResult, error) {
					beforeRes = build.Resolve("./existing", ResolveOptions{
						Kind:       ResolveJSImportStatement,
						ResolveDir: srcDir,
					})
					if err := ioutil.WriteFile(realFS.Join(srcDir, "generated.js"), []byte(`export default "single_codegen_ok"`), 0644); err != nil {
						return OnStartResult{}, err
					}
					afterRes = build.Resolve("./generated", ResolveOptions{
						Kind:       ResolveJSImportStatement,
						ResolveDir: srcDir,
					})
					return OnStartResult{}, nil
				})
			}}},
		})
		if len(result.Errors) != 0 {
			t.Fatal(result.Errors)
		}
		if len(beforeRes.Errors) != 0 || beforeRes.Path != realFS.Join(srcDir, "existing.js") {
			t.Fatalf("Unexpected beforeRes: %+v", beforeRes)
		}
		if len(afterRes.Errors) != 0 || afterRes.Path != realFS.Join(srcDir, "generated.js") {
			t.Fatalf("Unexpected afterRes: %+v", afterRes)
		}
		if len(result.OutputFiles) != 1 || !strings.Contains(string(result.OutputFiles[0].Contents), "single_codegen_ok") {
			t.Fatalf("Unexpected output: %+v", result.OutputFiles)
		}
	})

	t.Run("TwoPlugins", func(t *testing.T) {
		dir, err := ioutil.TempDir("", "esbuild")
		if err != nil {
			t.Fatal(err)
		}
		defer os.RemoveAll(dir)

		realFS, err := fs.RealFS(fs.RealFSOptions{AbsWorkingDir: dir})
		if err != nil {
			t.Fatal(err)
		}
		dir = realFS.Cwd()
		srcDir := realFS.Join(dir, "src")
		subDir := realFS.Join(srcDir, "sub")
		if err := os.MkdirAll(subDir, 0755); err != nil {
			t.Fatal(err)
		}
		if err := ioutil.WriteFile(realFS.Join(subDir, "a.js"), []byte(`export default 1`), 0644); err != nil {
			t.Fatal(err)
		}
		if err := ioutil.WriteFile(realFS.Join(dir, "entry.js"), []byte(`import g from "./src/generated"; console.log(g)`), 0644); err != nil {
			t.Fatal(err)
		}

		p1Done := make(chan struct{})
		var inspectorRes ResolveResult
		result := Build(BuildOptions{
			AbsWorkingDir: dir,
			EntryPoints:   []string{"entry.js"},
			Bundle:        true,
			Plugins: []Plugin{
				{
					Name: "inspector",
					Setup: func(build PluginBuild) {
						build.OnStart(func() (OnStartResult, error) {
							defer close(p1Done)
							inspectorRes = build.Resolve("./a", ResolveOptions{
								Kind:       ResolveJSImportStatement,
								ResolveDir: subDir,
							})
							return OnStartResult{}, nil
						})
					},
				},
				{
					Name: "codegen",
					Setup: func(build PluginBuild) {
						build.OnStart(func() (OnStartResult, error) {
							<-p1Done
							if err := ioutil.WriteFile(realFS.Join(srcDir, "generated.js"), []byte(`export default "two_plugin_codegen_ok"`), 0644); err != nil {
								return OnStartResult{}, err
							}
							return OnStartResult{}, nil
						})
					},
				},
			},
		})
		if len(result.Errors) != 0 {
			t.Fatal(result.Errors)
		}
		if len(inspectorRes.Errors) != 0 || inspectorRes.Path != realFS.Join(subDir, "a.js") {
			t.Fatalf("Unexpected inspectorRes: %+v", inspectorRes)
		}
		if len(result.OutputFiles) != 1 || !strings.Contains(string(result.OutputFiles[0].Contents), "two_plugin_codegen_ok") {
			t.Fatalf("Unexpected output: %+v", result.OutputFiles)
		}
	})
}

func BenchmarkPluginResolve(b *testing.B) {
	dir, err := os.Getwd()
	if err != nil {
		b.Fatal(err)
	}
	called := false
	result := Build(BuildOptions{
		Bundle: true,
		Stdin:  &StdinOptions{Contents: "import 'test'"},
		Plugins: []Plugin{{Name: "test", Setup: func(build PluginBuild) {
			build.OnResolve(OnResolveOptions{Filter: "^test$"}, func(args OnResolveArgs) (OnResolveResult, error) {
				called = true
				options := ResolveOptions{Kind: ResolveJSImportStatement, ResolveDir: dir}
				b.ResetTimer()
				for i := 0; i < b.N; i++ {
					if result := build.Resolve("./api.go", options); len(result.Errors) != 0 {
						return OnResolveResult{Errors: result.Errors}, nil
					}
				}
				b.StopTimer()
				return OnResolveResult{External: true}, nil
			})
		}}},
	})
	if len(result.Errors) != 0 {
		b.Fatal(result.Errors)
	}
	if !called {
		b.Fatal("Expected OnResolve to be called")
	}
}
