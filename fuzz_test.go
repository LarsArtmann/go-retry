package retry_test

import (
	"fmt"
	"math"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	retry "github.com/larsartmann/go-retry"
)

func FuzzComputeDelayNeverPanics(f *testing.F) {
	f.Add(int64(time.Millisecond), int64(time.Second), 2.0, 1)
	f.Add(int64(1), int64(0), 10.0, 38)
	f.Add(int64(math.MaxInt64), int64(math.MaxInt64), 2.0, 1)
	// Seeds distilled from the 2026-08-22 5-minute campaign (104M execs, 0
	// failures): the four input classes the fuzzer found beyond the seeds
	// above — near-MaxInt64 with a fractional multiplier (jitter-saturation
	// path), negative multiplier (NaN via math.Pow), negative initial, and a
	// negative attempt (Rejection path).
	f.Add(int64(math.MaxInt64), int64(math.MaxInt64-179), 0.4, 2)
	f.Add(int64(1000000), int64(1000000000), -140.0, 15)
	f.Add(int64(-24), int64(0), 10.0, 38)
	f.Add(int64(1), int64(0), 10.0, -58)

	f.Fuzz(func(t *testing.T, initialNanos, maxDelayNanos int64, multiplier float64, attempt int) {
		initial := time.Duration(initialNanos)
		maxDelay := time.Duration(maxDelayNanos)

		delay, err := retry.ComputeDelay(initial, maxDelay, multiplier, attempt)
		if attempt < 1 {
			if err == nil {
				t.Fatal("expected invalid attempt error")
			}

			return
		}

		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		if delay < 0 {
			t.Fatalf("delay must never be negative, got %v", delay)
		}
	})
}

// seedConstExpressions maps the non-literal constant expressions used in the
// f.Add calls of FuzzComputeDelayNeverPanics to their values, so the sync
// test below can normalize seeds and corpus files into comparable forms.
// A new seed that introduces a new expression fails the sync test with an
// "unmapped expression" message naming it, so extend this table and add the
// corpus file in the same change.
var seedConstExpressions = map[string]int64{
	"time.Millisecond":  int64(time.Millisecond),
	"time.Second":       int64(time.Second),
	"math.MaxInt64":     math.MaxInt64,
	"math.MaxInt64-179": math.MaxInt64 - 179,
}

func TestFuzzCorpusMirrorsSeeds(t *testing.T) {
	t.Parallel()

	seeds := fuzzSeedsFromSource(t)
	if len(seeds) == 0 {
		t.Fatal("found no f.Add seeds in any *_test.go file: parser broke or seeds were removed")
	}

	corpusDir := filepath.Join("testdata", "fuzz", "FuzzComputeDelayNeverPanics")

	entries, err := os.ReadDir(corpusDir)
	if err != nil {
		t.Fatalf("read corpus dir %s: %v", corpusDir, err)
	}

	corpus := make([]string, 0, len(entries))
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}

		values := fuzzCorpusValues(t, filepath.Join(corpusDir, entry.Name()))
		corpus = append(corpus, values)
	}

	sortedSeeds := slices.Sorted(slices.Values(seeds))
	sortedCorpus := slices.Sorted(slices.Values(corpus))

	for _, seed := range sortedSeeds {
		if _, found := slices.BinarySearch(sortedCorpus, seed); !found {
			t.Errorf("seed %v has no corpus file: create one under %s with the same values", seed, corpusDir)
		}
	}

	for _, file := range sortedCorpus {
		if _, found := slices.BinarySearch(sortedSeeds, file); !found {
			t.Errorf("corpus entry %v matches no f.Add seed: distill it into a seed or remove the file", file)
		}
	}
}

// fuzzSeedsFromSource extracts every f.Add argument list from this package's
// test files and normalizes them into the same canonical form the corpus
// files use, so both sides compare equal. It scans every test file, so the
// fuzz target can live in whichever themed file it belongs to.
func fuzzSeedsFromSource(t *testing.T) []string {
	t.Helper()

	files, err := filepath.Glob("*_test.go")
	if err != nil {
		t.Fatalf("list test files: %v", err)
	}

	if len(files) == 0 {
		t.Fatal("found no *_test.go files: the glob ran from the wrong directory")
	}

	fAdd := regexp.MustCompile(`^\s*f\.Add\((.*)\)\s*$`)

	var seeds []string

	for _, file := range files {
		source, err := os.ReadFile(file)
		if err != nil {
			t.Fatalf("read %s: %v", file, err)
		}

		for line := range strings.SplitSeq(string(source), "\n") {
			match := fAdd.FindStringSubmatch(line)
			if match == nil {
				continue
			}

			parts := strings.Split(match[1], ", ")

			canonical := make([]string, 0, len(parts))
			for _, part := range parts {
				canonical = append(canonical, canonicalFuzzValue(t, part))
			}

			seeds = append(seeds, strings.Join(canonical, ", "))
		}
	}

	return seeds
}

// fuzzCorpusValues reads one `go test fuzz v1` corpus file and returns its
// normalized value tuple.
func fuzzCorpusValues(t *testing.T, path string) string {
	t.Helper()

	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}

	lines := strings.Split(strings.TrimSpace(string(data)), "\n")
	if len(lines) < 2 || lines[0] != "go test fuzz v1" {
		t.Fatalf("%s is not a `go test fuzz v1` corpus file", path)
	}

	values := make([]string, 0, len(lines)-1)
	for _, line := range lines[1:] {
		values = append(values, canonicalFuzzValue(t, line))
	}

	return strings.Join(values, ", ")
}

// canonicalFuzzValue normalizes one typed value (`int64(1)`, `float64(2)`,
// or a constant expression like `int64(time.Millisecond)`) into the minimal
// typed form the corpus files are written in. Untyped literals in the seeds
// (`2.0`, `38`) normalize to the type the fuzz engine infers for them.
func canonicalFuzzValue(t *testing.T, raw string) string {
	t.Helper()

	typed := regexp.MustCompile(`^(int64|int|float64)\((.+)\)$`)

	match := typed.FindStringSubmatch(strings.TrimSpace(raw))
	if match == nil {
		expr := strings.TrimSpace(raw)
		if strings.Contains(expr, ".") {
			return canonicalFloat(t, expr)
		}

		return canonicalInt(t, expr)
	}

	typ, expr := match[1], strings.TrimSpace(match[2])

	if value, known := seedConstExpressions[expr]; known {
		return fmt.Sprintf("%s(%s)", typ, strconv.FormatInt(value, 10))
	}

	switch typ {
	case "float64":
		return canonicalFloat(t, expr)
	case "int":
		return canonicalInt(t, expr)
	default:
		return canonicalInt64(t, expr)
	}
}

func canonicalFloat(t *testing.T, expr string) string {
	t.Helper()

	if value, known := seedConstExpressions[expr]; known {
		return fmt.Sprintf("float64(%s)", strconv.FormatFloat(float64(value), 'g', -1, 64))
	}

	value, err := strconv.ParseFloat(expr, 64)
	if err != nil {
		t.Fatalf("unmapped float expression %q in a fuzz seed: extend seedConstExpressions", expr)
	}

	return fmt.Sprintf("float64(%s)", strconv.FormatFloat(value, 'g', -1, 64))
}

func canonicalInt(t *testing.T, expr string) string {
	t.Helper()

	value, err := strconv.Atoi(expr)
	if err != nil {
		t.Fatalf("unmapped int expression %q in a fuzz seed: extend seedConstExpressions", expr)
	}

	return fmt.Sprintf("int(%s)", strconv.Itoa(value))
}

func canonicalInt64(t *testing.T, expr string) string {
	t.Helper()

	value, err := strconv.ParseInt(expr, 10, 64)
	if err != nil {
		t.Fatalf("unmapped int64 expression %q in a fuzz seed: extend seedConstExpressions", expr)
	}

	return fmt.Sprintf("int64(%s)", strconv.FormatInt(value, 10))
}
