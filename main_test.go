// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 kept contributors

package main

import (
	"bytes"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func runCLI(args ...string) (int, string, string) {
	var out, errb bytes.Buffer
	code := run(args, &out, &errb)
	return code, out.String(), errb.String()
}

func TestList(t *testing.T) {
	code, out, _ := runCLI("list")
	if code != 0 {
		t.Fatalf("exit %d", code)
	}
	for _, name := range []string{"go-api", "static-site", "node-api"} {
		if !strings.Contains(out, name) {
			t.Errorf("list missing %s:\n%s", name, out)
		}
	}
	// Every embedded template must be documented and vice versa.
	names := templateNames()
	if len(names) != len(descriptions) {
		t.Fatalf("templates %v vs descriptions %v", names, descriptions)
	}
	for _, n := range names {
		if descriptions[n] == "" {
			t.Errorf("template %s has no description", n)
		}
	}
}

func TestUsageAndErrors(t *testing.T) {
	if code, _, _ := runCLI(); code != 2 {
		t.Fatalf("no args exit %d", code)
	}
	if code, _, errs := runCLI("bogus"); code != 2 || !strings.Contains(errs, "unknown command") {
		t.Fatalf("bogus: %d %s", code, errs)
	}
	if code, out, _ := runCLI("version"); code != 0 || !strings.Contains(out, "0.1.0") {
		t.Fatalf("version: %d %s", code, out)
	}
	dir := t.TempDir()
	if code, _, errs := runCLI("new", "rust-api", "x", "-dir", filepath.Join(dir, "a")); code != 1 || !strings.Contains(errs, "unknown template") {
		t.Fatalf("unknown template: %d %s", code, errs)
	}
	if code, _, errs := runCLI("new", "go-api", "Bad Name!", "-dir", filepath.Join(dir, "b")); code != 1 || !strings.Contains(errs, "invalid name") {
		t.Fatalf("bad name: %d %s", code, errs)
	}
	if code, _, _ := runCLI("new", "go-api"); code != 2 {
		t.Fatalf("missing name exit %d", code)
	}
	// Refuses to overwrite a non-empty directory.
	full := filepath.Join(dir, "full")
	os.MkdirAll(full, 0o755)
	os.WriteFile(filepath.Join(full, "keep.txt"), []byte("x"), 0o644)
	if code, _, errs := runCLI("new", "static-site", "site", "-dir", full); code != 1 || !strings.Contains(errs, "not empty") {
		t.Fatalf("non-empty dir: %d %s", code, errs)
	}
}

func generate(t *testing.T, tpl, name string, extra ...string) string {
	t.Helper()
	dir := filepath.Join(t.TempDir(), name)
	args := append([]string{"new", tpl, name, "-dir", dir}, extra...)
	code, out, errs := runCLI(args...)
	if code != 0 {
		t.Fatalf("new %s: exit %d\n%s%s", tpl, code, out, errs)
	}
	for _, f := range []string{"README.md", "Dockerfile", ".gitignore", ".github/workflows/ci.yml"} {
		b, err := os.ReadFile(filepath.Join(dir, f))
		if err != nil || len(b) == 0 {
			t.Fatalf("%s: missing %s", tpl, f)
		}
		if strings.Contains(string(b), "[[") {
			t.Fatalf("%s/%s has unrendered placeholders", tpl, f)
		}
	}
	ci, _ := os.ReadFile(filepath.Join(dir, ".github/workflows/ci.yml"))
	if !strings.Contains(string(ci), "actions/checkout@v4") || !strings.Contains(string(ci), "docker build -t "+name+":${{ github.sha }}") {
		t.Fatalf("%s ci.yml:\n%s", tpl, ci)
	}
	filepath.WalkDir(dir, func(p string, d os.DirEntry, err error) error {
		if strings.HasSuffix(p, ".tmpl") {
			t.Errorf("left .tmpl suffix on %s", p)
		}
		return nil
	})
	return dir
}

func TestNewGoAPIBuildsAndPasses(t *testing.T) {
	dir := generate(t, "go-api", "orders", "-module", "github.com/acme/orders")
	mod, _ := os.ReadFile(filepath.Join(dir, "go.mod"))
	if !strings.HasPrefix(string(mod), "module github.com/acme/orders\n") {
		t.Fatalf("go.mod: %s", mod)
	}
	goBin, err := exec.LookPath("go")
	if err != nil {
		t.Skip("go not on PATH; skipping build of generated project")
	}
	for _, args := range [][]string{{"vet", "./..."}, {"test", "./..."}} {
		cmd := exec.Command(goBin, args...)
		cmd.Dir = dir
		cmd.Env = append(os.Environ(), "GOFLAGS=-mod=mod", "GOWORK=off")
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("go %v in generated project: %v\n%s", args, err, out)
		}
	}
}

func TestNewGoAPIDefaultModule(t *testing.T) {
	dir := generate(t, "go-api", "svc")
	mod, _ := os.ReadFile(filepath.Join(dir, "go.mod"))
	if !strings.HasPrefix(string(mod), "module example.com/svc\n") {
		t.Fatalf("go.mod: %s", mod)
	}
}

func TestNewStaticSite(t *testing.T) {
	dir := generate(t, "static-site", "landing")
	html, _ := os.ReadFile(filepath.Join(dir, "index.html"))
	if !strings.Contains(string(html), "<title>landing</title>") {
		t.Fatalf("index.html: %s", html)
	}
	if _, err := os.Stat(filepath.Join(dir, "style.css")); err != nil {
		t.Fatal(err)
	}
}

func TestNewNodeAPI(t *testing.T) {
	dir := generate(t, "node-api", "billing")
	raw, _ := os.ReadFile(filepath.Join(dir, "package.json"))
	var pkg struct {
		Name    string            `json:"name"`
		Scripts map[string]string `json:"scripts"`
	}
	if err := json.Unmarshal(raw, &pkg); err != nil || pkg.Name != "billing" || pkg.Scripts["test"] == "" {
		t.Fatalf("package.json %s: %v", raw, err)
	}
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("node not on PATH; skipping tests of generated project")
	}
	cmd := exec.Command(node, "--test")
	cmd.Dir = dir
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("node --test in generated project: %v\n%s", err, out)
	}
}
