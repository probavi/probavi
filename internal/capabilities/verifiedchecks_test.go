package capabilities_test

import (
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/probavi/probavi/internal/capabilities"
	"github.com/probavi/probavi/internal/checks"
	"github.com/probavi/probavi/internal/config"
)

// verifiedchecks_test.go covers both halves of the verified_checks hold:
// what HoldVerifiedChecks decides about one run, and the source-level gate
// that makes every suite running a listable built-in call it at all.

// manifestDir writes an adapter.json carrying only what the hold reads.
// listed nil writes no verified_checks key.
func manifestDir(t *testing.T, listed []string) string {
	t.Helper()
	dir := t.TempDir()
	m := map[string]any{"id": "demo"}
	if listed != nil {
		m["verified_checks"] = listed
	}
	writeJSON(t, filepath.Join(dir, capabilities.ManifestFile), m)
	return dir
}

func TestHoldVerifiedChecks(t *testing.T) {
	now := time.Date(2026, 12, 10, 12, 0, 0, 0, time.UTC)
	exists := config.Check{Builtin: config.CheckTableExists, Table: "t"}
	rows := config.Check{Builtin: config.CheckRowCount, Table: "t"}
	fresh := config.Check{Builtin: config.CheckFreshness, Table: "t", Column: "ts"}
	assertion := config.Check{Name: "user", SQL: "SELECT 1"}
	pass := checks.Result{OK: true}
	fail := checks.Result{OK: false}
	freshPass := checks.Result{OK: true, NewestData: &now}

	cases := []struct {
		name    string
		listed  []string
		ran     []config.Check
		results []checks.Result
		wantErr string // "" means the run holds
	}{
		{
			name:    "every listed kind passes",
			listed:  []string{"table_exists", "row_count", "freshness"},
			ran:     []config.Check{exists, exists, rows, fresh},
			results: []checks.Result{pass, fail, pass, freshPass},
		},
		{
			name:    "a listed kind the run never asked",
			listed:  []string{"table_exists", "freshness"},
			ran:     []config.Check{exists},
			results: []checks.Result{pass},
			wantErr: "freshness is listed, and this run has no fixture for it",
		},
		{
			name:    "a listed kind that only ever failed",
			listed:  []string{"row_count"},
			ran:     []config.Check{rows, rows},
			results: []checks.Result{fail, fail},
			wantErr: "row_count is listed, and no run of it passed",
		},
		{
			name:    "an unlisted kind that passed",
			listed:  []string{"row_count"},
			ran:     []config.Check{rows, exists},
			results: []checks.Result{pass, pass},
			wantErr: "table_exists passed, and verified_checks does not list it",
		},
		{
			// Asking a kind the adapter does not claim, and watching it
			// fail, is exactly how a suite shows the claim is absent.
			name:    "an unlisted kind that failed",
			listed:  []string{},
			ran:     []config.Check{fresh},
			results: []checks.Result{fail},
		},
		{
			// A pass that read no instant fills no backup.newest_data_at,
			// so it is not the freshness this list promises.
			name:    "a freshness pass that read no instant does not count for a listed kind",
			listed:  []string{"freshness"},
			ran:     []config.Check{fresh},
			results: []checks.Result{pass},
			wantErr: "freshness is listed, and no run of it passed",
		},
		{
			name:    "nor against an unlisted one",
			listed:  []string{},
			ran:     []config.Check{fresh},
			results: []checks.Result{pass},
		},
		{
			// The instant matters for freshness only: the other kinds
			// never carry one, and still pass.
			name:    "a row_count pass needs no instant",
			listed:  []string{"row_count"},
			ran:     []config.Check{rows},
			results: []checks.Result{pass},
		},
		{
			name:    "a user assertion in the same list is ignored",
			listed:  []string{"row_count"},
			ran:     []config.Check{assertion, rows},
			results: []checks.Result{pass, pass},
		},
		{
			name:    "every problem is named at once",
			listed:  []string{"table_exists", "row_count"},
			ran:     []config.Check{rows, fresh},
			results: []checks.Result{fail, freshPass},
			wantErr: "table_exists is listed, and this run has no fixture for it; " +
				"row_count is listed, and no run of it passed; " +
				"freshness passed, and verified_checks does not list it",
		},
		{
			name:    "results that do not line up with the checks",
			listed:  []string{"row_count"},
			ran:     []config.Check{rows, rows},
			results: []checks.Result{pass},
			wantErr: "2 checks ran but 1 results came back",
		},
		{
			name:    "a manifest that lists nothing at all",
			listed:  nil,
			ran:     []config.Check{rows},
			results: []checks.Result{pass},
			wantErr: "adapter demo declares no verified_checks",
		},
		{
			name:    "an adapter that lists none and runs none",
			listed:  []string{},
			ran:     []config.Check{assertion},
			results: []checks.Result{pass},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := capabilities.HoldVerifiedChecks(manifestDir(t, tc.listed), tc.ran, tc.results)
			switch {
			case tc.wantErr == "" && err != nil:
				t.Fatalf("HoldVerifiedChecks: %v", err)
			case tc.wantErr != "" && err == nil:
				t.Fatalf("HoldVerifiedChecks accepted a run it must refuse (want %q)", tc.wantErr)
			case tc.wantErr != "" && !strings.Contains(err.Error(), tc.wantErr):
				t.Errorf("error %q does not say %q", err, tc.wantErr)
			}
		})
	}
}

func TestHoldVerifiedChecksNeedsAManifest(t *testing.T) {
	err := capabilities.HoldVerifiedChecks(t.TempDir(), nil, nil)
	if err == nil || !strings.Contains(err.Error(), "read adapter manifest") {
		t.Fatalf("HoldVerifiedChecks without a manifest = %v, want the read failure", err)
	}
}

// listableConstants names, per listable kind, the config constant a suite
// writes to run it. A kind added to ListableChecks without an entry here
// fails TestListableConstantsCoverTheList, so the gate below cannot go
// blind to it.
var listableConstants = map[string]string{
	config.CheckTableExists: "config.CheckTableExists",
	config.CheckRowCount:    "config.CheckRowCount",
	config.CheckFreshness:   "config.CheckFreshness",
}

func TestListableConstantsCoverTheList(t *testing.T) {
	keys := make([]string, 0, len(listableConstants))
	for k := range listableConstants {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	want := slices.Sorted(slices.Values(capabilities.ListableChecks()))
	if !slices.Equal(keys, want) {
		t.Fatalf("listableConstants covers %v, ListableChecks is %v", keys, want)
	}
}

var integrationTag = regexp.MustCompile(`(?m)^//go:build .*\bintegration\b`)

// TestIntegrationSuitesHoldTheirVerifiedChecks is the gate that makes the
// hold mandatory. HoldVerifiedChecks decides only for a suite that calls
// it, so every adapter whose integration suite runs a listable built-in,
// and every adapter whose manifest lists one, must call it. What this can
// establish from the source is the call; what the call compares is the
// run, which only the integration suite has.
func TestIntegrationSuitesHoldTheirVerifiedChecks(t *testing.T) {
	dirs, err := capabilities.AdapterDirs(repoRoot)
	if err != nil {
		t.Fatalf("AdapterDirs: %v", err)
	}
	for _, dir := range dirs {
		name := filepath.Base(dir)
		m, err := capabilities.LoadAdapterManifest(dir)
		if err != nil {
			t.Fatalf("adapter %s: %v", name, err)
		}
		runs, holds := readIntegrationSuite(t, dir)
		switch {
		case holds:
		case len(runs) > 0:
			t.Errorf("adapter %s: its integration suite runs %s and never calls "+
				"capabilities.HoldVerifiedChecks, so verified_checks is not held to it",
				name, strings.Join(runs, ", "))
		case len(m.VerifiedChecks) > 0:
			t.Errorf("adapter %s: verified_checks lists %s, and no integration suite "+
				"calls capabilities.HoldVerifiedChecks to show it",
				name, strings.Join(m.VerifiedChecks, ", "))
		}
	}
}

// readIntegrationSuite reports which listable kinds an adapter's
// integration-tagged test files name, sorted, and whether any of them
// calls the hold.
func readIntegrationSuite(t *testing.T, dir string) (runs []string, holds bool) {
	t.Helper()
	files, err := filepath.Glob(filepath.Join(dir, "*_test.go"))
	if err != nil {
		t.Fatalf("list %s: %v", dir, err)
	}
	for _, f := range files {
		raw, err := os.ReadFile(f)
		if err != nil {
			t.Fatalf("read %s: %v", f, err)
		}
		src := string(raw)
		if !integrationTag.MatchString(src) {
			continue
		}
		for kind, constant := range listableConstants {
			if strings.Contains(src, constant) && !slices.Contains(runs, kind) {
				runs = append(runs, kind)
			}
		}
		holds = holds || strings.Contains(src, "capabilities.HoldVerifiedChecks(")
	}
	slices.Sort(runs)
	return runs, holds
}
