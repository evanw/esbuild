package linker_test

import (
	"encoding/json"
	"io/ioutil"
	"os"
	"path/filepath"
	"testing"

	"github.com/evanw/esbuild/pkg/api"
)

func TestMetafileCSSBundleWithQuotedOutputPath(t *testing.T) {
	workDir, err := ioutil.TempDir("", "esbuild-linker-audit-")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(workDir)

	if err := ioutil.WriteFile(filepath.Join(workDir, "entry.js"), []byte(`import "./style.css"; console.log(1);`), 0644); err != nil {
		t.Fatal(err)
	}
	if err := ioutil.WriteFile(filepath.Join(workDir, "style.css"), []byte(`a { color: red }`), 0644); err != nil {
		t.Fatal(err)
	}

	result := api.Build(api.BuildOptions{
		AbsWorkingDir: workDir,
		EntryPoints:   []string{"entry.js"},
		Bundle:        true,
		Outdir:        filepath.Join(workDir, "out"),
		EntryNames:    `bundle"name`,
		Metafile:      true,
		Write:         false,
		LogLevel:      api.LogLevelSilent,
	})
	if len(result.Errors) > 0 {
		t.Fatalf("Build failed: %s", result.Errors[0].Text)
	}

	var metafile struct {
		Outputs map[string]struct {
			CSSBundle string `json:"cssBundle"`
		} `json:"outputs"`
	}
	if err := json.Unmarshal([]byte(result.Metafile), &metafile); err != nil {
		t.Fatalf("Metafile is not valid JSON: %s\n%s", err, result.Metafile)
	}

	output := metafile.Outputs[filepath.ToSlash(filepath.Join("out", `bundle"name.js`))]
	if expected := filepath.ToSlash(filepath.Join("out", `bundle"name.css`)); output.CSSBundle != expected {
		t.Fatalf("Expected cssBundle %q but got %q", expected, output.CSSBundle)
	}
}
