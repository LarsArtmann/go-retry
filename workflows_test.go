package retry_test

import (
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
)

// actionInputAllowlist names every input key each pinned remote action
// accepts, keyed by "action@SHA", so a typo'd `with:` key (the 2026-09-13
// `namee:` class) fails here even though actionlint only validates workflow
// schema, not remote-action inputs. Keying by the exact pinned commit SHA
// closes the rename blind spot: re-pinning an action to a new SHA fails this
// test until the inputs are re-verified from the new action.yml, so an
// upstream input rename cannot silently pass on the old allowlist. Each
// entry was verified from that action's action.yml at the keyed SHA
// (first 2026-09-17; all six re-verified 2026-12-11) via:
//
//	gh api "repos/<owner>/<repo>/contents/action.yml?ref=<sha>" --jq .content | base64 -d
//
// When pinning a new action or re-pinning an existing one, re-verify the
// inputs at the new SHA and update this table (under the new "action@SHA"
// key) in the same change.
var actionInputAllowlist = map[string][]string{
	"actions/checkout@3d3c42e5aac5ba805825da76410c181273ba90b1": {
		"repository", "ref", "token", "ssh-key", "ssh-known-hosts", "ssh-strict",
		"ssh-user", "persist-credentials", "path", "clean", "filter",
		"sparse-checkout", "sparse-checkout-cone-mode", "fetch-depth", "fetch-tags",
		"show-progress", "lfs", "submodules", "set-safe-directory",
		"github-server-url", "allow-unsafe-pr-checkout",
	},
	"actions/setup-go@d8cbb8045d7f43706b9177cceb36c1f91a6644d5": {
		"go-version", "go-version-file", "check-latest", "token", "cache",
		"cache-dependency-path", "architecture", "go-download-base-url",
	},
	"actions/upload-artifact@cf430e030ddbb5b0abf93d22962f4752f3646cd9": {
		"name", "path", "if-no-files-found", "retention-days", "compression-level",
		"overwrite", "include-hidden-files", "archive",
	},
	"dprint/check@84bad67496489d795764b52b60d0667746b2961f": {
		"dprint-version", "config-path", "args", "working-directory", "cache",
		"cache-save", "annotations", "verify-attestation",
	},
	"golang/govulncheck-action@032d45514ae346b1db93c04b0c90b841c370344f": {
		"go-version-input", "check-latest", "cache", "cache-dependency-path",
		"go-package", "work-dir", "repo-checkout", "go-version-file",
		"output-format", "output-file",
	},
	"golangci/golangci-lint-action@ba0d7d2ec06a0ea1cb5fa41b2e4a3ab91d21278a": {
		"version", "version-file", "install-mode", "install-only", "working-directory",
		"github-token", "verify", "only-new-issues", "args", "skip-cache",
		"skip-save-cache", "cache-invalidation-interval", "problem-matchers",
		"debug", "experimental",
	},
}

// workflowActionUse is one `uses:` step found in a workflow file, together
// with the `with:` input keys it passes.
type workflowActionUse struct {
	workflow string
	line     int
	action   string
	ref      string
	inputs   []string
}

var (
	workflowUsesRe = regexp.MustCompile(`^(\s*)(?:- )?uses:[ \t]+([^\s#]+)(?:[ \t]+#.*)?$`)
	workflowWithRe = regexp.MustCompile(`^(\s*)(?:- )?with:\s*$`)
	workflowKeyRe  = regexp.MustCompile(`^(\s+)([A-Za-z][A-Za-z0-9_-]*):(?:\s|$)`)
	workflowShaRe  = regexp.MustCompile(`^[0-9a-f]{40}$`)
)

// TestRemoteActionInputsAreAllowlisted walks every workflow file, extracts
// each pinned `uses:` step and its `with:` keys, and fails when a key is not
// a real input of that action at its pinned SHA. actionlint cannot see
// remote-action inputs (the runner silently ignores unknown keys), so this
// test is the only gate for that failure class; the SHA-keyed allowlist
// additionally fails any re-pin until the inputs are re-verified, and reports
// every offending `uses:` line in one run instead of stopping at the first.
// Stale-entry findings wait until every pin is known: a re-pin leaves the old
// allowlist key unseen, which is a re-key, not a prune.
func TestRemoteActionInputsAreAllowlisted(t *testing.T) {
	t.Parallel()

	uses := collectWorkflowActionUses(t)
	if len(uses) == 0 {
		t.Fatal("no `uses:` steps found under .github/workflows — the parser is broken, not the workflows")
	}

	seen := map[string]bool{}
	unknownPin := false

	for _, step := range uses {
		pin := step.action + "@" + step.ref

		if !workflowShaRe.MatchString(step.ref) {
			t.Errorf(
				"%s:%d: %s is pinned as %q — repo convention is a 40-hex commit SHA",
				step.workflow, step.line, step.action, step.ref,
			)

			continue
		}

		allowed, known := actionInputAllowlist[pin]
		if !known {
			t.Errorf(
				"%s:%d: %s is pinned but missing from actionInputAllowlist — verify its inputs from action.yml at the pinned SHA and add them under the \"action@SHA\" key (a re-pin to a new SHA always fails here until re-verified)",
				step.workflow,
				step.line,
				pin,
			)

			unknownPin = true

			continue
		}

		seen[pin] = true

		for _, key := range step.inputs {
			if !slices.Contains(allowed, key) {
				t.Errorf(
					"%s:%d: input %q is not a valid input of %s@%s — typo'd key (the 2026-09-13 `namee:` class), or a stale allowlist after a re-pin",
					step.workflow,
					step.line,
					key,
					step.action,
					step.ref,
				)
			}
		}
	}

	if unknownPin {
		return
	}

	for _, pin := range slices.Sorted(maps.Keys(actionInputAllowlist)) {
		if !seen[pin] {
			t.Errorf(
				"actionInputAllowlist entry %q matches no `uses:` in any workflow — prune it",
				pin,
			)
		}
	}
}

// collectWorkflowActionUses scans .github/workflows/*.yml. The parser below
// is deliberately fail-closed: any YAML shape it cannot attribute to a
// `uses:`/`with:` structure aborts the test instead of silently skipping.
func collectWorkflowActionUses(t *testing.T) []workflowActionUse {
	t.Helper()

	entries, err := os.ReadDir(".github/workflows")
	if err != nil {
		t.Fatalf("read .github/workflows: %v", err)
	}

	var uses []workflowActionUse

	for _, entry := range entries {
		if entry.IsDir() || (strings.HasSuffix(entry.Name(), ".yml") && !strings.HasSuffix(entry.Name(), ".yaml")) {
			path := filepath.Join(".github/workflows", entry.Name())

			data, err := os.ReadFile(path)
			if err != nil {
				t.Fatalf("read %s: %v", path, err)
			}

			uses = append(uses, parseWorkflowActionUses(t, path, string(data))...)
		}
	}

	return uses
}

// parseWorkflowActionUses extracts (action, ref, with-keys) triples from one
// workflow file using indentation tracking. It supports exactly the YAML
// subset these workflows use — block mappings with plain scalar or block
// scalar values — and fatals on flow mappings, anchors, aliases, and merge
// keys, all of which could hide an input key from extraction.
func parseWorkflowActionUses(t *testing.T, path, content string) []workflowActionUse {
	t.Helper()

	var (
		uses     []workflowActionUse
		current  *workflowActionUse
		withNest = -1
		lineNo   int
	)

	for line := range strings.SplitSeq(content, "\n") {
		lineNo++

		trimmed := strings.TrimSpace(line)
		if trimmed == "" || strings.HasPrefix(trimmed, "#") {
			continue
		}

		indent := len(line) - len(strings.TrimLeft(line, " \t"))

		if withNest >= 0 {
			if indent > withNest {
				parseWithBlockLine(t, path, lineNo, line, current)

				continue
			}

			withNest = -1 // dedent ends the with: block; fall through
		}

		if match := workflowUsesRe.FindStringSubmatch(line); match != nil {
			current = newWorkflowActionUse(t, path, lineNo, match[2])
			uses = append(uses, *current)

			continue
		}

		if strings.HasPrefix(trimmed, "uses:") {
			t.Fatalf(
				"%s:%d: unparseable `uses:` line %q — flow style or trailing content; extend the parser",
				path, lineNo, trimmed,
			)
		}

		if workflowWithRe.MatchString(line) {
			if current == nil {
				t.Fatalf("%s:%d: `with:` without a preceding `uses:` in the same step", path, lineNo)
			}

			withNest = indent
			current = &uses[len(uses)-1]

			continue
		}

		if strings.HasPrefix(trimmed, "with:") {
			t.Fatalf(
				"%s:%d: `with:` carries inline content %q (flow mapping?) — rewrite as a block mapping or extend the parser",
				path,
				lineNo,
				trimmed,
			)
		}
	}

	return uses
}

// newWorkflowActionUse validates one `uses:` reference (owner/repo@sha, no
// local or docker forms) and returns the recorded step use for it.
func newWorkflowActionUse(t *testing.T, path string, lineNo int, ref string) *workflowActionUse {
	t.Helper()

	use := &workflowActionUse{workflow: path, line: lineNo}
	use.action, use.ref, _ = strings.Cut(ref, "@")

	if use.action == "" || use.ref == "" {
		t.Fatalf(
			"%s:%d: `uses: %s` is not owner/repo@ref — local or docker actions need parser support first",
			path, lineNo, ref,
		)
	}

	if strings.HasPrefix(use.action, "./") || strings.HasPrefix(use.action, "docker://") {
		t.Fatalf("%s:%d: unsupported `uses:` form %q — extend the parser", path, lineNo, ref)
	}

	return use
}

// parseWithBlockLine records one `key:` line inside a with: block on the
// in-progress step use. Deeper lines that are not keys are value
// continuations (block scalars, nested lists) and are skipped.
func parseWithBlockLine(t *testing.T, path string, lineNo int, line string, current *workflowActionUse) {
	t.Helper()

	trimmed := strings.TrimSpace(line)
	if strings.HasPrefix(trimmed, "&") || strings.HasPrefix(trimmed, "*") || strings.HasPrefix(trimmed, "<<:") {
		t.Fatalf(
			"%s:%d: anchor/alias/merge key %q inside a with: block could hide an input — rewrite without it",
			path, lineNo, trimmed,
		)
	}

	if match := workflowKeyRe.FindStringSubmatch(line); match != nil {
		if !slices.Contains(current.inputs, match[2]) {
			current.inputs = append(current.inputs, match[2])
		}
	}
}
