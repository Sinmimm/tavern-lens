package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writeRealm(t *testing.T, files map[string]string) string {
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

const cleanRealm = `package demo

import "strconv"

var counter int

func Increment(_ realm) int {
	counter++
	return counter
}

func Value() int {
	return counter
}

func Render(_ string) string {
	return "Count: " + strconv.Itoa(counter)
}
`

const dirtyRealm = `package demo

import (
	"strconv"

	"gno.land/r/demo/counter"
)

var counter int

func Increment(_ realm) int {
	counter++
	return counter
}

func Drain(_ realm) {
	std.OriginSend(counterAddr, coins)
	if std.IsUser() {
		counter = 0
	}
}

func Render(_ string) string {
	_ = counter
	return "Count: " + strconv.Itoa(counter)
}
`

func TestAuditLocalClean(t *testing.T) {
	dir := writeRealm(t, map[string]string{"demo.gno": cleanRealm})
	files, err := loadLocal(dir)
	if err != nil {
		t.Fatal(err)
	}
	r := buildReport(dir, files)
	if len(r.findings) != 0 {
		t.Fatalf("clean realm should have no findings, got %v", r.findings)
	}
	if r.scoreValue != 100 {
		t.Fatalf("clean realm should score 100, got %d", r.scoreValue)
	}
	if len(r.functions) != 3 {
		t.Fatalf("expected 3 functions, got %d", len(r.functions))
	}
	names := []string{r.functions[0].name, r.functions[1].name, r.functions[2].name}
	if strings.Join(names, ",") != "Increment,Value,Render" {
		t.Fatalf("unexpected function list: %v", names)
	}
	if len(r.imports) != 1 || r.imports[0] != "strconv" {
		t.Fatalf("unexpected imports: %v", r.imports)
	}
}

func TestAuditLocalDirty(t *testing.T) {
	dir := writeRealm(t, map[string]string{"demo.gno": dirtyRealm})
	files, err := loadLocal(dir)
	if err != nil {
		t.Fatal(err)
	}
	r := buildReport(dir, files)
	if len(r.findings) != 3 {
		t.Fatalf("expected 3 findings, got %d: %v", len(r.findings), r.findings)
	}
	// High -40, Medium -20, Medium -20 => 20.
	if r.scoreValue != 20 {
		t.Fatalf("expected score 20, got %d", r.scoreValue)
	}
	// Drain() is the only function whose body fires a rule.
	var risky []string
	for _, fn := range r.functions {
		if len(fn.findings) > 0 {
			risky = append(risky, fn.name)
		}
	}
	if len(risky) != 1 || risky[0] != "Drain" {
		t.Fatalf("expected risky funcs [Drain], got %v", risky)
	}
	if len(r.imports) != 2 {
		t.Fatalf("expected 2 imports, got %v", r.imports)
	}
}

func TestDiffLocal(t *testing.T) {
	v1 := writeRealm(t, map[string]string{"demo.gno": dirtyRealm})
	v2src := strings.Replace(dirtyRealm, "std.OriginSend(counterAddr, coins)\n\t", "", 1)
	v2src = strings.Replace(v2src, "\t\"gno.land/r/demo/counter\"\n", "", 1)
	v2src += `
func Reset(_ realm) {
	counter = 0
}
`
	v2 := writeRealm(t, map[string]string{"demo.gno": v2src})

	oldFiles, err := loadLocal(v1)
	if err != nil {
		t.Fatal(err)
	}
	newFiles, err := loadLocal(v2)
	if err != nil {
		t.Fatal(err)
	}
	d := diffReports(buildReport(v1, oldFiles), buildReport(v2, newFiles))

	if len(d.fixed) != 2 {
		t.Fatalf("expected 2 fixed findings (TL-001, TL-003), got %v", d.fixed)
	}
	if len(d.newFindings) != 0 {
		t.Fatalf("expected 0 new findings, got %v", d.newFindings)
	}
	if len(d.persistent) != 1 || d.persistent[0].id != "TL-002" {
		t.Fatalf("expected persistent [TL-002], got %v", d.persistent)
	}
	if len(d.funcAdded) != 1 || d.funcAdded[0] != "Reset()" {
		t.Fatalf("expected added func [Reset()], got %v", d.funcAdded)
	}
	if len(d.impRemoved) != 1 || d.impRemoved[0] != "gno.land/r/demo/counter" {
		t.Fatalf("expected removed import [gno.land/r/demo/counter], got %v", d.impRemoved)
	}
	// v1 score 20 -> v2 score 80 (only TL-002 remains).
	if d.scoreOld != 20 || d.scoreNew != 80 {
		t.Fatalf("expected score 20 -> 80, got %d -> %d", d.scoreOld, d.scoreNew)
	}
}

// TestAuditRemoteLive audits a real realm deployed on Onyx (the Gnome
// Tavern competitor realm). It needs network access to the Onyx RPC, so
// it only runs with TL_AUDIT_LIVE=1; `go test ./...` stays green offline.
func TestAuditRemoteLive(t *testing.T) {
	if os.Getenv("TL_AUDIT_LIVE") != "1" {
		t.Skip("set TL_AUDIT_LIVE=1 to run the live Onyx audit test")
	}
	pkg := "gno.land/r/g17dvvky49vjqj6a4cjhwcvzctteqjm9stee000h/gnometavern"
	files, err := fetchRemote(defaultRemote, pkg)
	if err != nil {
		t.Fatal(err)
	}
	if len(files) == 0 {
		t.Fatal("expected at least one .gno file from the live realm")
	}
	r := buildReport(pkg, files)
	t.Logf("live audit: %d files, %d functions, %d findings, score %d",
		len(files), len(r.functions), len(r.findings), r.scoreValue)
}
