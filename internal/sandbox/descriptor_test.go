package sandbox_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/probavi/probavi/internal/sandbox"
)

func testDescriptor() sandbox.Descriptor {
	return sandbox.Descriptor{
		ID:   "demo",
		Name: "Demo",
		Params: []sandbox.Param{
			{Name: "image", Required: true, Doc: "Sandbox image."},
			{Name: "network", Default: "none", Doc: "Network to join."},
			{Name: "env.", Family: true, Doc: "Environment variable."},
		},
	}
}

func TestDescriptorLookup(t *testing.T) {
	d := testDescriptor()
	cases := []struct {
		name     string
		key      string
		wantOK   bool
		wantName string
	}{
		{name: "exact match", key: "image", wantOK: true, wantName: "image"},
		{name: "second exact match", key: "network", wantOK: true, wantName: "network"},
		{name: "family member", key: "env.POSTGRES_PASSWORD", wantOK: true, wantName: "env."},
		// A bare "env." reaches the provider so it can reject the empty
		// variable name with its own diagnostic, not as an unknown key.
		{name: "family prefix alone", key: "env.", wantOK: true, wantName: "env."},
		{name: "unknown key", key: "privileged", wantOK: false},
		{name: "near miss on a family", key: "environment.X", wantOK: false},
		{name: "empty key", key: "", wantOK: false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			p, ok := d.Lookup(tc.key)
			if ok != tc.wantOK {
				t.Fatalf("Lookup(%q) ok = %v, want %v", tc.key, ok, tc.wantOK)
			}
			if ok && p.Name != tc.wantName {
				t.Errorf("Lookup(%q) resolved to %q, want %q", tc.key, p.Name, tc.wantName)
			}
		})
	}
}

func TestParamKey(t *testing.T) {
	cases := []struct {
		param sandbox.Param
		want  string
	}{
		{sandbox.Param{Name: "image"}, "image"},
		{sandbox.Param{Name: "env.", Family: true}, "env.<NAME>"},
	}
	for _, tc := range cases {
		if got := tc.param.Key(); got != tc.want {
			t.Errorf("Key() = %q, want %q", got, tc.want)
		}
	}
}

func TestParamKeys(t *testing.T) {
	got := testDescriptor().ParamKeys()
	want := []string{"image", "network", "env.<NAME>"}
	if strings.Join(got, ",") != strings.Join(want, ",") {
		t.Errorf("ParamKeys() = %v, want %v", got, want)
	}
}

// TestUnknownParamError pins the diagnostic shape a typo produces: it must
// name every accepted key, because silently weakening a sandbox that holds
// production data is the failure this rejection exists to prevent.
func TestUnknownParamError(t *testing.T) {
	err := testDescriptor().UnknownParamError("privileged")
	if !errors.Is(err, sandbox.ErrInvalidParams) {
		t.Fatalf("error %v is not ErrInvalidParams", err)
	}
	for _, want := range []string{"demo", `"privileged"`, "image, network, env.<NAME>"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("error %q does not contain %q", err, want)
		}
	}
}

// TestUnhandledParamError covers the other direction: a key the descriptor
// declares but the provider never applies. A dropped parameter is a
// sandbox that is not what the drill asked for, so it fails rather than
// being ignored.
func TestUnhandledParamError(t *testing.T) {
	err := testDescriptor().UnhandledParamError("network")
	if !errors.Is(err, sandbox.ErrInvalidParams) {
		t.Fatalf("error %v is not ErrInvalidParams", err)
	}
	if !strings.Contains(err.Error(), "declared but not implemented") {
		t.Errorf("error %q does not explain the defect", err)
	}
}

// TestHoldFactsBothWays drives the two holds with every way an answer can
// stand against a declaration. HoldUnfilledFacts objects only to a value
// where the declaration promised none; HoldFacts objects to that and to a
// null where it promised one.
func TestHoldFactsBothWays(t *testing.T) {
	digest := "sha256:" + strings.Repeat("ab", 32)
	n := int64(1)
	everything := sandbox.Facts{ImageDigest: &digest, MemoryBytes: &n, CPUsMilli: &n}
	limitsOnly := sandbox.Facts{MemoryBytes: &n, CPUsMilli: &n}
	bareHost := sandbox.FilledFacts{MemoryBytes: true, CPUsMilli: true}
	all := sandbox.FilledFacts{ImageDigest: true, MemoryBytes: true, CPUsMilli: true}
	tests := []struct {
		name         string
		declared     sandbox.FilledFacts
		got          sandbox.Facts
		wantUnfilled string
		wantBoth     string
	}{
		{"every filled fact answered", all, everything, "", ""},
		{"a provider that fills none, answering none", sandbox.FilledFacts{}, sandbox.Facts{}, "", ""},
		{"an unfilled fact absent, the rest answered", bareHost, limitsOnly, "", ""},
		{"an unfilled fact with a value", bareHost, everything,
			"image_digest is declared unfilled and came back with a value",
			"image_digest is declared unfilled and came back with a value"},
		{"a filled fact null", all, limitsOnly, "", "image_digest is declared filled and came back null"},
		{"filled limits null", bareHost, sandbox.Facts{}, "",
			"memory_bytes is declared filled and came back null\ncpus_milli is declared filled and came back null"},
		{"memory alone missing", all, sandbox.Facts{ImageDigest: &digest, CPUsMilli: &n}, "", "memory_bytes is declared filled and came back null"},
		{"cpus alone missing", all, sandbox.Facts{ImageDigest: &digest, MemoryBytes: &n}, "", "cpus_milli is declared filled and came back null"},
		{"unfilled limits with values", sandbox.FilledFacts{ImageDigest: true}, everything,
			"memory_bytes is declared unfilled and came back with a value\ncpus_milli is declared unfilled and came back with a value",
			"memory_bytes is declared unfilled and came back with a value\ncpus_milli is declared unfilled and came back with a value"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			d := sandbox.Descriptor{ID: "demo", Facts: tc.declared}
			assertHold(t, "HoldUnfilledFacts", sandbox.HoldUnfilledFacts(d, tc.got), tc.wantUnfilled)
			assertHold(t, "HoldFacts", sandbox.HoldFacts(d, tc.got), tc.wantBoth)
		})
	}
}

func assertHold(t *testing.T, hold string, err error, want string) {
	t.Helper()
	if want == "" {
		if err != nil {
			t.Errorf("%s: %v, want no disagreement", hold, err)
		}
		return
	}
	if !errors.Is(err, sandbox.ErrFactsDisagree) {
		t.Fatalf("%s: %v, want ErrFactsDisagree", hold, err)
	}
	if wantMsg := "sandbox provider demo: facts disagree with the descriptor: " + want; err.Error() != wantMsg {
		t.Errorf("%s:\n got  %q\n want %q", hold, err.Error(), wantMsg)
	}
}
