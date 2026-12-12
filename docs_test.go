package retry_test

import (
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"testing"
)

// The docs gates below exist because the 2026-09-17 rendering catastrophe
// shipped three strikethrough bug classes and two unannotated archive items
// with no gate reading the documentation. Like TestModuleGoDirectiveStaysPinned,
// they turn documented conventions into enforced invariants: the rendering
// rules live in docs/status/README.md, the annotation convention next to them.

type docIssue struct {
	kind string
	file string
	line int
	ctx  string
}

func repoMarkdownFiles(t *testing.T) []string {
	t.Helper()

	var files []string

	err := filepath.WalkDir(".", func(path string, entry os.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}

		if entry.IsDir() {
			if entry.Name() == ".git" || strings.HasPrefix(entry.Name(), ".") {
				if path != "." {
					return filepath.SkipDir
				}

				return nil
			}

			return nil
		}

		if strings.HasSuffix(path, ".md") {
			files = append(files, path)
		}

		return nil
	})
	if err != nil {
		t.Fatalf("walking repo for markdown files: %v", err)
	}

	sort.Strings(files)

	if len(files) == 0 {
		t.Fatalf("no markdown files found; the walk is broken")
	}

	return files
}

// stripInlineCode removes paired code spans so their literal ~~ and ` never
// trip the scanners; an unpaired run is preserved so the cell-balance check
// can see it.
func stripInlineCode(line string) string {
	var out strings.Builder

	i := 0
	for i < len(line) {
		if line[i] != '`' {
			out.WriteByte(line[i])
			i++

			continue
		}

		runEnd := i
		for runEnd < len(line) && line[runEnd] == '`' {
			runEnd++
		}

		run := line[i:runEnd]
		if closeIdx := strings.Index(line[runEnd:], run); closeIdx >= 0 {
			out.WriteByte(0)

			i = runEnd + closeIdx + len(run)
		} else {
			out.WriteString(run)

			i = runEnd
		}
	}

	return out.String()
}

func splitTableCells(line string) []string {
	trimmed := strings.TrimSpace(line)
	trimmed = strings.TrimPrefix(trimmed, "|")
	trimmed = strings.TrimSuffix(trimmed, "|")

	var cells []string

	var cell strings.Builder

	for i := 0; i < len(trimmed); i++ {
		if trimmed[i] == '\\' && i+1 < len(trimmed) && trimmed[i+1] == '|' {
			cell.WriteString(`\|`)

			i++

			continue
		}

		if trimmed[i] == '|' {
			cells = append(cells, cell.String())
			cell.Reset()

			continue
		}

		cell.WriteByte(trimmed[i])
	}

	return append(cells, cell.String())
}

var (
	docFenceLine  = regexp.MustCompile("^\\s*(`{3,}|~{3,})")
	docHeaderLine = regexp.MustCompile(`^#{1,6}\s`)
	docHRLine     = regexp.MustCompile(`^\s*(-{3,}|\*{3,}|_{3,})\s*$`)
)

func isTableLine(line string) bool {
	return strings.HasPrefix(strings.TrimSpace(line), "|")
}

func scanSpanText(text string, file string, baseLine int, issues *[]docIssue) {
	lineOffset := func(pos int) int {
		return baseLine + strings.Count(text[:pos], "\n")
	}
	openPos := -1

	for i := 0; i < len(text); {
		if text[i] != '~' {
			i++

			continue
		}

		if i+1 < len(text) && text[i+1] == '~' {
			if openPos < 0 {
				openPos = i
			} else {
				if i > 0 {
					switch text[i-1] {
					case ' ', '\t', '\n':
						*issues = append(*issues, docIssue{
							kind: "space-before-closer (strike renders literally; glue the closer to the last struck character)",
							file: file,
							line: lineOffset(openPos),
							ctx:  clip(text[max(0, i-40) : i+12]),
						})
					}
				}

				openPos = -1
			}

			i += 2

			continue
		}

		if openPos >= 0 {
			*issues = append(*issues, docIssue{
				kind: "lone-tilde-in-span (kills the pairing; write ≈ instead)",
				file: file,
				line: lineOffset(i),
				ctx:  clip(text[max(0, i-40) : i+12]),
			})
		}

		i++
	}

	if openPos >= 0 {
		*issues = append(*issues, docIssue{
			kind: "unclosed-span (swallows following text into the strike)",
			file: file,
			line: lineOffset(openPos),
			ctx:  clip(text[openPos:min(len(text), openPos+60)]),
		})
	}
}

func clip(raw string) string {
	compact := strings.ReplaceAll(raw, "\n", " ")

	compact = strings.Join(strings.Fields(compact), " ")
	if len(compact) > 70 {
		return compact[:70] + "…"
	}

	return compact
}

func scanMarkdownFile(path string, lines []string) []docIssue {
	var issues []docIssue

	i := 0
	for i < len(lines) {
		line := lines[i]
		if match := docFenceLine.FindStringSubmatch(line); match != nil {
			fence := match[1][:3]

			i++
			for i < len(lines) && !strings.HasPrefix(strings.TrimSpace(lines[i]), fence) {
				i++
			}

			i++

			continue
		}

		if isTableLine(line) {
			for _, cell := range splitTableCells(line) {
				clean := stripInlineCode(cell)
				if strings.ContainsRune(clean, '`') {
					issues = append(issues, docIssue{
						kind: "unclosed-code-span-in-cell (backticks pair per table cell)",
						file: path,
						line: i + 1,
						ctx:  clip(cell),
					})
				}

				scanSpanText(clean, path, i+1, &issues)
			}

			i++

			continue
		}

		if strings.TrimSpace(line) == "" || docHeaderLine.MatchString(strings.TrimLeft(line, " ")) ||
			docHRLine.MatchString(line) {
			i++

			continue
		}

		paraStart := i

		var para []string
		for i < len(lines) && strings.TrimSpace(lines[i]) != "" &&
			!docFenceLine.MatchString(lines[i]) && !isTableLine(lines[i]) &&
			!docHeaderLine.MatchString(strings.TrimLeft(lines[i], " ")) {
			para = append(para, stripInlineCode(lines[i]))
			i++
		}

		scanSpanText(strings.Join(para, "\n"), path, paraStart+1, &issues)
	}

	return issues
}

func TestMarkdownStrikethroughSpansRender(t *testing.T) {
	t.Parallel()

	issues := make([]docIssue, 0, 8)

	for _, path := range repoMarkdownFiles(t) {
		raw, err := os.ReadFile(path)
		if err != nil {
			t.Fatalf("reading %s: %v", path, err)
		}

		issues = append(issues, scanMarkdownFile(path, strings.Split(string(raw), "\n"))...)
	}

	for _, issue := range issues {
		t.Errorf("%s:%d: %s: %q", issue.file, issue.line, issue.kind, issue.ctx)
	}

	if len(issues) == 0 {
		t.Log("all markdown strikethrough spans are renderable")
	}
}

func TestMarkdownTableCellsCloseCodeSpans(t *testing.T) {
	t.Parallel()

	var issues []docIssue

	for _, path := range repoMarkdownFiles(t) {
		raw, err := os.ReadFile(path)
		if err != nil {
			t.Fatalf("reading %s: %v", path, err)
		}

		for idx, line := range strings.Split(string(raw), "\n") {
			if !isTableLine(line) {
				continue
			}

			for _, cell := range splitTableCells(line) {
				if clean := stripInlineCode(cell); strings.ContainsRune(clean, '`') {
					issues = append(issues, docIssue{
						kind: "unclosed-code-span-in-cell",
						file: path,
						line: idx + 1,
						ctx:  clip(cell),
					})
				}
			}
		}
	}

	for _, issue := range issues {
		t.Errorf("%s:%d: %s: %q", issue.file, issue.line, issue.kind, issue.ctx)
	}
}
