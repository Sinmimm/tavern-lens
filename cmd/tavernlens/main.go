// Command tavernlens is a thin local CLI mirroring the Gno checker
// package (p/tavernlens). It audits a realm source tree and prints
// findings plus a 0-100 score.
//
// Usage:
//
//	tavernlens check <path>   audit all .gno files under <path> (local only)
//	tavernlens audit <source> [--remote <rpc-url>]
//	                          full audit report: findings, functions at
//	                          risk, dependencies, summary. <source> is a
//	                          local directory or an on-chain realm/package
//	                          path (gno.land/r/... or gno.land/p/...),
//	                          fetched via the Onyx RPC by default.
//	tavernlens diff <old> <new> [--remote <rpc-url>]
//	                          version-diff between two realm versions
//	                          (local dirs or on-chain paths): functions
//	                          added/removed/changed, imports added/removed,
//	                          findings fixed/new/persistent, score delta.
//
// Rule-set version: v0.1.0 (must match p/tavernlens RuleSetVersion).
// On-chain fetch uses the ABCI vm/qfile query against the testnet RPC:
// qfile <pkgpath> lists files, qfile <pkgpath>/<file> returns contents.
// The RPC drops connections often; fetch retries each query 3 times.
package main

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"
)

const ruleSetVersion = "v0.1.0"

// defaultRemote is the Onyx testnet RPC used when an on-chain path is
// audited without an explicit --remote flag.
const defaultRemote = "https://rpc.onyx.testnets.gno.land:443"

type finding struct {
	id       string
	severity string
	detail   string
	file     string
}

// findingKey identifies a finding independent of file layout, so diffs
// can tell fixed / new / persistent findings apart.
func (f finding) key() string { return f.id + "|" + f.file }

func checkSource(src string) []finding {
	var out []finding
	if strings.Contains(src, "OriginSend(") {
		out = append(out, finding{"TL-001", "High", "OriginSend moves funds to the transaction origin", ""})
	}
	if strings.Contains(src, "IsUser()") {
		out = append(out, finding{"TL-002", "Medium", "IsUser() used for authorization; use the realm handle instead", ""})
	}
	if strings.Contains(src, `"gno.land/r/`) {
		out = append(out, finding{"TL-003", "Medium", "pure package imports a realm path (gno.land/r/...)", ""})
	}
	return out
}

func score(fs []finding) int {
	s := 100
	for _, f := range fs {
		switch f.severity {
		case "High":
			s -= 40
		case "Medium":
			s -= 20
		case "Low":
			s -= 5
		}
	}
	if s < 0 {
		s = 0
	}
	return s
}

func runCheck(root string) int {
	var all []finding
	err := filepath.Walk(root, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if info.IsDir() || !strings.HasSuffix(path, ".gno") || strings.HasSuffix(path, "_test.gno") {
			return nil
		}
		b, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		for _, f := range checkSource(string(b)) {
			f.file = path
			all = append(all, f)
		}
		return nil
	})
	if err != nil {
		fmt.Fprintf(os.Stderr, "tavernlens: %v\n", err)
		return 2
	}
	fmt.Printf("TavernLens %s — %s\n", ruleSetVersion, root)
	if len(all) == 0 {
		fmt.Println("No findings. Score: 100/100")
		return 0
	}
	for _, f := range all {
		fmt.Printf("[%s] %s %s\n  %s\n", f.severity, f.id, f.file, f.detail)
	}
	fmt.Printf("Findings: %d. Score: %d/100\n", len(all), score(all))
	return 1
}

// ---------------------------------------------------------------------------
// audit / diff shared model
// ---------------------------------------------------------------------------

// srcFile is one audited source file. name is the display path
// (local path, or pkgpath/file for on-chain sources).
type srcFile struct {
	name    string
	content string
}

// funcInfo is one parsed function declaration.
type funcInfo struct {
	name      string
	exported  bool
	signature string // "Name(params) returns", whitespace-collapsed
	file      string
	findings  []finding
}

// auditReport is the full deterministic result of auditing one source.
type auditReport struct {
	source     string
	files      []srcFile
	findings   []finding
	functions  []funcInfo
	imports    []string
	scoreValue int
}

func isTestFile(name string) bool { return strings.HasSuffix(name, "_test.gno") }

var (
	// func <name>(  — optional receiver in parens before the name.
	funcHeadRe = regexp.MustCompile(`(?m)^func\s+(?:\([^)]*\)\s+)?([A-Za-z_][A-Za-z0-9_]*)\s*\(`)
	importRe   = regexp.MustCompile(`"([^"]+)"`)
)

// parseFunctions splits src into function declarations. A function body
// runs from its opening brace to the matching close brace; the signature
// is the declaration text before the brace, whitespace-collapsed.
// Only top-level `func` lines at column 0 are considered.
func parseFunctions(file, src string) []funcInfo {
	var out []funcInfo
	locs := funcHeadRe.FindAllStringIndex(src, -1)
	for i, loc := range locs {
		end := len(src)
		if i+1 < len(locs) {
			end = locs[i+1][0]
		}
		chunk := src[loc[0]:end]
		name := funcHeadRe.FindStringSubmatch(chunk)[1]
		brace := strings.Index(chunk, "{")
		if brace < 0 {
			continue
		}
		sig := strings.Join(strings.Fields(chunk[len("func "):brace]), " ")
		sig = strings.TrimPrefix(sig, " ")
		// Body: brace-matched region starting at the first "{".
		depth := 0
		bodyEnd := len(chunk)
		for j := brace; j < len(chunk); j++ {
			switch chunk[j] {
			case '{':
				depth++
			case '}':
				depth--
				if depth == 0 {
					bodyEnd = j + 1
				}
			}
			if depth == 0 && j > brace {
				break
			}
		}
		body := chunk[brace:bodyEnd]
		var fs []finding
		for _, f := range checkSource(body) {
			f.file = file
			fs = append(fs, f)
		}
		out = append(out, funcInfo{
			name:      name,
			exported:  name[0] >= 'A' && name[0] <= 'Z',
			signature: sig,
			file:      file,
			findings:  fs,
		})
	}
	return out
}

// parseImports extracts import paths from src: only quoted strings
// inside import declarations (`import "x"` or `import ( "x" ... )`).
// String literals elsewhere in the code are not imports.
func parseImports(src string) []string {
	seen := map[string]bool{}
	var out []string
	add := func(p string) {
		if p == "" || seen[p] {
			return
		}
		seen[p] = true
		out = append(out, p)
	}
	inBlock := false
	for _, line := range strings.Split(src, "\n") {
		trim := strings.TrimSpace(line)
		if inBlock {
			if strings.HasPrefix(trim, ")") {
				inBlock = false
			}
			for _, m := range importRe.FindAllStringSubmatch(line, -1) {
				add(m[1])
			}
			continue
		}
		if strings.HasPrefix(trim, "import (") {
			inBlock = true
			for _, m := range importRe.FindAllStringSubmatch(line, -1) {
				add(m[1])
			}
			continue
		}
		if strings.HasPrefix(trim, "import ") {
			for _, m := range importRe.FindAllStringSubmatch(line, -1) {
				add(m[1])
			}
		}
	}
	sort.Strings(out)
	return out
}

// buildReport runs every analysis step over files and returns the report.
// Findings come from non-test files only, mirroring `check`.
func buildReport(source string, files []srcFile) auditReport {
	r := auditReport{source: source, files: files}
	importSeen := map[string]bool{}
	for _, f := range files {
		if isTestFile(f.name) {
			continue
		}
		for _, fd := range checkSource(f.content) {
			fd.file = f.name
			r.findings = append(r.findings, fd)
		}
		for _, fn := range parseFunctions(f.name, f.content) {
			r.functions = append(r.functions, fn)
		}
		for _, imp := range parseImports(f.content) {
			if !importSeen[imp] {
				importSeen[imp] = true
				r.imports = append(r.imports, imp)
			}
		}
	}
	sort.Strings(r.imports)
	sort.Slice(r.findings, func(i, j int) bool {
		if r.findings[i].file != r.findings[j].file {
			return r.findings[i].file < r.findings[j].file
		}
		return r.findings[i].id < r.findings[j].id
	})
	r.scoreValue = score(r.findings)
	return r
}

// loadLocal reads all .gno files under root (recursively). Test files are
// kept in the file list but excluded from findings/functions by
// buildReport, exactly like `check` excludes them.
func loadLocal(root string) ([]srcFile, error) {
	var files []srcFile
	err := filepath.Walk(root, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if info.IsDir() || !strings.HasSuffix(path, ".gno") {
			return nil
		}
		b, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		files = append(files, srcFile{name: path, content: string(b)})
		return nil
	})
	if err != nil {
		return nil, err
	}
	sort.Slice(files, func(i, j int) bool { return files[i].name < files[j].name })
	return files, nil
}

// ---------------------------------------------------------------------------
// on-chain fetch (ABCI vm/qfile)
// ---------------------------------------------------------------------------

type abciQueryResponse struct {
	Result struct {
		Response struct {
			ResponseBase struct {
				Error interface{} `json:"Error"`
				Data  string      `json:"Data"`
				Log   string      `json:"Log"`
			} `json:"ResponseBase"`
		} `json:"response"`
	} `json:"result"`
}

// qfile queries vm/qfile with data and returns the decoded payload.
// The RPC drops connections often; each query is retried 3 times.
func qfile(rpc, data string) (string, error) {
	hexData := "0x"
	for _, b := range []byte(data) {
		hexData += fmt.Sprintf("%02x", b)
	}
	u := rpc + "/abci_query?path=vm/qfile&data=" + url.QueryEscape(hexData) + "&prove=false"
	var lastErr error
	for attempt := 1; attempt <= 3; attempt++ {
		resp, err := http.Get(u)
		if err != nil {
			lastErr = err
			time.Sleep(2 * time.Second)
			continue
		}
		body, err := io.ReadAll(resp.Body)
		resp.Body.Close()
		if err != nil {
			lastErr = err
			time.Sleep(2 * time.Second)
			continue
		}
		var qr abciQueryResponse
		if err := json.Unmarshal(body, &qr); err != nil {
			lastErr = fmt.Errorf("bad abci response: %w", err)
			time.Sleep(2 * time.Second)
			continue
		}
		base := qr.Result.Response.ResponseBase
		if base.Error != nil {
			return "", fmt.Errorf("vm/qfile %q: %v (log: %s)", data, base.Error, base.Log)
		}
		if base.Data == "" {
			return "", nil
		}
		raw, err := base64.StdEncoding.DecodeString(base.Data)
		if err != nil {
			return "", fmt.Errorf("vm/qfile %q: bad base64 data: %w", data, err)
		}
		return string(raw), nil
	}
	return "", fmt.Errorf("vm/qfile %q: %w", data, lastErr)
}

// fetchRemote lists the files of an on-chain package/realm and fetches
// every .gno file (test files are skipped: they carry no audit signal).
func fetchRemote(rpc, pkgpath string) ([]srcFile, error) {
	list, err := qfile(rpc, pkgpath)
	if err != nil {
		return nil, err
	}
	var files []srcFile
	for _, name := range strings.Split(strings.TrimSpace(list), "\n") {
		name = strings.TrimSpace(name)
		if name == "" || !strings.HasSuffix(name, ".gno") || isTestFile(name) {
			continue
		}
		content, err := qfile(rpc, pkgpath+"/"+name)
		if err != nil {
			return nil, err
		}
		files = append(files, srcFile{name: pkgpath + "/" + name, content: content})
	}
	if len(files) == 0 {
		return nil, fmt.Errorf("no .gno files found in %s", pkgpath)
	}
	return files, nil
}

func isOnChainPath(s string) bool {
	return strings.HasPrefix(s, "gno.land/r/") || strings.HasPrefix(s, "gno.land/p/")
}

// loadSource resolves a source argument to files: a local directory, or
// an on-chain path fetched via the RPC.
func loadSource(source, remote string) ([]srcFile, error) {
	if isOnChainPath(source) {
		return fetchRemote(remote, source)
	}
	return loadLocal(source)
}

// ---------------------------------------------------------------------------
// audit command
// ---------------------------------------------------------------------------

func countSeverity(fs []finding, sev string) int {
	n := 0
	for _, f := range fs {
		if f.severity == sev {
			n++
		}
	}
	return n
}

func runAudit(source, remote string) int {
	files, err := loadSource(source, remote)
	if err != nil {
		fmt.Fprintf(os.Stderr, "tavernlens: %v\n", err)
		return 2
	}
	r := buildReport(source, files)
	origin := "local " + source
	if isOnChainPath(source) {
		origin = "on-chain " + source + " (via " + remote + ")"
	}
	fmt.Printf("TavernLens %s — audit %s\n", ruleSetVersion, origin)
	fmt.Printf("Files: %d (.gno)\n", len(files))

	fmt.Println("Findings:")
	if len(r.findings) == 0 {
		fmt.Println("  none")
	} else {
		for _, f := range r.findings {
			fmt.Printf("  [%s] %s %s\n    %s\n", f.severity, f.id, f.file, f.detail)
		}
	}

	var risky []funcInfo
	var exported []string
	for _, fn := range r.functions {
		if len(fn.findings) > 0 {
			risky = append(risky, fn)
		}
		if fn.exported {
			exported = append(exported, fn.name+"()")
		}
	}
	sort.Strings(exported)
	fmt.Printf("Functions at risk: %d\n", len(risky))
	for _, fn := range risky {
		ids := make([]string, 0, len(fn.findings))
		for _, f := range fn.findings {
			ids = append(ids, f.id)
		}
		fmt.Printf("  %s() — %s — %s\n", fn.name, fn.file, strings.Join(ids, ", "))
	}
	fmt.Printf("API (exported functions): %d — %s\n", len(exported), strings.Join(exported, ", "))
	fmt.Printf("Dependencies: %d — %s\n", len(r.imports), strings.Join(r.imports, ", "))
	fmt.Printf("Summary: %d files, %d functions (%d exported), %d findings "+
		"(High %d, Medium %d, Low %d). Score: %d/100\n",
		len(files), len(r.functions), len(exported), len(r.findings),
		countSeverity(r.findings, "High"), countSeverity(r.findings, "Medium"),
		countSeverity(r.findings, "Low"), r.scoreValue)
	if len(r.findings) > 0 {
		return 1
	}
	return 0
}

// ---------------------------------------------------------------------------
// diff command
// ---------------------------------------------------------------------------

type diffResult struct {
	funcAdded   []string
	funcRemoved []string
	funcChanged []string // "Name: oldSig -> newSig"
	impAdded    []string
	impRemoved  []string
	fixed       []finding
	newFindings []finding
	persistent  []finding
	scoreOld    int
	scoreNew    int
}

func diffReports(oldR, newR auditReport) diffResult {
	d := diffResult{scoreOld: oldR.scoreValue, scoreNew: newR.scoreValue}

	oldFns := map[string]funcInfo{}
	for _, fn := range oldR.functions {
		oldFns[fn.name] = fn
	}
	newFns := map[string]funcInfo{}
	for _, fn := range newR.functions {
		newFns[fn.name] = fn
	}
	for name, fn := range newFns {
		if _, ok := oldFns[name]; !ok {
			d.funcAdded = append(d.funcAdded, name+"()")
		} else if oldFns[name].signature != fn.signature {
			d.funcChanged = append(d.funcChanged, name+": "+oldFns[name].signature+" -> "+fn.signature)
		}
	}
	for name := range oldFns {
		if _, ok := newFns[name]; !ok {
			d.funcRemoved = append(d.funcRemoved, name+"()")
		}
	}
	sort.Strings(d.funcAdded)
	sort.Strings(d.funcRemoved)
	sort.Strings(d.funcChanged)

	oldImps := map[string]bool{}
	for _, imp := range oldR.imports {
		oldImps[imp] = true
	}
	newImps := map[string]bool{}
	for _, imp := range newR.imports {
		newImps[imp] = true
	}
	for imp := range newImps {
		if !oldImps[imp] {
			d.impAdded = append(d.impAdded, imp)
		}
	}
	for imp := range oldImps {
		if !newImps[imp] {
			d.impRemoved = append(d.impRemoved, imp)
		}
	}
	sort.Strings(d.impAdded)
	sort.Strings(d.impRemoved)

	// Findings are compared by rule id only: file paths differ between
	// two version directories, but a rule firing is the same signal.
	oldKeys := map[string]finding{}
	for _, f := range oldR.findings {
		oldKeys[f.id] = f
	}
	newKeys := map[string]finding{}
	for _, f := range newR.findings {
		newKeys[f.id] = f
	}
	for id, f := range newKeys {
		if _, ok := oldKeys[id]; !ok {
			d.newFindings = append(d.newFindings, f)
		} else {
			d.persistent = append(d.persistent, f)
		}
	}
	for id, f := range oldKeys {
		if _, ok := newKeys[id]; !ok {
			d.fixed = append(d.fixed, f)
		}
	}
	sort.Slice(d.fixed, func(i, j int) bool { return d.fixed[i].id < d.fixed[j].id })
	sort.Slice(d.newFindings, func(i, j int) bool { return d.newFindings[i].id < d.newFindings[j].id })
	sort.Slice(d.persistent, func(i, j int) bool { return d.persistent[i].id < d.persistent[j].id })
	return d
}

func runDiff(oldSrc, newSrc, remote string) int {
	oldFiles, err := loadSource(oldSrc, remote)
	if err != nil {
		fmt.Fprintf(os.Stderr, "tavernlens: %v\n", err)
		return 2
	}
	newFiles, err := loadSource(newSrc, remote)
	if err != nil {
		fmt.Fprintf(os.Stderr, "tavernlens: %v\n", err)
		return 2
	}
	oldR := buildReport(oldSrc, oldFiles)
	newR := buildReport(newSrc, newFiles)
	d := diffReports(oldR, newR)

	fmt.Printf("TavernLens %s — diff %s -> %s\n", ruleSetVersion, oldSrc, newSrc)
	fmt.Printf("Functions added (%d): %s\n", len(d.funcAdded), strings.Join(d.funcAdded, ", "))
	fmt.Printf("Functions removed (%d): %s\n", len(d.funcRemoved), strings.Join(d.funcRemoved, ", "))
	fmt.Printf("Functions changed (%d):\n", len(d.funcChanged))
	for _, c := range d.funcChanged {
		fmt.Printf("  %s\n", c)
	}
	fmt.Printf("Imports added (%d): %s\n", len(d.impAdded), strings.Join(d.impAdded, ", "))
	fmt.Printf("Imports removed (%d): %s\n", len(d.impRemoved), strings.Join(d.impRemoved, ", "))
	fmt.Printf("Findings fixed (%d):\n", len(d.fixed))
	for _, f := range d.fixed {
		fmt.Printf("  [%s] %s\n", f.severity, f.id)
	}
	fmt.Printf("Findings new (%d):\n", len(d.newFindings))
	for _, f := range d.newFindings {
		fmt.Printf("  [%s] %s\n", f.severity, f.id)
	}
	fmt.Printf("Findings persistent (%d):\n", len(d.persistent))
	for _, f := range d.persistent {
		fmt.Printf("  [%s] %s (regression candidate: still present in new version)\n", f.severity, f.id)
	}
	fmt.Printf("Score: %d/100 -> %d/100\n", d.scoreOld, d.scoreNew)
	if len(d.newFindings) > 0 {
		return 1
	}
	return 0
}

// ---------------------------------------------------------------------------
// entrypoint
// ---------------------------------------------------------------------------

func usage() {
	fmt.Fprintf(os.Stderr, "usage:\n")
	fmt.Fprintf(os.Stderr, "  tavernlens check <path>\n")
	fmt.Fprintf(os.Stderr, "  tavernlens audit <source> [--remote <rpc-url>]\n")
	fmt.Fprintf(os.Stderr, "  tavernlens diff <old> <new> [--remote <rpc-url>]\n")
}

// parseRemote extracts an optional "--remote <url>" tail from args and
// returns the remaining args plus the remote URL (default defaultRemote).
func parseRemote(args []string) ([]string, string) {
	remote := defaultRemote
	var rest []string
	for i := 0; i < len(args); i++ {
		if args[i] == "--remote" && i+1 < len(args) {
			remote = args[i+1]
			i++
			continue
		}
		rest = append(rest, args[i])
	}
	return rest, remote
}

func main() {
	args := os.Args[1:]
	if len(args) < 1 {
		usage()
		os.Exit(2)
	}
	switch args[0] {
	case "check":
		if len(args) != 2 {
			usage()
			os.Exit(2)
		}
		os.Exit(runCheck(args[1]))
	case "audit":
		rest, remote := parseRemote(args[1:])
		if len(rest) != 1 {
			usage()
			os.Exit(2)
		}
		os.Exit(runAudit(rest[0], remote))
	case "diff":
		rest, remote := parseRemote(args[1:])
		if len(rest) != 2 {
			usage()
			os.Exit(2)
		}
		os.Exit(runDiff(rest[0], rest[1], remote))
	default:
		usage()
		os.Exit(2)
	}
}
