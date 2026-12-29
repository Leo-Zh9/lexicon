package main

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
)

const broken = `<?xml version="1.0" encoding="utf-8"?>
<!DOCTYPE TS>
<TS version="2.1" language="de"><context><name>a</name>
<message><source>Open %1</source><translation>Öffnen</translation></message>
<message><source>&lt;b&gt;Save&lt;/b&gt;</source><translation>&lt;i&gt;Speichern&lt;/i&gt;</translation></message>
</context></TS>
`

// tree writes the named files under a temporary directory.
func tree(t *testing.T, files map[string]string) string {
	t.Helper()
	dir := t.TempDir()
	for name, content := range files {
		p := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

// The GitHub Action checks "." by default, so a repository's TypeScript must
// not be read as Qt, while a damaged Qt file still has to be reported.
func TestExpandSkipsTypeScript(t *testing.T) {
	dir := tree(t, map[string]string{
		"i18n/app_de.ts":    broken,
		"i18n/bom.ts":       "\ufeff" + broken,
		"i18n/conflict.ts":  "<<<<<<< HEAD\n",
		"i18n/utf16.ts":     "\xff\xfe<\x00T\x00S\x00",
		"i18n/latin1.ts":    "\xd6ffnen",
		"i18n/app.xlf":      "<xliff/>",
		"src/app.ts":        "export const a: number = 1;\n",
		"src/types.d.ts":    "// types\ndeclare module 'x';\n",
		"src/empty.ts":      "",
		"src/component.tsx": "<div/>",
	})
	got, err := expand([]string{dir})
	if err != nil {
		t.Fatal(err)
	}
	for i := range got {
		got[i], _ = filepath.Rel(dir, got[i])
	}
	want := []string{"i18n/app.xlf", "i18n/app_de.ts", "i18n/bom.ts", "i18n/conflict.ts", "i18n/latin1.ts", "i18n/utf16.ts"}
	if !slices.Equal(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
	named := filepath.Join(dir, "src", "app.ts")
	if got, _ := expand([]string{named}); !slices.Equal(got, []string{named}) {
		t.Errorf("a file named on the command line was dropped: %v", got)
	}
}

// The exit code is what fails a CI run.
func TestValidateExitCode(t *testing.T) {
	dir := tree(t, map[string]string{"bad/app_de.ts": broken, "ok/app.ts": "export {};\n", "junk/x.ts": "<not a translation file>"})
	bad := filepath.Join(dir, "bad")
	cases := []struct {
		args []string
		want int
	}{
		{[]string{bad}, 1},
		{[]string{"-fail-on", "none", bad}, 0},
		{[]string{"-fail-on", "review", bad}, 1},
		{[]string{"-fail-on", "reviews", bad}, 2},
		{[]string{filepath.Join(dir, "ok")}, 0},
		{[]string{"-fail-on", "none", filepath.Join(dir, "junk")}, 1},
		{[]string{filepath.Join(dir, "absent")}, 2},
		{[]string{"../../fixtures/ts/demo_de.ts", "../../fixtures/xliff"}, 0},
		{[]string{"../../site/samples/sample_de_1.1.ts"}, 1},
	}
	for _, c := range cases {
		if got := validateFiles(c.args); got != c.want {
			t.Errorf("validate %v: exit %d, want %d", c.args, got, c.want)
		}
	}
}

func TestGitHubPropertyEscaping(t *testing.T) {
	if got, want := ghProperty("a\n::error::x,y%.ts"), "a%0A%3A%3Aerror%3A%3Ax%2Cy%25.ts"; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}
