package retry_test

import (
	"context"
	"os"
	"os/exec"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

// The disposition guards below turn deliberate repo policy into enforced
// invariants: the 2026-10-08 gate-restoration session proved that decisions
// silently revert when no gate reads them. Like
// TestModuleGoDirectiveStaysPinned, removing a guarded disposition must fail
// a test that names the consequence, not a code review.
//
// The former `.buildflow.yml` dispositions (skip go-mod-update,
// respect_patch_floor, art-dupl emit-suppressed-accepted) were removed with
// the file on 2026-10-27 (owner decision: no repo-level BuildFlow config).
// The pin guards remain; the BuildFlow-side protections are pursued
// upstream — see ROADMAP.md and docs/engineering-notes.md.

// TestTerminalSentinelsStayInterfaceTyped guards the erraudit disposition: all
// three terminal sentinels are declared with the `error` interface type, not
// the concrete `*errorfamily.InfrastructureError`. Retyping any of them to the
// concrete type reintroduces the erraudit finding the 2026-10-08 session
// closed and forces every `errors.Is` caller through the concrete type.
func TestTerminalSentinelsStayInterfaceTyped(t *testing.T) {
	t.Parallel()

	data, err := os.ReadFile("retry.go")
	if err != nil {
		t.Fatalf("read retry.go: %v", err)
	}

	source := string(data)

	for _, sentinel := range []string{"ErrExhausted", "ErrCanceled", "ErrDeadlineExceeded"} {
		pattern := `(?m)^var ` + sentinel + ` error = errorfamily\.NewInfrastructure\(`
		if regexp.MustCompile(pattern).MatchString(source) {
			continue
		}

		t.Errorf(
			"retry.go no longer declares `var %s error = errorfamily.NewInfrastructure(...)`: sentinels must keep the error interface type or the erraudit finding returns; retype deliberately only with a new disposition",
			sentinel,
		)
	}
}

// pinnedGoVersion is the Go directive this module pins and the single source
// for every pin guard: `go.mod` (TestModuleGoDirectiveStaysPinned), the
// go-error-family floor (TestErrorFamilyFloorStaysWithinGoPin) and the living
// docs (TestLivingDocsStateThePinnedGoVersion) all compare against it. A real
// re-pin changes this constant and every doc that states the version in the
// same change.
const pinnedGoVersion = "1.27"

// TestModuleGoDirectiveStaysPinned guards the module's Go directive against
// silent re-pinning by external tooling. The repo deliberately declares the
// relaxed major.minor pin (never a patch pin) and every living doc states that
// version, so a writer bumping go.mod without those docs would otherwise drift
// the two apart unnoticed.
func TestModuleGoDirectiveStaysPinned(t *testing.T) {
	t.Parallel()

	data, err := os.ReadFile("go.mod")
	if err != nil {
		t.Fatalf("read go.mod: %v", err)
	}

	directive := regexp.MustCompile(`(?m)^go (\S+)$`).FindStringSubmatch(string(data))
	if directive == nil {
		t.Fatal("go.mod has no `go` directive line")
	}

	if directive[1] != pinnedGoVersion {
		t.Fatalf(
			"go.mod declares `go %s`, want `go %s`: re-pin intentionally — change pinnedGoVersion and every doc that states the version — never silence this guard",
			directive[1],
			pinnedGoVersion,
		)
	}
}

// pinnedGoVersionClaim is one living doc plus the sentence in it that states
// the Go pin; the claim's first capture group is the stated version.
type pinnedGoVersionClaim struct {
	file  string
	claim *regexp.Regexp
}

// pinnedGoVersionClaims anchors the docs half of the go pin to exact wording,
// because a generic `go (\d+.\d+)` scan cannot tell a current-state claim from
// a dated history note. Historical records (the CHANGELOG, status reports and
// the ROADMAP narratives) legitimately state older versions and are not listed.
var pinnedGoVersionClaims = []pinnedGoVersionClaim{
	{file: "README.md", claim: regexp.MustCompile(`Requires \*\*Go (\S+)\*\* or later`)},
	{
		file:  "CONTRIBUTING.md",
		claim: regexp.MustCompile(`\*\*Go (\S+)\*\* or later \(` + "`go.mod` pins the toolchain"),
	},
	{file: "FEATURES.md", claim: regexp.MustCompile("relaxed `go (\\S+)` that the living docs state")},
	{file: "AGENTS.md", claim: regexp.MustCompile("go directive is pinned at `go (\\S+)`")},
	{file: ".go-structure-linter.yaml", claim: regexp.MustCompile(`pinned at (\d+\.\d+)`)},
	{file: "docs/engineering-notes.md", claim: regexp.MustCompile("The module pins `go (\\S+)` in `go.mod`")},
}

// TestLivingDocsStateThePinnedGoVersion guards the docs half of the go pin.
// TestModuleGoDirectiveStaysPinned guards `go.mod`; until 2026-12-11 nothing
// compared the docs with it, so they stated `go 1.26` for five weeks while
// `go.mod` said `go 1.27`. A claim that states another version is drift, and
// a claim that no longer matches means the guard went blind, so both fail.
func TestLivingDocsStateThePinnedGoVersion(t *testing.T) {
	t.Parallel()

	for _, doc := range pinnedGoVersionClaims {
		t.Run(doc.file, func(t *testing.T) {
			t.Parallel()

			data, err := os.ReadFile(doc.file)
			if err != nil {
				t.Fatalf("read %s: %v", doc.file, err)
			}

			claims := doc.claim.FindAllStringSubmatch(string(data), -1)
			if len(claims) == 0 {
				t.Fatalf(
					"%s no longer matches %q, the sentence that states the Go pin: the guard is blind — re-anchor the claim to the sentence that now states the version",
					doc.file,
					doc.claim.String(),
				)
			}

			for _, claim := range claims {
				if claim[1] != pinnedGoVersion {
					t.Errorf(
						"%s states go %s, want go %s: a re-pin changes go.mod, pinnedGoVersion and every living doc in the same change",
						doc.file,
						claim[1],
						pinnedGoVersion,
					)
				}
			}
		})
	}
}

// TestErrorFamilyFloorStaysWithinGoPin guards the dependency side of the
// go pin: go-error-family must not declare a go directive above
// pinnedGoVersion, because a dependency's floor forces this module's
// directive to rise and breaks every doc that states the pin. If it fires,
// re-pin deliberately (with the full doc sweep) instead of silencing the test.
func TestErrorFamilyFloorStaysWithinGoPin(t *testing.T) {
	t.Parallel()

	pinMajor, pinMinor := goMajorMinor(t, pinnedGoVersion)

	const dep = "github.com/larsartmann/go-error-family"

	output, err := exec.CommandContext(context.Background(), "go", "list", "-m", "-f", "{{.GoVersion}}", dep).Output()
	if err != nil {
		t.Fatalf("go list go-error-family GoVersion: %v", err)
	}

	major, minor := goMajorMinor(t, strings.TrimSpace(string(output)))

	if major != pinMajor || minor > pinMinor {
		t.Fatalf(
			"go-error-family declares go %d.%d, want at most go %s: its floor forces this module's directive to rise; re-pin deliberately and update every doc that states go %s",
			major,
			minor,
			pinnedGoVersion,
			pinnedGoVersion,
		)
	}
}

// goMajorMinor parses the leading major.minor of a go directive value.
func goMajorMinor(t *testing.T, version string) (int, int) {
	t.Helper()

	match := regexp.MustCompile(`^(\d+)\.(\d+)`).FindStringSubmatch(version)
	if match == nil {
		t.Fatalf("unparsable go version %q: want major.minor", version)
	}

	major, err := strconv.Atoi(match[1])
	if err != nil {
		t.Fatalf("parse major of go version %q: %v", version, err)
	}

	minor, err := strconv.Atoi(match[2])
	if err != nil {
		t.Fatalf("parse minor of go version %q: %v", version, err)
	}

	return major, minor
}

// TestLycheeExcludesPrivateNamespace guards the `lychee.toml` disposition:
// private LarsArtmann repositories 404 under unauthenticated link checks, and
// the fleet authenticate-vs-exclude policy is undecided, so the namespace
// stays excluded. Removing the pattern turns every link scan red on this
// repo's own docs.
func TestLycheeExcludesPrivateNamespace(t *testing.T) {
	t.Parallel()

	data, err := os.ReadFile("lychee.toml")
	if err != nil {
		t.Fatalf("read lychee.toml: %v", err)
	}

	config := string(data)

	const pattern = `github\.com/larsartmann`
	if !strings.Contains(config, "(?i)") || !strings.Contains(config, pattern) {
		t.Fatalf(
			"lychee.toml no longer excludes %q case-insensitively: private LarsArtmann repos 404 under unauthenticated lychee checks; remove the exclude only after the fleet authenticate-vs-exclude policy is decided",
			pattern,
		)
	}
}
