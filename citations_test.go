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

const citationFile = "`([A-Za-z0-9_./-]+\\.(?:go|md|sh|toml|yml|yaml))`"

var (
	// citationParenRe matches the prescribed form, `file.go` (`Symbol`,
	// `Other`); the parenthetical may wrap across lines and nest once.
	citationParenRe = regexp.MustCompile(citationFile + "\\s*\\(([^()]*(?:\\([^()]*\\)[^()]*)*)\\)")
	// citationAdjacentRe matches the glossary's shorter form: `file.go`
	// directly followed by one backticked identifier.
	citationAdjacentRe = regexp.MustCompile(citationFile + "\\s+`([A-Za-z_][A-Za-z0-9_]*)`")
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

		checked, problems := scanCitations(declared, string(data))
		total += checked

		for _, problem := range problems {
			t.Errorf("%s: %s", doc, problem)
		}
	}

	if total == 0 {
		t.Fatal("no file citation found in any living doc — the citation forms changed; re-anchor the patterns")
	}
}

// scanCitations checks every citation form in one document and returns the
// number of citations checked plus one line per stale citation.
func scanCitations(declared map[string]map[string]bool, text string) (int, []string) {
	var (
		checked  int
		problems []string
	)

	record := func(file, symbol, form string) {
		checked++

		if problem := checkCitation(declared, file, symbol); problem != "" {
			problems = append(problems, problem+" (citation "+form+")")
		}
	}

	for _, group := range citationParenRe.FindAllStringSubmatch(text, -1) {
		for _, symbol := range citationSymbols(group[2]) {
			record(group[1], symbol, "`"+group[1]+"` (`"+symbol+"`)")
		}
	}

	for _, group := range citationAdjacentRe.FindAllStringSubmatch(text, -1) {
		record(group[1], group[2], "`"+group[1]+"` `"+group[2]+"`")
	}

	for _, group := range citationLinkRe.FindAllStringSubmatch(text, -1) {
		record(group[2], group[1], "[`"+group[1]+"`]("+group[2]+")")
	}

	return checked, problems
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
		switch decl := node.(type) {
		case *ast.FuncDecl:
			names[decl.Name.Name] = true
		case *ast.TypeSpec:
			names[decl.Name.Name] = true
		case *ast.ValueSpec:
			for _, name := range decl.Names {
				names[name.Name] = true
			}
		case *ast.Field:
			for _, name := range decl.Names {
				names[name.Name] = true
			}
		}

		return true
	})

	return names
}
