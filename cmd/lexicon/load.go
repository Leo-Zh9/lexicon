package main

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
)

type manifest struct {
	Dataset      string `json:"dataset"`
	Format       string `json:"format"`
	Resource     string `json:"resource"`
	SourceLocale string `json:"source_locale"`
	Releases     []struct {
		Name  string `json:"name"`
		Files []struct {
			Locale string `json:"locale"`
			Role   string `json:"role"`
			Cache  string `json:"cache"`
		} `json:"files"`
	} `json:"releases"`
}

// load imports releases of a dataset manifest through the API, in order.
func load(args []string) int {
	fs := flag.NewFlagSet("load", flag.ExitOnError)
	api := fs.String("api", "http://127.0.0.1:8080", "API base URL")
	man := fs.String("manifest", "datasets/manifests/keepassxc.json", "dataset manifest")
	project := fs.String("project", "", "project slug (default: dataset name)")
	releases := fs.String("releases", "", "comma-separated release names (default: all)")
	locales := fs.String("locales", "", "comma-separated locales to import (default: all)")
	strategy := fs.String("strategy", "incremental", "incremental or full")
	noTr := fs.String("skip-translations", "", "comma-separated releases whose translation files are not imported")
	holdout := fs.String("holdout", "", "comma-separated releases created as holdout (kept out of translation memory)")
	quiet := fs.Bool("q", false, "print only the import reports as JSON lines")
	fs.Parse(args)

	raw, err := os.ReadFile(*man)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	var m manifest
	if err := json.Unmarshal(raw, &m); err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	if *project == "" {
		*project = m.Dataset
	}
	base := filepath.Dir(filepath.Dir(*man)) // datasets/
	want := set(*releases)
	wantLoc := set(*locales)
	skip := set(*noTr)
	hold := set(*holdout)
	c := &client{base: strings.TrimRight(*api, "/")}
	style := "qt"
	if m.Format == "xliff" {
		style = "printf"
	}
	if code, body := c.do("POST", "/api/projects", "application/json", mustJSON(map[string]any{"slug": *project, "name": m.Dataset, "source_locale": m.SourceLocale, "placeholder_style": style})); code != 201 && code != 409 {
		fmt.Fprintf(os.Stderr, "create project: %d %s\n", code, body)
		return 1
	}
	for _, rel := range m.Releases {
		if len(want) > 0 && !want[rel.Name] {
			continue
		}
		if code, body := c.do("POST", "/api/projects/"+*project+"/releases", "application/json", mustJSON(map[string]any{"name": rel.Name, "holdout": hold[rel.Name]})); code != 201 && code != 409 {
			fmt.Fprintf(os.Stderr, "create release: %d %s\n", code, body)
			return 1
		}
		for _, role := range []string{"source", "translation"} {
			for _, f := range rel.Files {
				if f.Role != role || (role == "translation" && (skip[rel.Name] || (len(wantLoc) > 0 && !wantLoc[f.Locale]))) {
					continue
				}
				data, err := os.ReadFile(filepath.Join(base, f.Cache))
				if err != nil {
					fmt.Fprintln(os.Stderr, err)
					return 1
				}
				q := url.Values{"resource": {m.Resource}, "locale": {f.Locale}, "role": {role}, "strategy": {*strategy}}
				code, body := c.do("POST", "/api/projects/"+*project+"/releases/"+url.PathEscape(rel.Name)+"/files?"+q.Encode(), "application/octet-stream", data)
				if code != 200 {
					fmt.Fprintf(os.Stderr, "import %s %s %s: %d %s\n", rel.Name, f.Locale, role, code, body)
					return 1
				}
				if *quiet {
					fmt.Println(string(body))
					continue
				}
				var rep map[string]any
				json.Unmarshal(body, &rep)
				fmt.Printf("%s %-6s %-11s units=%v writes=%v ms=%v", rel.Name, f.Locale, role, rep["units"], rep["writes_total"], rep["duration_ms"])
				if role == "source" {
					fmt.Printf(" added=%v modified=%v unchanged=%v removed=%v", rep["added"], rep["modified"], rep["unchanged"], rep["removed"])
					if s, ok := rep["schedule"].(map[string]any); ok {
						fmt.Printf(" jobs=%v reuse=%v", s["jobs_scheduled"], s["exact_reuse"])
					}
				} else {
					fmt.Printf(" approved=%v candidates=%v unmatched=%v invalid=%v", rep["approved"], rep["candidates"], rep["unmatched"], rep["validation_errors"])
				}
				fmt.Println()
			}
		}
	}
	return 0
}

type client struct{ base string }

func (c *client) do(method, path, ctype string, body []byte) (int, []byte) {
	req, _ := http.NewRequest(method, c.base+path, bytes.NewReader(body))
	req.Header.Set("Content-Type", ctype)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return 0, []byte(err.Error())
	}
	defer resp.Body.Close()
	b, _ := io.ReadAll(resp.Body)
	return resp.StatusCode, b
}

func set(csv string) map[string]bool {
	m := map[string]bool{}
	for _, s := range strings.Split(csv, ",") {
		if s = strings.TrimSpace(s); s != "" {
			m[s] = true
		}
	}
	return m
}

func mustJSON(v any) []byte {
	b, _ := json.Marshal(v)
	return b
}
