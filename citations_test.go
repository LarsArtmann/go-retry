package retry_test

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// citationDocs lists the prose documents whose `file` (`Symbol`) citations
// must resolve. Point-in-time records (docs/status, docs/planning,
// docs/drafts) are deliberately absent: they describe the tree as it was.
var citationDocs = []string{
	"AGENTS.md",
	"CHANGELOG.md",
	"CONTRIBUTING.md",
	"FEATURES.md",
	"README.md",
	"ROADMAP.md",
	"docs/DOMAIN_LANGUAGE.md",
	"docs/engineering-notes.md",
}

var (
	// citationParenRe matches the prescribed form, `file.go` (`Symbol`,
	// `Other`); the parenthetical may wrap across lines and nest once.
	citationParenRe = regexp.MustCompile("`([A-Za-z0-9_./-]+\\.(?:go|md|sh|toml|yml|yaml))`\\s*\\(([^()]*(?:\\([^()]*\\)[^()]*)*)\\)")
	// citationAdjacentRe matches the glossary's shorter form: `file.go`
	// directly followed by one backticked identifier.
	citationAdjacentRe = regexp.MustCompile("`([A-Za-z0-9_./-]+\\.(?:go|sh|toml|yml|yaml))`\\s+`([A-Za-z_][A-Za-z0-9_]*)`")
	// citationLinkRe matches the README's form: a backticked symbol that
	// links to its file, [`Symbol`](file.go).
	citationLinkRe = regexp.MustCompile("\\[`([A-Za-z_][A-Za-z0-9_]*)`\\]\\(([A-Za-z0-9_./-]+\\.go)\\)")
	// citationTokenRe matches one backticked token inside a parenthetical.
	citationTokenRe = regexp.MustCompile("`([A-Za-z_][A-Za-z0-9_.]*)`")
)

// TestFileCitationsResolve fails when a living doc cites `file` (`Symbol`)
// and the file does not exist or, for a Go file of this package, does not
// declare the symbol. The 2026-12-12 file split moved about sixty
// declarations and left roughly fifty citations naming the old files; the
// docs-gates citations check reads the glossary only, so nothing noticed.
// A stale citation still names a real file, which is what lets it survive a
// review: the reader lands in a file without the symbol.
func TestFileCitationsResolve(t *testing.T) {
	t.Parallel()

	declared := map[string]map[string]bool{}
	total := 0

	for _, doc := range citationDocs {
		data, err := os.ReadFile(doc)
		if err != nil {
			t.Fatalf("read %s: %v", doc, err)
		}

		text := string(data)

		for _, group := range citationParenRe.FindAllStringSubmatch(text, -1) {
			for _, symbol := range citationSymbols(group[2]) {
				total++

				if problem := checkCitation(declared, group[1], symbol); problem != "" {
					t.Errorf("%s: %s (citation `%s` (`%s`))", doc, problem, group[1], symbol)
				}
			}
		}

		for _, group := range citationAdjacentRe.FindAllStringSubmatch(text, -1) {
			total++

			if problem := checkCitation(declared, group[1], group[2]); problem != "" {
				t.Errorf("%s: %s (citation `%s` `%s`)", doc, problem, group[1], group[2])
			}
		}

		for _, group := range citationLinkRe.FindAllStringSubmatch(text, -1) {
			total++

			if problem := checkCitation(declared, group[2], group[1]); problem != "" {
				t.Errorf("%s: %s (citation [`%s`](%s))", doc, problem, group[1], group[2])
			}
		}
	}

	if total == 0 {
		t.Fatal("no file citation found in any living doc — the citation forms changed; re-anchor the patterns")
	}
}

// citationSymbols extracts the identifier-like backticked tokens of a
// citation's parenthetical; prose and quoted section titles yield none.
func citationSymbols(parenthetical string) []string {
	var symbols []string

	for _, token := range citationTokenRe.FindAllStringSubmatch(parenthetical, -1) {
		name := strings.TrimRight(token[1], "()")
		if open := strings.IndexByte(name, '['); open > 0 {
			name = name[:open]
		}

		if name != "" && !strings.ContainsAny(name, ".") {
			symbols = append(symbols, name)
		}
	}

	return symbols
}

// checkCitation returns an empty string when the cited file exists and, for
// a Go file, declares the symbol; otherwise it names the problem.
func checkCitation(declared map[string]map[string]bool, file, symbol string) string {
	data, err := os.ReadFile(file)
	if err != nil {
		return "cites a file that does not exist"
	}

	if filepath.Ext(file) != ".go" {
		return ""
	}

	names, known := declared[file]
	if !known {
		names = declaredNames(data)
		declared[file] = names
	}

	if !names[symbol] {
		return "does not declare " + symbol
	}

	return ""
}

// declaredNames collects every name a Go file declares at package level plus
// struct fields and interface methods, which the docs cite as
// `file` (`Field`).
func declaredNames(data []byte) map[string]bool {
	file, err := parser.ParseFile(token.NewFileSet(), "", data, 0)
	if err != nil {
		return nil
	}

	names := map[string]bool{}

	ast.Inspect(file, func(node ast.Node) bool {
		switch d := node.(type) {
		case *ast.FuncDecl:
			names[d.Name.Name] = true
		case *ast.TypeSpec:
			names[d.Name.Name] = true
		case *ast.ValueSpec:
			for _, id := range d.Names {
				names[id.Name] = true
			}
		case *ast.Field:
			for _, id := range d.Names {
				names[id.Name] = true
			}
		}

		return true
	})

	return names
}
