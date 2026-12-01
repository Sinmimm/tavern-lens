// Command tavernlens is a thin local CLI mirroring the Gno checker
// package (p/tavernlens). It audits a local realm source tree and prints
// findings plus a 0-100 score.
//
// Usage:
//
//	tavernlens check <path>   audit all .gno files under <path>
//
// Rule-set version: v0.1.0 (must match p/tavernlens RuleSetVersion).
// On-chain fetch (audit <realm-path> via the Onyx RPC) lands in run 2.
package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

const ruleSetVersion = "v0.1.0"

type finding struct {
	id       string
	severity string
	detail   string
	file     string
}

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

func main() {
	if len(os.Args) != 3 || os.Args[1] != "check" {
		fmt.Fprintf(os.Stderr, "usage: tavernlens check <path>\n")
		os.Exit(2)
	}
	os.Exit(runCheck(os.Args[2]))
}
