//go:build integration

package main_test

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/probavi/probavi/internal/adapter"
	"github.com/probavi/probavi/internal/capabilities"
	"github.com/probavi/probavi/internal/checks"
	"github.com/probavi/probavi/internal/config"
	"github.com/probavi/probavi/internal/sandbox"
	"github.com/probavi/probavi/internal/sandbox/docker"
)

// verifiedImage is the engine image this run restores from: the manifest's
// baseline, or the version-matrix job's PROBAVI_IT_IMAGE when it names one
// the manifest already lists. The manifest and this suite read the same
// values, so docs/capabilities.json can never claim an engine version CI
// does not actually restore from (docs/capabilities.md §1,
// docs/engine-versions.md §2).
func verifiedImage(t *testing.T) string {
	t.Helper()
	m, err := capabilities.LoadAdapterManifest(".")
	if err != nil {
		t.Fatalf("load adapter manifest: %v", err)
	}
	image, err := m.SandboxImage(os.Getenv("PROBAVI_IT_IMAGE"))
	if err != nil {
		t.Fatalf("adapter manifest: %v", err)
	}
	return image
}

// sandboxParams returns the documented drill-config sandbox params: the
// image runs bare — no MONGO_INITDB_* variables — so mongod starts without
// access control and without the first-boot temporary server. Zero-ingress
// sandboxes (--network none, no ports expressible) are the only reason
// that is acceptable.
func sandboxParams(t *testing.T) map[string]string {
	return map[string]string{"image": verifiedImage(t)}
}

// TestEndToEndRestoreDrill proves the third engine through the unchanged
// core: the docker provider, the core-side protocol client, and this
// adapter — as separate processes — restore genuine mongodump archives
// (plain and gzip, distinguished only by their bytes) and validate them
// through the probe-declared sql_runner's mongosh --eval bridge.
func TestEndToEndRestoreDrill(t *testing.T) {
	requireStartableEngine(t)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
	defer cancel()

	buildAdapterOnPath(t, ctx)
	provider := docker.New(nil)

	// Phase A: seed a database and take real mongodump fixtures — one
	// plain archive, one gzip — from the same 500 documents.
	fixtureDir := t.TempDir()
	plain := filepath.Join(fixtureDir, "orders.archive")
	gzipped := filepath.Join(fixtureDir, "orders.archive.gz")
	makeFixtures(t, ctx, provider, plain, gzipped)

	for name, fixture := range map[string]string{"plain": plain, "gzip": gzipped} {
		t.Run(name, func(t *testing.T) {
			driveDrill(t, ctx, provider, fixture)
		})
	}
}

// driveDrill runs one full drill against a fresh sandbox and validates the
// restored data through the sql_runner.
func driveDrill(t *testing.T, ctx context.Context, provider *docker.Provider, fixture string) {
	t.Helper()
	sbx, err := provider.Create(ctx, sandboxParams(t))
	if err != nil {
		t.Fatalf("create drill sandbox: %v", err)
	}
	defer destroy(t, sbx)

	runner, err := adapter.New("mongodb", nil, nil)
	if err != nil {
		t.Fatalf("resolve adapter: %v", err)
	}

	probe, err := runner.Probe(ctx)
	if err != nil {
		t.Fatalf("probe: %v", err)
	}
	if probe.Name != "mongodb" || len(probe.SQLRunner.Argv) == 0 {
		t.Fatalf("probe = %+v", probe)
	}

	res, err := runner.Provision(ctx, &adapter.ProvisionRequest{
		Source:  adapter.ProvisionSource{Kind: "mongodump", Path: fixture},
		Sandbox: adapter.SandboxInfo{ScratchDir: sbx.ScratchDir()},
		Options: map[string]string{"database": "probavi"},
	}, sbx)
	if err != nil {
		t.Fatalf("provision: %v", err)
	}
	if res.Timings.RestoreSeconds <= 0 || res.Timings.EngineReadySeconds <= 0 {
		t.Errorf("timings = %+v, want real measurements", res.Timings)
	}
	if !strings.HasPrefix(res.SourceIdentity.Checksum, "sha256:") || res.SourceIdentity.SizeBytes == 0 {
		t.Errorf("source identity = %+v", res.SourceIdentity)
	}

	health, err := runner.Healthcheck(ctx, &res.Connection, res.State, sbx)
	if err != nil {
		t.Fatalf("healthcheck: %v", err)
	}
	if !health.Healthy {
		t.Fatalf("healthcheck = %+v, want healthy", health)
	}

	// Validate the restored data through the probe-declared sql_runner —
	// exactly how internal/checks runs checks without engine knowledge.
	// The check text is a mongosh --eval expression: that is this
	// adapter's documented check dialect.
	argv := make([]string, 0, len(probe.SQLRunner.Argv))
	for _, a := range probe.SQLRunner.Argv {
		a = strings.ReplaceAll(a, "{{user}}", res.Connection.User)
		a = strings.ReplaceAll(a, "{{database}}", res.Connection.Database)
		a = strings.ReplaceAll(a, "{{sql}}", "db.orders.countDocuments({})")
		argv = append(argv, a)
	}
	out, err := sbx.Exec(ctx, sandbox.ExecRequest{Argv: argv})
	if err != nil {
		t.Fatalf("sql_runner exec: %v", err)
	}
	if count := strings.TrimSpace(string(out.Stdout)); out.ExitCode != 0 || count != "500" {
		t.Fatalf("document count = %q (exit %d, stderr %s), want 500 — the restore did not carry the data",
			count, out.ExitCode, out.Stderr)
	}

	// The generating built-ins, run the way the core runs them — through
	// internal/checks, carrying the declarations this adapter makes. They
	// did not apply to MongoDB at all before it declared them: the core
	// composed SQL for an engine that has none, so the whole set was
	// simply absent here. Without the Dialect line the core would compose
	// that SQL again, which is what makes it the assertion.
	t.Run("the generating built-ins work", func(t *testing.T) {
		deps := checks.Deps{
			Exec:    sbx,
			Runner:  checks.Runner{Argv: probe.SQLRunner.Argv, Env: probe.SQLRunner.Env},
			Target:  checks.Target{User: res.Connection.User, Database: res.Connection.Database},
			Dialect: checks.DialectFrom(probe),
		}
		min1, tooMany := int64(1), int64(1001)
		builtins := []config.Check{
			{Builtin: config.CheckTableExists, Table: "orders"},
			{Builtin: config.CheckTableExists, Table: "nosuch"},
			{Builtin: config.CheckRowCount, Table: "orders", Min: &min1},
			{Builtin: config.CheckRowCount, Table: "orders", Min: &tooMany},
			// The fixture's newest ts is fixed in time, so the window has
			// to be generous rather than relative to now.
			{Builtin: config.CheckFreshness, Table: "orders", Column: "ts",
				MaxAge: config.Duration(24 * 365 * 100 * time.Hour)},
			{Builtin: config.CheckFreshness, Table: "orders", Column: "ts",
				MaxAge: config.Duration(time.Millisecond)},
		}
		results, err := checks.Run(ctx, builtins, deps)
		if err != nil {
			t.Fatalf("checks.Run: %v", err)
		}
		if herr := capabilities.HoldVerifiedChecks(".", builtins, results); herr != nil {
			t.Error(herr)
		}
		// Each pair is the same question asked so it must pass and so it
		// must fail: a check that cannot fail proves nothing.
		want := []bool{true, false, true, false, true, false}
		for i, w := range want {
			if results[i].OK != w {
				t.Errorf("check %d (%s) = %v (%s), want %v",
					i, results[i].Name, results[i].OK, results[i].Detail, w)
			}
		}
		if !strings.Contains(results[2].Detail, "500") {
			t.Errorf("row_count detail = %q, want the count read and compared", results[2].Detail)
		}
		if results[4].Detail == "" {
			t.Errorf("freshness detail = %q, want the instant read and compared", results[4].Detail)
		}
	})

	teardown, err := runner.Teardown(ctx, res.State, "completed", sbx)
	if err != nil {
		t.Fatalf("teardown: %v", err)
	}
	if !teardown.Released {
		t.Errorf("teardown = %+v", teardown)
	}
}

// TestCorruptArchiveVerdict proves a broken backup yields the right
// verdict through the whole stack, not a generic failure.
func TestCorruptArchiveVerdict(t *testing.T) {
	requireStartableEngine(t)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()

	buildAdapterOnPath(t, ctx)

	corrupt := filepath.Join(t.TempDir(), "corrupt.archive")
	if err := os.WriteFile(corrupt, []byte("this is not a mongodump archive"), 0o600); err != nil {
		t.Fatalf("write corrupt fixture: %v", err)
	}

	provider := docker.New(nil)
	sbx, err := provider.Create(ctx, sandboxParams(t))
	if err != nil {
		t.Fatalf("create sandbox: %v", err)
	}
	defer destroy(t, sbx)

	runner, err := adapter.New("mongodb", nil, nil)
	if err != nil {
		t.Fatalf("resolve adapter: %v", err)
	}
	_, err = runner.Provision(ctx, &adapter.ProvisionRequest{
		Source:  adapter.ProvisionSource{Kind: "mongodump", Path: corrupt},
		Sandbox: adapter.SandboxInfo{ScratchDir: sbx.ScratchDir()},
	}, sbx)
	var aerr *adapter.Error
	if err == nil || !errors.As(err, &aerr) || aerr.Code != "source_corrupt" {
		t.Fatalf("provision error = %v, want source_corrupt", err)
	}
}

// buildAdapterOnPath builds the adapter binary and puts it on PATH under
// its protocol name.
// The TTL fixture: an hour's expiry over documents two hours old, so the
// artifact carries documents a restored server considers expired the
// moment it sees them. An hour-long session TTL in yesterday's backup is
// the everyday version of this; a ninety-day audit collection in a backup
// older than that is the compliance one.
const (
	ttlDatabase   = "drill"
	ttlCollection = "sessions"
	ttlControl    = "orders"
	ttlDocs       = 500
)

// ttlPassesJS reads the server's own count of TTL passes. Number() flattens
// the 64-bit shape mongosh prints so the answer parses as an integer.
const ttlPassesJS = `print(Number(db.serverStatus().metrics.ttl.passes))`

// TestTTLExpiredDocumentsSurviveTheDrill is the measured heart of the TTL
// pin. Without it MongoDB deletes every expired document about a minute
// after the sandbox starts — from a background thread, in one pass, while
// mongorestore reports success — so what a drill proved would depend on
// how long the restore took. The test proves both halves: the documents
// survive a monitor that cannot run, and the same documents disappear the
// moment the monitor is allowed to, which is what makes the first half
// mean something.
func TestTTLExpiredDocumentsSurviveTheDrill(t *testing.T) {
	requireStartableEngine(t)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
	defer cancel()

	buildAdapterOnPath(t, ctx)
	provider := docker.New(nil)
	fixture := filepath.Join(t.TempDir(), "ttl.archive")
	makeTTLArchive(t, ctx, provider, fixture)

	sbx := freshSandbox(t, ctx, provider)
	runner, err := adapter.New("mongodb", nil, nil)
	if err != nil {
		t.Fatalf("resolve adapter: %v", err)
	}
	if _, err := runner.Provision(ctx, &adapter.ProvisionRequest{
		Source:  adapter.ProvisionSource{Kind: "mongodump", Path: fixture},
		Sandbox: adapter.SandboxInfo{ScratchDir: sbx.ScratchDir()},
	}, sbx); err != nil {
		t.Fatalf("provision: %v — a backup of expired documents is a healthy backup", err)
	}
	if got := ttlCount(t, ctx, sbx, ttlCollection); got != ttlDocs {
		t.Fatalf("restored %d of the %d expired documents the backup holds", got, ttlDocs)
	}

	// Not merely slow: on a one-second cycle the monitor would run several
	// times over the window below, and it still never runs at all.
	mustEval(t, ctx, sbx, "admin",
		`print(db.adminCommand({setParameter: 1, ttlMonitorSleepSecs: 1}).ok)`)
	assertNoTTLPassWithin(t, ctx, sbx, 5*time.Second)
	if got := ttlCount(t, ctx, sbx, ttlCollection); got != ttlDocs {
		t.Errorf("%d of %d documents survived the pinned monitor", got, ttlDocs)
	}

	// And now the half that keeps the other honest: let the monitor run
	// and the same documents go, which is exactly what an unpinned drill
	// would have recorded as a successful restore.
	mustEval(t, ctx, sbx, "admin",
		`print(db.adminCommand({setParameter: 1, ttlMonitorEnabled: true}).ok)`)
	awaitTTLPass(t, ctx, sbx, 30*time.Second)
	if got := ttlCount(t, ctx, sbx, ttlCollection); got != 0 {
		t.Errorf("%d documents left after a TTL pass — the fixture was not expiry-eligible, "+
			"so the assertions above proved nothing", got)
	}
	if got := ttlCount(t, ctx, sbx, ttlControl); got != ttlDocs {
		t.Errorf("the control collection holds %d of %d documents — a TTL pass took "+
			"documents no index had marked", got, ttlDocs)
	}
}

// makeTTLArchive dumps a server holding already-expired documents. The
// seed's own monitor is pinned off first: without that the fixture engine
// deletes the documents before mongodump reaches them, and the artifact
// this test needs is precisely the one a real server produced while they
// were still live.
func makeTTLArchive(t *testing.T, ctx context.Context, provider *docker.Provider, dest string) {
	t.Helper()
	seed, err := provider.Create(ctx, sandboxParams(t))
	if err != nil {
		t.Fatalf("create seed sandbox: %v", err)
	}
	defer destroy(t, seed)
	awaitReady(t, ctx, seed)
	mustEval(t, ctx, seed, "admin",
		`print(db.adminCommand({setParameter: 1, ttlMonitorEnabled: false}).ok)`)

	seedJS := fmt.Sprintf(`db.%s.createIndex({createdAt: 1}, {expireAfterSeconds: 3600});
const stale = new Date(Date.now() - 2 * 3600 * 1000);
const docs = [];
for (let i = 0; i < %d; i++) docs.push({_id: i, createdAt: stale});
db.%s.insertMany(docs);
db.%s.insertMany(docs.map(d => ({_id: d._id, at: d.createdAt})));
print(db.%s.countDocuments({}));`,
		ttlCollection, ttlDocs, ttlCollection, ttlControl, ttlCollection)
	if got := evalJSON(t, ctx, seed, ttlDatabase, seedJS); got != strconv.Itoa(ttlDocs) {
		t.Fatalf("seeded %s documents, want %d", got, ttlDocs)
	}
	mustExec(t, ctx, seed, "mongodump", "--host", "127.0.0.1", "--archive=/tmp/ttl.archive")
	copyOut(t, ctx, seed, "/tmp/ttl.archive", dest)
}

// mustEval runs one mongosh expression that has to answer ok.
func mustEval(t *testing.T, ctx context.Context, sbx *docker.Sandbox, database, js string) {
	t.Helper()
	if got := evalJSON(t, ctx, sbx, database, js); got != "1" {
		t.Fatalf("eval %q answered %q, want 1", js, got)
	}
}

// ttlCount counts what a collection holds right now.
func ttlCount(t *testing.T, ctx context.Context, sbx *docker.Sandbox, collection string) int {
	t.Helper()
	out := evalJSON(t, ctx, sbx, ttlDatabase,
		fmt.Sprintf(`print(db.%s.countDocuments({}))`, collection))
	n, err := strconv.Atoi(out)
	if err != nil {
		t.Fatalf("count of %s = %q: %v", collection, out, err)
	}
	return n
}

// ttlPasses reads how many times the monitor has run since the server
// started — the difference between a monitor that ran and deleted nothing
// and one that never ran at all.
func ttlPasses(t *testing.T, ctx context.Context, sbx *docker.Sandbox) int {
	t.Helper()
	out := evalJSON(t, ctx, sbx, "admin", ttlPassesJS)
	n, err := strconv.Atoi(out)
	if err != nil {
		t.Fatalf("ttl passes = %q: %v", out, err)
	}
	return n
}

// assertNoTTLPassWithin fails the moment the monitor runs, rather than
// only noticing at the end of the window.
func assertNoTTLPassWithin(t *testing.T, ctx context.Context, sbx *docker.Sandbox, window time.Duration) {
	t.Helper()
	deadline := time.Now().Add(window)
	for time.Now().Before(deadline) {
		if passes := ttlPasses(t, ctx, sbx); passes != 0 {
			t.Fatalf("the TTL monitor ran %d time(s) with the pin in place", passes)
		}
		time.Sleep(250 * time.Millisecond)
	}
}

// awaitTTLPass waits for the monitor to run once it is allowed to.
func awaitTTLPass(t *testing.T, ctx context.Context, sbx *docker.Sandbox, budget time.Duration) {
	t.Helper()
	deadline := time.Now().Add(budget)
	for time.Now().Before(deadline) {
		if ttlPasses(t, ctx, sbx) > 0 {
			return
		}
		time.Sleep(250 * time.Millisecond)
	}
	t.Fatalf("the TTL monitor never ran within %s of being re-enabled", budget)
}

func buildAdapterOnPath(t *testing.T, ctx context.Context) {
	t.Helper()
	binDir := t.TempDir()
	if out, err := exec.CommandContext(ctx, "go", "build", "-o",
		filepath.Join(binDir, "probavi-adapter-mongodb"), ".").CombinedOutput(); err != nil {
		t.Fatalf("build adapter: %v: %s", err, out)
	}
	t.Setenv("PATH", binDir+string(os.PathListSeparator)+os.Getenv("PATH"))
}

// makeFixtures seeds 500 documents and extracts real mongodump archives
// (plain and gzip) to the host.
func makeFixtures(t *testing.T, ctx context.Context, provider *docker.Provider, plainDest, gzipDest string) {
	t.Helper()
	seed, err := provider.Create(ctx, sandboxParams(t))
	if err != nil {
		t.Fatalf("create seed sandbox: %v", err)
	}
	defer destroy(t, seed)

	awaitReady(t, ctx, seed)
	// ts runs backwards against _id, so the newest ts is in the *first*
	// document rather than the last: a freshness statement that read the
	// newest document's value instead of the field's maximum would answer
	// a different instant, and the built-in check below would say so.
	seedJS := `const docs = [];
const base = new Date("2026-09-20T00:00:00Z");
for (let i = 1; i <= 500; i++) docs.push({
  _id: i,
  total: Math.round(Math.random()*10000)/100,
  ts: new Date(base.getTime() - i*60000),
});
db.orders.insertMany(docs);`
	mustExec(t, ctx, seed, "mongosh", "--quiet", "--norc", "--host", "127.0.0.1", "probavi", "--eval", seedJS)
	mustExec(t, ctx, seed, "mongodump", "--host", "127.0.0.1", "--db", "probavi",
		"--archive=/tmp/fixture.archive")
	mustExec(t, ctx, seed, "mongodump", "--host", "127.0.0.1", "--db", "probavi",
		"--archive=/tmp/fixture.archive.gz", "--gzip")

	// The provider deliberately has no get-file verb; pulling the fixtures
	// out of the seed container is test harness work, done with the CLI.
	for containerPath, dest := range map[string]string{
		"/tmp/fixture.archive":    plainDest,
		"/tmp/fixture.archive.gz": gzipDest,
	} {
		if out, err := exec.CommandContext(ctx, "docker", "cp", seed.ID()+":"+containerPath, dest).CombinedOutput(); err != nil {
			t.Fatalf("extract fixture: %v: %s", err, out)
		}
	}
}

// readinessPing is the one probe that decides whether this engine is
// answering commands. The suite's own wait and the start probe above it
// share it so the two can never disagree about what "ready" means.
func readinessPing() sandbox.ExecRequest {
	return sandbox.ExecRequest{
		Argv: []string{"mongosh", "--quiet", "--norc",
			"mongodb://127.0.0.1:27017/admin?serverSelectionTimeoutMS=2000&connectTimeoutMS=2000",
			"--eval", "db.runCommand({ping:1}).ok"},
		Timeout: 5 * time.Second,
	}
}

// pingAnswered reports the one outcome that means the engine is up.
func pingAnswered(res *sandbox.ExecResult, err error) bool {
	return err == nil && res.ExitCode == 0 && strings.TrimSpace(string(res.Stdout)) == "1"
}

// awaitReady polls a ping until the seed engine answers commands. By the
// time a test calls this, requireStartableEngine has already established
// that the engine does start on this host, so a timeout here is a failure
// and not a host's verdict — which is why this path never skips.
func awaitReady(t *testing.T, ctx context.Context, sbx *docker.Sandbox) {
	t.Helper()
	deadline := time.Now().Add(3 * time.Minute)
	for {
		res, err := sbx.Exec(ctx, readinessPing())
		if pingAnswered(res, err) {
			return
		}
		last := probeAnswer(res, err)
		if time.Now().After(deadline) {
			t.Fatalf("seed engine never became ready: last probe %s\nwhat mongod wrote:\n%s",
				last, engineLog(sbx))
		}
		time.Sleep(500 * time.Millisecond)
	}
}

// probeAnswer describes one unsuccessful readiness probe. The engine's own
// words are the point: a fixture that times out without them leaves a CI
// log saying only that three minutes passed, which is what mongodb 8.0's
// matrix job did for a week.
func probeAnswer(res *sandbox.ExecResult, err error) string {
	if err != nil {
		return fmt.Sprintf("did not run: %v", err)
	}
	return fmt.Sprintf("exited %d, stdout %q, stderr %q",
		res.ExitCode, firstLineOf(res.Stdout), firstLineOf(res.Stderr))
}

func firstLineOf(b []byte) string {
	s := strings.TrimSpace(string(b))
	if i := strings.IndexByte(s, '\n'); i >= 0 {
		s = s[:i]
	}
	return s
}

// engineLog is what the container itself wrote. mongod logs to stdout in
// the official image, so this is the engine's startup account — the half
// a probe from outside cannot see, and the half that says whether mongod
// refused to start rather than merely being slow. Read through the docker
// CLI, as the seed containers in the sibling adapters' suites already are.
func engineLog(sbx *docker.Sandbox) string {
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	out, err := exec.CommandContext(ctx, "docker", "logs", "--tail", "40", sbx.ID()).CombinedOutput()
	if err != nil {
		return fmt.Sprintf("(docker logs failed: %v)", err)
	}
	if len(strings.TrimSpace(string(out))) == 0 {
		return "(the container wrote nothing)"
	}
	return string(out)
}

// engineRefusalID is the log id mongod writes when it declines to run on a
// kernel upstream has declared incompatible, and exits
// (https://jira.mongodb.org/browse/SERVER-121912). The id is matched rather
// than the sentence around it: the prose is upstream's to reword, while a
// log id is the stable half of a structured log line.
const engineRefusalID = `"id":12257600`

// kernelRefusal returns the engine's own refusal line when a container log
// carries that id, and "" for everything else. Deliberately the narrowest
// matcher in this file, because it is the only condition that may turn a
// failing suite into a skipped one: a log that merely looks unhealthy, a
// refusal with a different id, or an engine that died silently must all
// keep their failure.
func kernelRefusal(containerLog string) string {
	for _, line := range strings.Split(containerLog, "\n") {
		if strings.Contains(line, engineRefusalID) {
			return strings.TrimSpace(line)
		}
	}
	return ""
}

var (
	engineStartOnce    sync.Once
	engineStartRefusal string
)

// requireStartableEngine skips this suite when the engine refuses to run on
// this host at all — the one failure that is upstream's and not Probavi's.
//
// Measured 2026-10-30: on the GitHub-hosted ubuntu-26.04 runner, mongod 8.0
// exits before opening a socket with engineRefusalID, so all five tests here
// spent their three-minute deadlines waiting for a process that was already
// gone, and the job took 855s to say so. Measured the same day on kernel
// 7.2.3, the same `mongo:8.0` tag (8.0.34) starts normally — so this is the
// host's verdict on the engine, not a fact about this repository.
//
// It is a skip rather than a lowered gate because it cannot outlive its
// reason. Nothing here records a kernel version, an image tag or a date: the
// suite asks the engine on the spot, every run, and skips only while the
// engine itself is still refusing. The day the host moves out of upstream's
// window, or upstream withdraws the refusal, every test runs again with no
// commit and nobody's memory involved. Any other failure to start — including
// one that merely looks like this — still fails, which is the whole reason
// the matcher above is keyed on one id.
func requireStartableEngine(t *testing.T) {
	t.Helper()
	image := verifiedImage(t)
	engineStartOnce.Do(func() {
		engineStartRefusal = probeEngineStart(image)
		recordSkip(engineStartRefusal)
	})
	if engineStartRefusal != "" {
		t.Skipf("the engine refuses to start on this host, so this suite proves nothing here: %s",
			engineStartRefusal)
	}
}

// recordSkip is how a host's refusal reaches a reader who is not reading
// logs, and the whole reason this mechanism is a skip rather than a red job.
//
// Two measurements shape it, both taken 2026-10-30 because two earlier
// attempts at this were written on assumption and were wrong:
//
//   - `go test` exits 0 when every test in a package skips, so the matrix
//     job goes green. The version-matrix workflow runs the suite without
//     `-v`, and in that mode `go test` discards a passing package's output
//     entirely — stdout *and* stderr. Measured: the job for `mongo:8.0` on
//     an affected runner printed `ok … 15.098s` and nothing else. So neither
//     a printed line nor a workflow command reaches the log from here.
//   - Appending to the file named by GITHUB_STEP_SUMMARY does arrive,
//     because it never passes through `go test` at all. That is the channel
//     that works without asking the workflow to change how it invokes tests.
//
// So the summary file is the load-bearing half, and the stdout annotation is
// kept for the runs that do show output — a verbose job, or a developer's
// terminal — where it is both the readable line and a real annotation.
func recordSkip(reason string) {
	if reason == "" {
		return
	}
	if line := skipAnnotation(reason); line != "" {
		fmt.Println(line)
	}
	path := os.Getenv("GITHUB_STEP_SUMMARY")
	if path == "" {
		return
	}
	f, err := os.OpenFile(path, os.O_APPEND|os.O_WRONLY|os.O_CREATE, 0o644)
	if err != nil {
		return
	}
	defer func() { _ = f.Close() }()
	_, _ = io.WriteString(f, skipSummary(reason))
}

// skipSummary is the markdown that lands on the job's page. It says what was
// skipped and why in the engine's own words, and fences them so a log line
// cannot format the page; backticks are neutralised because the fence is the
// one thing the engine's text must not be able to close.
func skipSummary(reason string) string {
	return "### MongoDB integration suite skipped\n\n" +
		"The engine refuses to start on this host, so the suite proves nothing here.\n\n" +
		"```\n" + strings.ReplaceAll(strings.TrimSpace(reason), "`", "'") + "\n```\n"
}

// skipAnnotation is the workflow-command form of the same notice, for a run
// that does show test output.
//
// It returns "" for an empty reason and outside GitHub Actions, where the
// line would be noise in somebody's terminal. The reason is squeezed onto
// one line because a workflow command ends at the first newline: the rest
// would be printed as ordinary output and the annotation would carry half a
// sentence. `::` is neutralised for the same reason a verdict's quotes are —
// the engine writes that string, not us.
func skipAnnotation(reason string) string {
	if reason == "" || os.Getenv("GITHUB_ACTIONS") != "true" {
		return ""
	}
	oneLine := strings.NewReplacer("\r\n", " ", "\n", " ", "\r", " ", "::", ":").Replace(reason)
	return "::warning title=Engine refused to start on this host::" + strings.TrimSpace(oneLine)
}

// probeEngineStart runs the verified image the way a drill sandbox runs it —
// through the same provider, with the image's own command and no ingress —
// and returns mongod's refusal line if it declines this kernel, or "" for
// every other outcome, including every outcome it cannot interpret. Failing
// open is the point: a probe that cannot reach Docker, or an engine that is
// merely slow, must leave the suite exactly as red as it would have been.
func probeEngineStart(image string) string {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	sbx, err := docker.New(nil).Create(ctx, map[string]string{"image": image})
	if err != nil {
		return ""
	}
	defer func() {
		dctx, dcancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer dcancel()
		_ = sbx.Destroy(dctx)
	}()
	deadline := time.Now().Add(45 * time.Second)
	for {
		if refusal := kernelRefusal(engineLog(sbx)); refusal != "" {
			return refusal
		}
		if pingAnswered(sbx.Exec(ctx, readinessPing())) {
			return ""
		}
		if time.Now().After(deadline) {
			return ""
		}
		time.Sleep(500 * time.Millisecond)
	}
}

// TestKernelRefusalMatcher pins the width of the one matcher that can turn a
// red suite green. It needs no engine, so it runs even when the gate above
// has skipped everything else — which is exactly when it matters.
func TestKernelRefusalMatcher(t *testing.T) {
	const real = `{"t":{"$date":"2026-10-30T15:25:35.444Z"},"s":"F",  "c":"CONTROL",  ` +
		`"id":12257600,"ctx":"main","msg":"MongoDB cannot start: Linux kernel versions 6.19 ` +
		`and newer has a known incompatibility with this version of MongoDB."}`
	tests := []struct {
		name, log string
		want      bool
	}{
		{"the measured refusal", real, true},
		{"the refusal after other startup lines", "{\"s\":\"I\",\"msg\":\"starting\"}\n" + real, true},
		{"a healthy start", `{"s":"I","c":"NETWORK","id":23016,"msg":"Waiting for connections"}`, false},
		{"another fatal is still a failure", `{"s":"F","id":20557,"msg":"DBException in initAndListen"}`, false},
		{"the prose without the id is not enough", `MongoDB cannot start: Linux kernel versions 6.19`, false},
		{"a container that wrote nothing", "", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := kernelRefusal(tt.log)
			if (got != "") != tt.want {
				t.Fatalf("kernelRefusal(%q) = %q, want match=%v", tt.log, got, tt.want)
			}
			if tt.want && !strings.Contains(got, "MongoDB cannot start") {
				t.Errorf("kernelRefusal returned %q — the engine's own sentence is the reason a reader needs", got)
			}
		})
	}
}

// TestSkipAnnotation pins the line that keeps a skipped job from reading as a
// passed one, including the three ways the engine's own text could break it.
func TestSkipAnnotation(t *testing.T) {
	t.Run("silent outside GitHub Actions", func(t *testing.T) {
		t.Setenv("GITHUB_ACTIONS", "")
		if got := skipAnnotation("refused"); got != "" {
			t.Errorf("skipAnnotation = %q, want \"\" outside Actions", got)
		}
	})
	t.Run("silent when nothing refused", func(t *testing.T) {
		t.Setenv("GITHUB_ACTIONS", "true")
		if got := skipAnnotation(""); got != "" {
			t.Errorf("skipAnnotation = %q, want \"\" with no reason", got)
		}
	})
	t.Run("one line, whatever the engine wrote", func(t *testing.T) {
		t.Setenv("GITHUB_ACTIONS", "true")
		got := skipAnnotation("MongoDB cannot start\nsecond line\r\nthird")
		if strings.ContainsAny(got, "\n\r") {
			t.Errorf("skipAnnotation = %q — a workflow command ends at the first newline", got)
		}
		for _, want := range []string{"MongoDB cannot start", "second line", "third"} {
			if !strings.Contains(got, want) {
				t.Errorf("skipAnnotation = %q, want it to keep %q", got, want)
			}
		}
	})
	t.Run("the engine cannot open a workflow command of its own", func(t *testing.T) {
		t.Setenv("GITHUB_ACTIONS", "true")
		got := skipAnnotation("refused ::error title=fake::nonsense")
		if strings.Count(got, "::") != 2 {
			t.Errorf("skipAnnotation = %q — want only the two the annotation itself needs", got)
		}
	})
}

// TestRecordSkipReachesTheJobPage pins the one channel measured to survive a
// non-verbose `go test`, which is how CI invokes this suite.
func TestRecordSkipReachesTheJobPage(t *testing.T) {
	const reason = `{"s":"F","id":12257600,"msg":"MongoDB cannot start: Linux kernel versions 6.19 and newer"}`

	t.Run("the refusal lands in the step summary", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "summary.md")
		t.Setenv("GITHUB_STEP_SUMMARY", path)
		t.Setenv("GITHUB_ACTIONS", "")
		recordSkip(reason)
		got, err := os.ReadFile(path)
		if err != nil {
			t.Fatalf("read summary: %v", err)
		}
		for _, want := range []string{"skipped", "MongoDB cannot start", "12257600"} {
			if !strings.Contains(string(got), want) {
				t.Errorf("step summary = %q, want it to carry %q", got, want)
			}
		}
	})

	t.Run("it appends rather than replacing", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "summary.md")
		if err := os.WriteFile(path, []byte("earlier content\n"), 0o644); err != nil {
			t.Fatalf("seed summary: %v", err)
		}
		t.Setenv("GITHUB_STEP_SUMMARY", path)
		recordSkip(reason)
		got, err := os.ReadFile(path)
		if err != nil {
			t.Fatalf("read summary: %v", err)
		}
		if !strings.Contains(string(got), "earlier content") {
			t.Errorf("step summary = %q — another step's summary must survive", got)
		}
	})

	t.Run("nothing refused writes nothing", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "summary.md")
		t.Setenv("GITHUB_STEP_SUMMARY", path)
		recordSkip("")
		if _, err := os.Stat(path); !os.IsNotExist(err) {
			t.Errorf("recordSkip(\"\") touched the summary: stat err = %v", err)
		}
	})

	t.Run("the engine cannot close the fence", func(t *testing.T) {
		got := skipSummary("refused ```\n# heading")
		if strings.Count(got, "```") != 2 {
			t.Errorf("skipSummary = %q — want only the two fences it opens and closes", got)
		}
	})
}

func mustExec(t *testing.T, ctx context.Context, sbx *docker.Sandbox, argv ...string) {
	t.Helper()
	res, err := sbx.Exec(ctx, sandbox.ExecRequest{Argv: argv})
	if err != nil {
		t.Fatalf("exec %v: %v", argv, err)
	}
	if res.ExitCode != 0 {
		t.Fatalf("exec %v: exit %d: %s", argv, res.ExitCode, res.Stderr)
	}
}

func destroy(t *testing.T, sbx *docker.Sandbox) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	if err := sbx.Destroy(ctx); err != nil {
		t.Errorf("destroy sandbox: %v", err)
	}
}

// TestAccountLayerDrillEndToEnd reproduces the account half of issue #90
// and proves the fix. MongoDB keeps users and roles in the admin database,
// so a per-database archive carries them only when it was taken with
// --dumpDbUsersAndRoles — and mongorestore puts them back only when it is
// asked. The sharp edge: an archive that *does* carry them restores
// without them silently, so the operator did everything right and the
// drill still proved only half the recovery.
func TestAccountLayerDrillEndToEnd(t *testing.T) {
	requireStartableEngine(t)
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Minute)
	defer cancel()

	buildAdapterOnPath(t, ctx)
	provider := docker.New(nil)
	fixtures := makeAccountFixtures(t, ctx, provider)

	runner, err := adapter.New("mongodb", nil, nil)
	if err != nil {
		t.Fatalf("resolve adapter: %v", err)
	}

	t.Run("kind mongodump silently drops the accounts", func(t *testing.T) {
		sbx := freshSandbox(t, ctx, provider)
		res, err := runner.Provision(ctx, &adapter.ProvisionRequest{
			Source:  adapter.ProvisionSource{Kind: "mongodump", Path: fixtures["users"]},
			Sandbox: adapter.SandboxInfo{ScratchDir: sbx.ScratchDir()},
			Options: map[string]string{"database": "shop"},
		}, sbx)
		if err != nil {
			t.Fatalf("provision: %v", err)
		}
		// The drill passes...
		if got := evalJSON(t, ctx, sbx, "shop", "print(db.orders.countDocuments())"); got != "2" {
			t.Errorf("documents = %s, want 2 — the data half must restore", got)
		}
		// ...while the account layer the archive carried is simply gone.
		if got := evalJSON(t, ctx, sbx, "shop", userCountJS); got != "0" {
			t.Errorf("accounts = %s, want 0 — the premise of #90", got)
		}
		_ = res
	})

	t.Run("kind mongodump_with_users restores the account layer", func(t *testing.T) {
		sbx := freshSandbox(t, ctx, provider)
		if _, err := runner.Provision(ctx, &adapter.ProvisionRequest{
			Source:  adapter.ProvisionSource{Kind: "mongodump_with_users", Path: fixtures["users"]},
			Sandbox: adapter.SandboxInfo{ScratchDir: sbx.ScratchDir()},
			Options: map[string]string{"database": "shop"},
		}, sbx); err != nil {
			t.Fatalf("provision: %v", err)
		}
		if got := evalJSON(t, ctx, sbx, "shop", userCountJS); got != "1" {
			t.Errorf("accounts = %s, want the restored app account", got)
		}
		// The custom role came with it, and the account still holds it —
		// the authorization chain, not just the account row.
		roles := evalJSON(t, ctx, sbx, "shop",
			`print(db.runCommand({usersInfo:{user:"app",db:"shop"},showPrivileges:true}).users[0].inheritedPrivileges.length)`)
		if roles == "0" {
			t.Errorf("inherited privileges = %s, want the restored role's privileges", roles)
		}
	})

	t.Run("a dangling role reference fails the drill", func(t *testing.T) {
		sbx := freshSandbox(t, ctx, provider)
		_, err := runner.Provision(ctx, &adapter.ProvisionRequest{
			Source:  adapter.ProvisionSource{Kind: "mongodump_with_users", Path: fixtures["crossdb"]},
			Sandbox: adapter.SandboxInfo{ScratchDir: sbx.ScratchDir()},
			Options: map[string]string{"database": "crossdb"},
		}, sbx)
		var aerr *adapter.Error
		if err == nil || !errors.As(err, &aerr) || aerr.Code != "restore_failed" {
			t.Fatalf("provision error = %v, want restore_failed from the orphaned-role gate", err)
		}
		if !strings.Contains(aerr.Message, "reference roles that do not exist") {
			t.Errorf("message = %q, want the orphaned-role verdict", aerr.Message)
		}
	})

	t.Run("an archive without accounts fails the drill", func(t *testing.T) {
		sbx := freshSandbox(t, ctx, provider)
		_, err := runner.Provision(ctx, &adapter.ProvisionRequest{
			Source:  adapter.ProvisionSource{Kind: "mongodump_with_users", Path: fixtures["plain"]},
			Sandbox: adapter.SandboxInfo{ScratchDir: sbx.ScratchDir()},
			Options: map[string]string{"database": "shop"},
		}, sbx)
		var aerr *adapter.Error
		if err == nil || !errors.As(err, &aerr) || aerr.Code != "restore_failed" {
			t.Fatalf("provision error = %v, want restore_failed — declaring the kind must not pass on a plain archive", err)
		}
	})
}

// TestOplogDrillEndToEnd reproduces the consistency half of issue #90 and
// proves the fix. The race is made deterministic with a server fail point:
// the dump is blocked after it has copied shop.orders, a write lands in
// that collection while the oplog window is still open, and the block is
// released. The archive therefore carries an oplog entry whose effect is
// absent from the collection copy — exactly the state --oplog exists for.
func TestOplogDrillEndToEnd(t *testing.T) {
	requireStartableEngine(t)
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Minute)
	defer cancel()

	buildAdapterOnPath(t, ctx)
	provider := docker.New(nil)
	archive := makeOplogFixture(t, ctx, provider)

	runner, err := adapter.New("mongodb", nil, nil)
	if err != nil {
		t.Fatalf("resolve adapter: %v", err)
	}

	t.Run("kind mongodump loses the write issued during the dump", func(t *testing.T) {
		sbx := freshSandbox(t, ctx, provider)
		if _, err := runner.Provision(ctx, &adapter.ProvisionRequest{
			Source:  adapter.ProvisionSource{Kind: "mongodump", Path: archive},
			Sandbox: adapter.SandboxInfo{ScratchDir: sbx.ScratchDir()},
			Options: map[string]string{"database": "shop"},
		}, sbx); err != nil {
			t.Fatalf("provision: %v", err)
		}
		if got := evalJSON(t, ctx, sbx, "shop", "print(db.orders.countDocuments({late:true}))"); got != "0" {
			t.Errorf("late documents = %s, want 0 — the premise of #90: the captured oplog is ignored", got)
		}
	})

	t.Run("kind mongodump_with_oplog replays it", func(t *testing.T) {
		sbx := freshSandbox(t, ctx, provider)
		if _, err := runner.Provision(ctx, &adapter.ProvisionRequest{
			Source:  adapter.ProvisionSource{Kind: "mongodump_with_oplog", Path: archive},
			Sandbox: adapter.SandboxInfo{ScratchDir: sbx.ScratchDir()},
			Options: map[string]string{"database": "shop"},
		}, sbx); err != nil {
			t.Fatalf("provision: %v", err)
		}
		if got := evalJSON(t, ctx, sbx, "shop", "print(db.orders.countDocuments({late:true}))"); got != "1" {
			t.Errorf("late documents = %s, want 1 — the replay must roll the window forward", got)
		}
	})

	t.Run("an archive without an oplog fails the drill", func(t *testing.T) {
		plain := filepath.Join(t.TempDir(), "plain.archive")
		makePlainArchive(t, ctx, provider, plain)
		sbx := freshSandbox(t, ctx, provider)
		_, err := runner.Provision(ctx, &adapter.ProvisionRequest{
			Source:  adapter.ProvisionSource{Kind: "mongodump_with_oplog", Path: plain},
			Sandbox: adapter.SandboxInfo{ScratchDir: sbx.ScratchDir()},
			Options: map[string]string{"database": "shop"},
		}, sbx)
		var aerr *adapter.Error
		if err == nil || !errors.As(err, &aerr) || aerr.Code != "restore_failed" {
			t.Fatalf("provision error = %v, want restore_failed — declaring the kind must not pass without an oplog", err)
		}
	})
}

// userCountJS counts the accounts of the connected database.
const userCountJS = `print(db.runCommand({usersInfo:1}).users.length)`

func freshSandbox(t *testing.T, ctx context.Context, provider *docker.Provider) *docker.Sandbox {
	t.Helper()
	sbx, err := provider.Create(ctx, sandboxParams(t))
	if err != nil {
		t.Fatalf("create sandbox: %v", err)
	}
	t.Cleanup(func() { destroy(t, sbx) })
	return sbx
}

// evalJSON runs one mongosh expression in the sandbox and returns its
// trimmed output.
func evalJSON(t *testing.T, ctx context.Context, sbx *docker.Sandbox, database, js string) string {
	t.Helper()
	out, err := sbx.Exec(ctx, sandbox.ExecRequest{
		Argv: []string{"mongosh", "--quiet", "--norc", "--host", "127.0.0.1", "--port", "27017",
			database, "--eval", js},
	})
	if err != nil || out.ExitCode != 0 {
		t.Fatalf("eval %q: %v (exit %d, stderr %s)", js, err, out.ExitCode, out.Stderr)
	}
	return strings.TrimSpace(string(out.Stdout))
}

// replicaSetParams starts mongod as a single-node replica set with test
// commands enabled: --oplog dumps require a replica set, and the fail
// point that makes the race deterministic requires enableTestCommands.
// This is the fixture engine, never a drill sandbox.
func replicaSetParams(t *testing.T) map[string]string {
	return map[string]string{
		"image":   verifiedImage(t),
		"command": "mongod --replSet rs0 --bind_ip_all --setParameter enableTestCommands=1",
	}
}

func startReplicaSet(t *testing.T, ctx context.Context, provider *docker.Provider) *docker.Sandbox {
	t.Helper()
	seed, err := provider.Create(ctx, replicaSetParams(t))
	if err != nil {
		t.Fatalf("create seed sandbox: %v", err)
	}
	t.Cleanup(func() { destroy(t, seed) })
	awaitReady(t, ctx, seed)
	mustExec(t, ctx, seed, "mongosh", "--quiet", "--norc", "--host", "127.0.0.1", "admin",
		"--eval", `rs.initiate({_id:"rs0",members:[{_id:0,host:"127.0.0.1:27017"}]})`)
	deadline := time.Now().Add(2 * time.Minute)
	for {
		out, err := seed.Exec(ctx, sandbox.ExecRequest{
			Argv: []string{"mongosh", "--quiet", "--norc", "--host", "127.0.0.1", "admin",
				"--eval", "print(db.hello().isWritablePrimary)"},
		})
		if err == nil && out.ExitCode == 0 && strings.TrimSpace(string(out.Stdout)) == "true" {
			return seed
		}
		if time.Now().After(deadline) {
			t.Fatal("seed replica set never elected a primary")
		}
		time.Sleep(500 * time.Millisecond)
	}
}

// makeAccountFixtures seeds a database with an application account, a
// custom role, and a second database whose account holds a role defined in
// admin — the reference a single-database archive cannot carry. It returns
// three archives: plain, with accounts, and the cross-database one.
func makeAccountFixtures(t *testing.T, ctx context.Context, provider *docker.Provider) map[string]string {
	t.Helper()
	seed, err := provider.Create(ctx, sandboxParams(t))
	if err != nil {
		t.Fatalf("create seed sandbox: %v", err)
	}
	defer destroy(t, seed)
	awaitReady(t, ctx, seed)

	seedJS := `db.getSiblingDB("shop").orders.insertMany([{_id:1},{_id:2}]);
db.getSiblingDB("shop").createRole({role:"orders_reader",privileges:[{resource:{db:"shop",collection:"orders"},actions:["find"]}],roles:[]});
db.getSiblingDB("shop").createUser({user:"app",pwd:"AppSeed!OnlyInSandbox1",roles:["orders_reader"]});
db.getSiblingDB("admin").createRole({role:"global_reader",privileges:[{resource:{db:"",collection:""},actions:["find"]}],roles:[]});
db.getSiblingDB("crossdb").reports.insertOne({_id:1});
db.getSiblingDB("crossdb").createUser({user:"reader",pwd:"XSeed!OnlyInSandbox1",roles:[{role:"global_reader",db:"admin"}]});`
	mustExec(t, ctx, seed, "mongosh", "--quiet", "--norc", "--host", "127.0.0.1", "admin", "--eval", seedJS)
	mustExec(t, ctx, seed, "mongodump", "--host", "127.0.0.1", "--db", "shop", "--archive=/tmp/plain.archive")
	mustExec(t, ctx, seed, "mongodump", "--host", "127.0.0.1", "--db", "shop",
		"--dumpDbUsersAndRoles", "--archive=/tmp/users.archive")
	mustExec(t, ctx, seed, "mongodump", "--host", "127.0.0.1", "--db", "crossdb",
		"--dumpDbUsersAndRoles", "--archive=/tmp/crossdb.archive")

	dir := t.TempDir()
	out := map[string]string{}
	for _, name := range []string{"plain", "users", "crossdb"} {
		dest := filepath.Join(dir, name+".archive")
		copyOut(t, ctx, seed, "/tmp/"+name+".archive", dest)
		out[name] = dest
	}
	return out
}

// makePlainArchive takes a full archive with no oplog, for the negative
// half of the oplog drill.
func makePlainArchive(t *testing.T, ctx context.Context, provider *docker.Provider, dest string) {
	t.Helper()
	seed, err := provider.Create(ctx, sandboxParams(t))
	if err != nil {
		t.Fatalf("create seed sandbox: %v", err)
	}
	defer destroy(t, seed)
	awaitReady(t, ctx, seed)
	mustExec(t, ctx, seed, "mongosh", "--quiet", "--norc", "--host", "127.0.0.1", "shop",
		"--eval", "db.orders.insertOne({_id:1})")
	mustExec(t, ctx, seed, "mongodump", "--host", "127.0.0.1", "--archive=/tmp/plain.archive")
	copyOut(t, ctx, seed, "/tmp/plain.archive", dest)
}

// makeOplogFixture produces the archive at the heart of this test: a full
// --oplog dump whose captured window contains a write the collection copy
// does not. A server fail point holds the dump on a later collection
// (zzpad sorts after shop) while the write lands, which is what makes the
// race a fact instead of a coin flip.
//
// The fail point is waitAfterCommandFinishesExecution, which blocks until
// it is switched off and is registered in every listed version. Its
// predecessor here, waitInFindBeforeMakingBatch, is registered in 7.0 and
// not in 8.0 — verified by reading each mongod binary's fail-point
// registrations, after the 8.0 server answered "waitInFindBeforeMakingBatch
// not found".
func makeOplogFixture(t *testing.T, ctx context.Context, provider *docker.Provider) string {
	t.Helper()
	seed := startReplicaSet(t, ctx, provider)

	mustExec(t, ctx, seed, "mongosh", "--quiet", "--norc", "--host", "127.0.0.1", "admin", "--eval",
		`db.getSiblingDB("shop").orders.insertMany([{_id:1},{_id:2}]);
db.getSiblingDB("zzpad").big.insertMany(Array.from({length:2000},(_,i)=>({i:i})));`)
	mustExec(t, ctx, seed, "mongosh", "--quiet", "--norc", "--host", "127.0.0.1", "admin", "--eval",
		`db.runCommand({configureFailPoint:"waitAfterCommandFinishesExecution",mode:"alwaysOn",`+
			`data:{ns:"zzpad.big",commands:["find"]}})`)

	// mongodump runs detached; the shell returns while it keeps going, the
	// same pattern the mssql adapter uses to start its engine.
	mustExec(t, ctx, seed, "sh", "-c",
		"nohup mongodump --host 127.0.0.1 --oplog --numParallelCollections=1 "+
			"--archive=/tmp/race.archive >/tmp/race.log 2>&1 &")
	awaitLog(t, ctx, seed, "done dumping `shop.orders`", "the dump never reached shop.orders")

	// The dump has copied shop.orders and is now blocked on zzpad.big:
	// this write can only reach the restore through the oplog.
	mustExec(t, ctx, seed, "mongosh", "--quiet", "--norc", "--host", "127.0.0.1", "shop",
		"--eval", "db.orders.insertOne({_id:999,late:true})")
	mustExec(t, ctx, seed, "mongosh", "--quiet", "--norc", "--host", "127.0.0.1", "admin", "--eval",
		`db.runCommand({configureFailPoint:"waitAfterCommandFinishesExecution",mode:"off"})`)
	awaitLog(t, ctx, seed, "oplog entr", "the dump never wrote its captured oplog")

	dest := filepath.Join(t.TempDir(), "race.archive")
	copyOut(t, ctx, seed, "/tmp/race.archive", dest)
	return dest
}

// awaitLog waits for a marker in the detached dump's log.
func awaitLog(t *testing.T, ctx context.Context, sbx *docker.Sandbox, marker, whatFailed string) {
	t.Helper()
	deadline := time.Now().Add(2 * time.Minute)
	for {
		out, err := sbx.Exec(ctx, sandbox.ExecRequest{Argv: []string{"cat", "/tmp/race.log"}})
		if err == nil && strings.Contains(string(out.Stdout), marker) {
			return
		}
		if time.Now().After(deadline) {
			t.Fatalf("%s (log: %s)", whatFailed, out.Stdout)
		}
		time.Sleep(250 * time.Millisecond)
	}
}

// copyOut pulls a fixture out of the seed container; the provider
// deliberately has no get-file verb, so this is harness work done with the
// CLI.
func copyOut(t *testing.T, ctx context.Context, sbx *docker.Sandbox, containerPath, dest string) {
	t.Helper()
	if out, err := exec.CommandContext(ctx, "docker", "cp", sbx.ID()+":"+containerPath, dest).CombinedOutput(); err != nil {
		t.Fatalf("extract fixture: %v: %s", err, out)
	}
}
