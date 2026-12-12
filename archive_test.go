package retry_test

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"unicode"
)

var (
	archivedSection = regexp.MustCompile(`^##\s+([a-z])\)`)
	numberedItem    = regexp.MustCompile(`^\s{0,3}\d+\.\s`)
)

func isVerdictSection(letter string) bool {
	return letter == "b" || letter == "c" || letter == "f" || letter == "g"
}

type archivedItem struct {
	file    string
	line    int
	section string
	text    string
}

// collectNumberedItems segments §b/§c/§f/§g numbered list items. An item ends
// at the next item, header, or table; a blank line ends it unless the next
// line is indented (loose-list continuation) or another list element.
func collectNumberedItems(path string, lines []string) []archivedItem {
	var items []archivedItem

	section := ""

	var item *archivedItem

	flush := func() {
		if item != nil && isVerdictSection(section) {
			items = append(items, *item)
		}

		item = nil
	}

	for idx := range lines {
		line := lines[idx]
		if match := archivedSection.FindStringSubmatch(line); match != nil {
			flush()

			section = match[1]

			continue
		}

		if numberedItem.MatchString(line) {
			flush()

			item = &archivedItem{file: path, line: idx + 1, section: section, text: strings.TrimSpace(line)}

			continue
		}

		if item == nil {
			continue
		}

		switch {
		case strings.TrimSpace(line) == "":
			next := ""
			if idx+1 < len(lines) {
				next = lines[idx+1]
			}

			if strings.HasPrefix(next, " ") || strings.HasPrefix(next, "\t") ||
				numberedItem.MatchString(next) || isTableLine(next) {
				item.text += " " + strings.TrimSpace(line)
			} else {
				flush()
			}
		case isTableLine(line) || archivedSection.MatchString(line) || docHeaderLine.MatchString(strings.TrimLeft(line, " ")):
			flush()
		default:
			item.text += " " + strings.TrimSpace(line)
		}
	}

	flush()

	return items
}

var verdictPatterns = []*regexp.Regexp{
	regexp.MustCompile(`(?i)done at`),
	regexp.MustCompile(`(?i)routed to`),
	regexp.MustCompile(`(?i)won['’]t[-\s](?:implement|for\s+now)`),
	regexp.MustCompile(`(?i)not-do`),
	regexp.MustCompile(`(?i)duplicate`),
	regexp.MustCompile(`(?i)\bverified\b`),
	regexp.MustCompile(`(?i)\bresolved\b`),
	regexp.MustCompile(`(?i)\bsuperseded\b`),
	regexp.MustCompile(`(?i)\bdeferred\b`),
	regexp.MustCompile(`(?i)\bdecided\b`),
	regexp.MustCompile(`(?i)\bno-op\b`),
	regexp.MustCompile(`(?i)covered by`),
	regexp.MustCompile(`(?i)nothing to do`),
	regexp.MustCompile(`(?i)correct per convention`),
	regexp.MustCompile(`[.)!?:;*(\x00]\s*→`),
	regexp.MustCompile(`^→`),
	regexp.MustCompile(`(?i)[—–]\s*done\b`),
	regexp.MustCompile(`(?i)[.)]\s+open\s*[—–-]`),
}

func itemCarriesVerdict(text string) bool {
	clean := stripInlineCode(text)
	if strings.Contains(clean, "~~") {
		return true
	}

	normalized := strings.Join(strings.FieldsFunc(clean, unicode.IsSpace), " ")
	for _, pattern := range verdictPatterns {
		if pattern.MatchString(normalized) {
			return true
		}
	}

	return false
}

// checkVerdictTables enforces the column-wise verdict convention: in a gated
// section, every row of a table with a Verdict or Status column must fill it.
func checkVerdictTables(path string, lines []string, section string, issues *[]docIssue) {
	i := 0
	for i < len(lines) {
		if !isTableLine(lines[i]) {
			i++

			continue
		}

		start := i

		var block []string
		for i < len(lines) && isTableLine(lines[i]) {
			block = append(block, lines[i])
			i++
		}

		if !isVerdictSection(section) || len(block) < 3 {
			continue
		}

		header := splitTableCells(block[0])
		verdictIdx := -1

		for cellIdx, cell := range header {
			name := strings.ToLower(strings.TrimSpace(cell))
			if name == "verdict" || name == "status" {
				verdictIdx = cellIdx

				break
			}
		}

		if verdictIdx < 0 {
			continue
		}

		for rowIdx, row := range block[2:] {
			cells := splitTableCells(row)
			if verdictIdx >= len(cells) {
				*issues = append(*issues, docIssue{
					kind: "table-row-missing-verdict-cell",
					file: path,
					line: start + rowIdx + 3,
					ctx:  clip(row),
				})

				continue
			}

			if strings.TrimSpace(stripInlineCode(cells[verdictIdx])) == "" {
				*issues = append(*issues, docIssue{
					kind: "empty-verdict-cell",
					file: path,
					line: start + rowIdx + 3,
					ctx:  clip(row),
				})
			}
		}
	}
}

func TestArchivedReportItemsCarryVerdicts(t *testing.T) {
	t.Parallel()

	entries, err := os.ReadDir("docs/status/archived")
	if err != nil {
		t.Fatalf("reading archive dir: %v", err)
	}

	var issues []docIssue

	itemCount := 0

	for _, entry := range entries {
		name := entry.Name()
		if entry.IsDir() || !strings.HasSuffix(name, ".md") {
			// The one archived .html report is out of scope by design: it
			// carries no strikethrough or list markup to gate (zero <del>
			// spans; its Status column is HTML), and the README index row
			// records it as parse-validated instead.
			continue
		}

		path := filepath.Join("docs", "status", "archived", name)

		raw, err := os.ReadFile(path)
		if err != nil {
			t.Fatalf("reading %s: %v", path, err)
		}

		lines := strings.Split(string(raw), "\n")
		items := collectNumberedItems(path, lines)

		itemCount += len(items)
		for _, item := range items {
			if !itemCarriesVerdict(item.text) {
				issues = append(issues, docIssue{
					kind: "unannotated-item (add done at <hash> / → routed to / **Won't implement — reason**)",
					file: item.file,
					line: item.line,
					ctx:  clip(item.text),
				})
			}
		}

		section := ""
		sectionStart := 0
		flushTables := func(end int) {
			checkVerdictTables(path, lines[sectionStart:end], section, &issues)
		}

		for idx, line := range lines {
			if match := archivedSection.FindStringSubmatch(line); match != nil {
				flushTables(idx)

				section = match[1]
				sectionStart = idx
			}
		}

		flushTables(len(lines))
	}

	for _, issue := range issues {
		t.Errorf("%s:%d: %s: %q", issue.file, issue.line, issue.kind, issue.ctx)
	}

	t.Logf("gated items checked: %d", itemCount)
}

func TestStatusIndexCoversArchive(t *testing.T) {
	t.Parallel()

	raw, err := os.ReadFile(filepath.Join("docs", "status", "README.md"))
	if err != nil {
		t.Fatalf("reading docs/status/README.md: %v", err)
	}

	indexLink := regexp.MustCompile(`\]\((archived/[^)]+)\)`)
	indexed := map[string]bool{}

	for lineIdx, line := range strings.Split(string(raw), "\n") {
		match := indexLink.FindStringSubmatch(line)
		if match == nil {
			continue
		}

		target := match[1]

		indexed[strings.TrimPrefix(target, "archived/")] = true
		if _, statErr := os.Stat(filepath.Join("docs", "status", filepath.FromSlash(target))); statErr != nil {
			t.Errorf("docs/status/README.md:%d: index links to missing file %s", lineIdx+1, target)
		}

		cells := splitTableCells(line)
		if len(cells) >= 3 && strings.TrimSpace(stripInlineCode(cells[2])) == "" {
			t.Errorf("docs/status/README.md:%d: index row has an empty State cell", lineIdx+1)
		}
	}

	entries, err := os.ReadDir(filepath.Join("docs", "status", "archived"))
	if err != nil {
		t.Fatalf("reading archive dir: %v", err)
	}

	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}

		if !indexed[entry.Name()] {
			t.Errorf("archived report %s is not listed in docs/status/README.md", entry.Name())
		}
	}

	if len(indexed) == 0 {
		t.Fatalf("index parse found no rows; the README table shape changed")
	}
}
