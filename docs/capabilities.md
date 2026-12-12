# Probavi capabilities manifest

`docs/capabilities.json` is the machine-readable statement of what Probavi
can do **in this repository, today**. It is generated from the code that
implements each capability and committed to the tree, so consumers that
vendor this repository — a git submodule, a release tarball — read it
without a build step.

This document is normative for the file's contract. The specifications it
points at (`adapter-protocol.md`, `evidence-schema.md`, `notifications.md`,
`evidence-push.md`, `i18n.md`, `sandbox-bare-host.md`) remain normative for
the things they describe; on any disagreement, those documents win.

---

## 1. What the file guarantees

1. **Only what ships.** Every entry is implemented in this repository and
   exercised by its CI. Planned work lives in `ROADMAP.md` and never
   appears here. Nothing from the commercial layer appears here.

2. **Generated, never hand-written.** A CI gate regenerates the file and
   fails on any difference, so a capability cannot ship without appearing
   here, and an entry cannot outlive its implementation. Do not edit it;
   edits are overwritten.

3. **Verified, not "supported".** `adapters[].verified` lists the engine
   versions and images this repository's integration suite actually
   restores from — the suite reads those images from the same manifests,
   so a listed version is one CI exercises. An engine that ships as a
   library rather than as an image carries `engine_artifact` beside
   `image`: the base is what CI pulls, the artifact is the engine itself,
   and the version is held against the artifact. Render it as *"verified
   against PostgreSQL 16"*. Do **not** render it as a supported-version
   range: this project makes no such claim, and inventing one is exactly
   the drift this file exists to prevent. How versions get on the list,
   and when CI re-earns each of them, is normative in
   [`engine-versions.md`](engine-versions.md).

4. **Deterministic.** No timestamps, no build metadata, no version stamp.
   The bytes change when a capability changes and at no other time.

5. **Every field is always present.** An absent optional value is `null`,
   never an omitted key, so a consumer never has to distinguish "missing"
   from "unknown".

6. **Scope.** The file describes this repository. Third-party adapters and
   sandbox providers live elsewhere and are outside it.

## 2. Versioning

The `schema` field carries `probavi-capabilities/N`, versioned
independently of the binary — exactly as `probavi-adapter/N`,
`probavi-evidence/N`, `probavi-notification/N`, and
`probavi-evidence-push/N` are.

- Within a version, fields may be **added**, and entries may appear or
  disappear. That is not a breaking change: capabilities change, and
  reporting that is the file's purpose.
- Removing or renaming a field, or changing a field's meaning or the
  vocabulary of its values, requires a **new version**.

Parse defensively: ignore unknown fields, and treat an unexpected `schema`
value as unreadable rather than guessing.

## 3. How to read it

- **`project.status`** is the project's overall maturity. At `pre-alpha`,
  nothing in the file may be presented as production-ready.
- **`status`**, on every entry, is one of `experimental`, `beta`,
  `stable`. While the project is pre-alpha everything is `experimental`;
  `beta` and `stable` exist so the vocabulary is defined before it is
  earned.
- **`adapters[].engine`** carries two facts that are not interchangeable.
  `engine.id` is what the adapter's probe declares — `postgresql`,
  `sqlserver`, `etcd` — and is the value to match on. `engine.name` is the
  engine's display name and is the value to show. A manifest whose
  `engine_name` repeats the probe's id is a build failure, with one
  exception for `etcd`, whose name really is spelled that way. Neither is
  the adapter's own id: an evidence record identifies what performed a
  restore by `adapter.name` (`postgres`, `mssql`), which this file
  publishes as `adapters[].id`.

- **`adapters[].since`** is the release in which this repository first
  shipped that adapter, or `null` while it has not been released yet. It
  dates the **adapter**, not the engine: where an engine was already
  restorable through a different adapter, the earlier coverage is recorded
  in the adapter's README and the field still carries the later release.
  Render it as *"in every release since 0.7.0"* — never as *"supported
  since"*, which is the same widening `verified` is protected from.
- **`adapters[].verified_checks`** lists the built-in checks that read
  the restored data — `table_exists`, `row_count`, `freshness` — which
  this repository's integration suite runs on that adapter, against its
  baseline image, to a pass. It is read the way `verified` is: a kind
  absent here has not been shown to work on this adapter, which is not a
  statement that it cannot, and a kind present is *"verified on"*, never
  *"supported by"*. The remaining built-ins are not listed because they
  do not vary by adapter: `service_healthy` asks the adapter's own
  healthcheck, and `baseline` asks the `row_count` question through
  `row_count`'s statement (adapter protocol §6.1.1), so it runs wherever
  `row_count` does. One kind reaches past its own result: a record
  carries `backup.newest_data_at` only from a drill that ran `freshness`
  (evidence schema §3), so this list is also where a reader learns on
  which adapters a drill can be expected to fill that field.
- **`sandbox_providers[].facts`** says which of the facts
  `sandbox-providers.md` §6.1 asks for this provider puts into a record:
  `image_digest` is `sandbox.image_digest`, and `memory_bytes` and
  `cpus_milli` are the two members of `sandbox.resources`. Unlike
  `verified_checks`, it is exact in both directions. `false` means the
  provider never fills that field: every record it writes carries null
  there. `true` means the provider reads the value back from its runtime
  after creating the sandbox and records what it read — and a record can
  still carry null, which from such a provider means that nothing was
  applied (no limit configured, so the sandbox took what its host had) or
  that the runtime did not answer on that occasion. `true` is never a
  promise about one record: §6.1 makes null an acceptable answer from any
  provider, and no drill fails over one. What the declaration settles is
  the reading of a null: *this provider cannot say* and *this drill had
  nothing to report* are told apart here, not guessed.
- **`non_goals`** is normative in the negative. Those statements must
  never be contradicted, softened, or presented as roadmap items.
- **Ordering** is stable. Adapters are discovered on the filesystem and
  sorted by `id`; the declared registries (sandbox providers, checks, CLI
  commands) keep their documentation order, which carries meaning a
  lexicographic sort would destroy.
- **Paths** (`docs`, `spec`, `schema`) are repository-relative; a trailing
  slash marks a directory. The generator fails if any of them is missing,
  so they are never dead links.
- **`contracts`** carries the five independently versioned contracts this build implements. A contract that is governed but not yet implemented is absent: the manifest states what ships (§2).
  `evidence_schema.readable_versions` is every version the verifier
  accepts, which is broader than the one version it writes, and
  `backup_manifest.readable_versions` is every version of that file the
  core reads. Read the second before telling a backup job to move: the
  other party to that contract is outside this repository, and the older
  shape stays right for a job with nothing to count.
- **`checks[].kind`** is `builtin` (selected with the `builtin` key in
  drill config) or `sql` (the user-defined assertion).
- **`cli.commands[].exit_codes`** is the cron/CI contract. It is the
  authoritative list: it comes from the same table the binary dispatches
  from.

## 4. Where the facts come from

Nothing in the file is written twice. Each fact is read from the registry
that also drives the behavior, so the two cannot disagree:

| Section | Source of truth |
| --- | --- |
| `adapters[]` identity, versions, source kinds, `pitr` | each adapter's `testdata/probe_response.golden`, written from the live probe by its own test |
| `adapters[]` display names, maturity, `since`, `verified`, `conformance_verified` | `adapters/<id>/adapter.json`; the integration suite restores from the image it lists, the conformance suite iterates the adapters that declare it, and `since` is held to `CHANGELOG.md` by a gate in `internal/docs` |
| `adapters[].verified_checks` | `adapters/<id>/adapter.json`. The adapter's integration suite reads the list through `capabilities.HoldVerifiedChecks` and holds its run of the built-ins to it: it fails on a listed kind it has no fixture for, and on an unlisted kind it ran to a pass. A `freshness` pass counts only where it read an instant, because that instant is what reaches `backup.newest_data_at`. A unit test fails any adapter whose integration suite runs one of the three without calling the hold. A kind the probe declares a statement for (adapter protocol §6.1.1) must be listed, because a statement nobody exercises is a claim about the engine that CI never checked |
| `sandbox_providers[]` | the `Descriptor` in each provider package — the same value the provider resolves drill-config parameters through |
| `sandbox_providers[].facts` | the `Descriptor`'s `Facts`, its declaration of the §6.1 facts the provider fills, held by the provider's own tests in both directions. Its unit tests run `sandbox.HoldUnfilledFacts` over every answer they fabricate, which fails on a fact declared `false` that came back with a value — the half no live run can prove, since a value that never appears there may still appear elsewhere. Its integration suite creates a sandbox with `memory` and `cpus` set and runs `sandbox.HoldFacts`, which also fails on a fact declared `true` that came back null. A unit test fails any provider whose unit tests or integration suite do not call their hold |
| `checks[]` | `config.CheckKinds()`, the vocabulary gate config validation resolves every check against |
| `cli` | `internal/cli`, the table `cmd/probavi` dispatches from |
| `notifications` | `internal/notify` constants and `config.NotifyOutcomes()` |
| `locales` | the embedded catalogs in `internal/i18n/locales/`, plus the canonical source language |
| `contracts` | the frozen version constants of `internal/adapter`, `internal/evidence`, `internal/notify`, `internal/push`, `internal/manifest` |
| `project`, `non_goals` | declared in `internal/capabilities` — a maturity judgement and a set of things no code implements are the only facts here that no registry can hold |

The generator refuses to produce a file when these disagree: an adapter
whose probe declares a source kind its manifest does not name, a manifest
whose engine version does not appear in the image CI pulls — or in the
artifact it fetches, where the engine ships as a library — a `docs` path
that no longer exists, an unknown maturity value, a `verified_checks`
entry that is not one of the three listable built-ins — each is a build
failure, not a silently wrong claim.

## 5. Non-goals, restated

These are the entries of `non_goals`, by id, and they are binding on
anything that republishes this file:

- `backup_engine` — Probavi **takes no backups**. It verifies backups
  produced by other tools, which are its foundation, never its
  competitors.
- `scheduler` — Probavi ships **no scheduler** and no daemon of its own.
  Drills run from cron or a systemd timer.
- `database_host_daemon` — Probavi runs **no agent on database hosts**.
- `secrets_management` — Probavi **manages no secrets** beyond reading
  credentials for the duration of one drill.
- `telemetry` — Probavi has **no telemetry** and never phones home.
- `web_ui` — Probavi ships **no web interface**.

The statements themselves live in `internal/capabilities`; a test pins
every id above to that list, so an entry cannot be added or dropped on
one side alone.

## 6. Regenerating

```sh
go generate ./...        # rewrites docs/capabilities.json and the generated README blocks
```

The same command rewrites two blocks of `README.md`, each delimited by HTML
comments: the engine table between `<!-- capabilities:engines:start -->` and
`<!-- capabilities:engines:end -->`, and the row of engine badges between
`<!-- capabilities:engine-badges:start -->` and
`<!-- capabilities:engine-badges:end -->`. Both are generated **from this
file**, not from the code: the repository's own README is a consumer of the
manifest on the same terms as any other, and so cannot state an engine, a
version, a release or a source kind the manifest does not carry.

The badge row also goes into every translation of the README, which carry
the same markers — it names engines and links to adapters, and none of that
is language-dependent. The table stays in the English README alone. Both
blocks sit outside the translated spans, so regenerating them never
invalidates a translation.

Run it in the same change as any new adapter, sandbox provider, built-in
check, CLI command or exit code, notification transport, locale catalog,
or contract version bump — and as any change to an adapter's verified
checks or a provider's declared facts. CI fails on any diff (AGENTS.md §5.8).

The machine-readable schema is `docs/schemas/capabilities/capabilities.json`,
validated against the committed file on every CI run by `internal/spec`.
