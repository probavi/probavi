package capabilities

import (
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/probavi/probavi/internal/checks"
	"github.com/probavi/probavi/internal/config"
)

// verifiedchecks.go holds adapters[].verified_checks to what an adapter's
// integration suite observes (docs/capabilities.md §3, §4).
//
// The probe cannot carry this claim. An adapter that declares no statement
// for a kind may still answer the one the core composes (adapter protocol
// §6.1.1), and an adapter that declares none may be unable to answer at
// all; only a run tells the two apart. So the manifest states the kinds,
// and the suite that runs them calls HoldVerifiedChecks, which fails in
// both directions: a listed kind the run did not pass, and an unlisted
// kind it did.

// ListableChecks returns the built-in kinds adapters[].verified_checks may
// name, in the order the manifest publishes them. They are the built-ins
// that read the restored data and vary by adapter; service_healthy asks
// the adapter's own healthcheck, baseline asks row_count's question
// through row_count's statement, and sql is the user's own statement, so
// none of the three is listed.
func ListableChecks() []string {
	return []string{config.CheckTableExists, config.CheckRowCount, config.CheckFreshness}
}

// errVerifiedChecks marks a disagreement between a run and the manifest.
var errVerifiedChecks = errors.New("verified_checks disagrees with the run")

// HoldVerifiedChecks compares one run of checks against the
// verified_checks the adapter manifest in dir declares. ran is the list
// handed to checks.Run and results is what it returned; a check outside
// the listable kinds is ignored, so a list may mix SQL assertions in.
//
// Every listed kind must appear in the run and pass at least once, and no
// unlisted kind may pass. A freshness pass counts only where it read an
// instant: that instant is what reaches backup.newest_data_at, which is
// the reason the kind is listed at all.
func HoldVerifiedChecks(dir string, ran []config.Check, results []checks.Result) error {
	m, err := LoadAdapterManifest(dir)
	if err != nil {
		return err
	}
	if m.VerifiedChecks == nil {
		return fmt.Errorf("%w: adapter %s declares no verified_checks", errVerifiedChecks, m.ID)
	}
	if len(ran) != len(results) {
		return fmt.Errorf("%w: adapter %s: %d checks ran but %d results came back — "+
			"hold a run of the listable built-ins only, one result each",
			errVerifiedChecks, m.ID, len(ran), len(results))
	}
	present, passed := observe(ran, results)
	var problems []string
	for _, kind := range ListableChecks() {
		listed := slices.Contains(m.VerifiedChecks, kind)
		switch {
		case listed && !present[kind]:
			problems = append(problems, fmt.Sprintf("%s is listed, and this run has no fixture for it", kind))
		case listed && !passed[kind]:
			problems = append(problems, fmt.Sprintf("%s is listed, and no run of it passed", kind))
		case !listed && passed[kind]:
			problems = append(problems, fmt.Sprintf("%s passed, and verified_checks does not list it", kind))
		}
	}
	if len(problems) > 0 {
		return fmt.Errorf("%w: adapter %s: %s", errVerifiedChecks, m.ID, strings.Join(problems, "; "))
	}
	return nil
}

// observe reports, per listable kind, whether the run asked for it and
// whether any of those asks passed.
func observe(ran []config.Check, results []checks.Result) (present, passed map[string]bool) {
	present, passed = map[string]bool{}, map[string]bool{}
	for i, c := range ran {
		if !slices.Contains(ListableChecks(), c.Builtin) {
			continue
		}
		present[c.Builtin] = true
		r := results[i]
		if r.OK && (c.Builtin != config.CheckFreshness || r.NewestData != nil) {
			passed[c.Builtin] = true
		}
	}
	return present, passed
}

// buildVerifiedChecks validates a manifest's verified_checks against the
// probe and returns it in the published order. The key is required, empty
// list included, so that an adapter states its checks rather than having
// none by omission; and a kind the probe declares a statement for must be
// listed, because a statement nobody exercises is a claim about the engine
// that CI never checked.
func buildVerifiedChecks(dirName string, m *AdapterManifest, golden *probeGolden) ([]string, error) {
	if m.VerifiedChecks == nil {
		return nil, fmt.Errorf("adapter %s: no verified_checks — list the built-ins its integration "+
			"suite runs to a pass, or [] if it runs none (docs/capabilities.md §3)", dirName)
	}
	seen := map[string]bool{}
	for _, kind := range m.VerifiedChecks {
		if !slices.Contains(ListableChecks(), kind) {
			return nil, fmt.Errorf("adapter %s: verified_checks names %q, which is not one of %s",
				dirName, kind, strings.Join(ListableChecks(), ", "))
		}
		if seen[kind] {
			return nil, fmt.Errorf("adapter %s: verified_checks names %s twice", dirName, kind)
		}
		seen[kind] = true
	}
	for _, kind := range ListableChecks() {
		if _, declared := golden.Payload.Checks[kind]; declared && !seen[kind] {
			return nil, fmt.Errorf("adapter %s: the probe declares a %s statement and verified_checks "+
				"does not list it — run it in the integration suite", dirName, kind)
		}
	}
	out := make([]string, 0, len(seen))
	for _, kind := range ListableChecks() {
		if seen[kind] {
			out = append(out, kind)
		}
	}
	return out, nil
}
