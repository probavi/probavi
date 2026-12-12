# Sandbox providers: what a provider must guarantee

`docs/sandbox-bare-host.md` is one provider's design spec. This document
is the general one: the rules every sandbox provider satisfies, gathered
from the five places they were spread across — the adapter protocol's §4,
`internal/sandbox/descriptor.go`, the `Provider` and `Sandbox` interfaces
in `internal/core`, `AGENTS.md` §2.2, and the three providers that ship.

It exists because a fourth provider has nothing general to be written
against. The bare-host provider was required to be spec-first and got a
spec of its own; the next one would either repeat that document's
provider-specific reasoning or invent the general rules again, and the
second is how a guarantee quietly changes.

The asymmetry with the other pluggable axis is the thing to hold on to.
**An adapter is an external process anyone can write, own and version; a
sandbox provider is core Go, for the life of the project.** The three that
ship measure 446, 587 and 608 lines against 895, 972 and 958 lines of unit
tests, an integration suite each, and a dedicated setup block in the
pull-request workflow. That is the cost a fourth inherits before it
restores anything, and it is why the bar below is where it is.

---

## 1. What a sandbox is, and what the core asks of it

One disposable runtime, for one drill, destroyed afterwards — guaranteed.
The core asks for exactly that and nothing more. Two interfaces say so,
and they are deliberately small:

```go
type Provider interface {
    Create(ctx context.Context, params map[string]string) (Sandbox, error)
    SweepOrphans(ctx context.Context) ([]string, error)
}

type Sandbox interface {
    adapter.SandboxVerbs           // Exec and PutFile
    ID() string
    ScratchDir() string
    Destroy(ctx context.Context) error
}
```

What is **not** there is the point. The core never asks a provider what
engine it is running, what a backup is, what a restore means, or whether
the drill passed. A provider that needs to know any of those is the wrong
shape, and the same rule that governs adapters applies here: engine
knowledge in `internal/` is a mistake (`AGENTS.md` §2.1).

"Pluggable" means the core never learns which runtime it got. It does not
mean a provider can live outside this repository: `cmd/probavi/run.go`
resolves a configured provider name through a switch over concrete
constructors, and `internal/sandbox/registry` holds the descriptions the
CLI and the capabilities generator both read. A provider is chosen by
name from a fixed list.

## 2. The two verbs

A sandbox implements `exec` and `put_file`, defined normatively in
[`adapter-protocol.md`](adapter-protocol.md) §4. A provider owns the
mechanics; the core owns the rules.

**`exec`** runs `argv` directly, with no shell. The provider captures
stdout and stderr, **each capped at 256 KiB before encoding**, and reports
`truncated` when either capture hit the cap. A non-zero exit code is not a
failed call — it is a result the adapter inspects — so a provider must
report the code rather than turning it into an error. The core enforces
`timeout_seconds` and measures `duration_seconds`; a provider that
measures its own would be reporting a different number into a signed
record.

**`put_file`** copies one host file into the sandbox. **The containment
rule is the core's, not the provider's**: only source paths belonging to
the drill's configured backup source are permitted, and belonging is
decided by resolving the path with every symlink component followed —
never by comparing strings. A provider therefore receives a path the core
has already vetted, and must not widen it: no path expansion of its own,
no globbing, no following a component the core did not resolve.

One residual is stated rather than implied, and it belongs to both sides:
the core resolves the path and the provider then opens it again, so a
process able to write inside the backup source could swap a component
between the two calls. It is bounded by what such a process can do anyway
— the backup being restored is in that same tree — and closing it means
handing the open file to the provider instead of its path.

New verbs require a protocol version bump. A provider may not invent a
side channel to make one unnecessary.

## 3. Cleanup is the load-bearing promise

A sandbox holds a restored copy of **production data**. Everything else in
this document is secondary to it going away.

Three mechanisms, and a provider states each one in its descriptor:

1. **Forced teardown on every path.** `ForcedTeardown` is true for all
   three shipped providers, and a new one that cannot say the same is not
   ready. Destruction runs on failure paths too — `defer` plus a context
   timeout — because the paths where a drill fails are exactly the paths
   where data is most likely to be left behind.
2. **An orphan sweep.** A drill host that crashes leaves a sandbox nobody
   will destroy. `SweepOrphans` reclaims them on startup, and a provider
   must be able to recognise its own leftovers without mistaking a
   concurrent drill's sandbox for one: label what you create, and scope
   the sweep by owner.
3. **An external backstop, where one exists.** `ExternalBackstop`
   describes cleanup that survives the drill host dying outright. Not
   every runtime offers one; a provider that has none says so rather than
   leaving the field to be read as an oversight.

`Destroy` is idempotent. It is called on a sandbox that may be partially
created, already gone, or in a state the provider did not expect, and
"already destroyed" is a success.

## 4. Isolation, and the defaults other decisions lean on

`Isolation` in the descriptor states what an operator must know before
pointing a provider at restored production data. Two of its fields are not
negotiable.

**No published ports. Ever.** `PublishedPorts` is false for every
provider, by design (`AGENTS.md` §3.3), and it is not a default an
operator may override — the parameter to do it does not exist. Several
adapters lean on this: SQL Server's documented public `sa` constant,
PostgreSQL's `pg_hba` trust overwrite, MySQL's empty root password are all
acceptable **only** because nothing outside the sandbox can reach the
engine. A provider that could publish a port would invalidate those
adapters rather than merely relax itself.

**A stated network default.** `NetworkDefault` is the network the sandbox
joins unless configured otherwise — `none` for the docker provider. A
provider that does not control networking says so; the k8s provider has no
pod-level equivalent of `--network none`, and that gap is documented
rather than papered over, which is part of why it is still `experimental`.

`Storage` describes where restored data lives and how it goes away, in the
operator's terms — "container filesystem and anonymous volumes, removed
with the container", "pod filesystem, deleted with the Job", "per-drill
workspace under the workspace root, mode 0700, deleted (not shredded) at
teardown". Note the last one says *deleted, not shredded*: a residual
stated plainly is worth more than a guarantee nobody can keep.

### 4.1 The drill host is not a target without a boundary

The drill host holds the ed25519 signing key, the append-only evidence
log, and the configuration whose bytes `drill.config_hash` signs. A
restored backup is a database started from an artifact the drill exists
to be suspicious of. **Decided 2026-09-30: no provider may place restored
production data on the drill host without an isolation boundary between
the two.**

First, what is already true, because the rule is easy to misread as
stricter than it is. The docker provider drives a *local* daemon unless
`DOCKER_HOST` says otherwise, and that is the README's first example — so
the commonest deployment already puts the restored copy on the drill host.
That is not what this rule forbids, and §4's defaults are why: the
restored engine sits inside a container, on `none` networking, with no
published ports, ephemeral storage and forced teardown. Until now nothing
said that the boundary is *the reason* that arrangement is acceptable.
This section says it.

What the rule forbids is the combination with no boundary at all: a
provider that starts the engine as an ordinary process on the drill host,
beside the key. `systemd-nspawn` and Incus/LXD are unaffected — a
namespace boundary is a boundary. A plain local systemd provider is not,
and the ROADMAP's catalog records it as refused for this reason rather
than as a backlog entry.

**One residual, and no gate for it.** The bare-host provider has no
isolation boundary by design, and its target is an environment variable:
`PROBAVI_SSH_TARGET=drill@localhost` is the forbidden arrangement, one
variable away. No mechanical check separates it from the permitted one.
This repository's own integration suite is the proof — it exercises that
provider against `127.0.0.1`, deliberately, because a second machine is
not available to it, and a CI runner holds a throwaway key and no
production data. A refusal of loopback targets would refuse that suite
while an operator's `drill@backup-box` that happens to resolve home would
sail through. So the rule lives where the operator meets it: in the
provider's published constraints, in `docs/sandbox-bare-host.md` §1's
premise, and here.

## 5. The descriptor is the only place a parameter may be declared

Every provider resolves each configured parameter through
`Descriptor.Lookup` and **rejects what the descriptor does not list**, so
a parameter cannot be honoured without being declared. That is what lets
the generated capabilities manifest state the parameter surface and the
isolation properties without a second, hand-maintained list — the same
manifest-drives-the-claim design the adapters use.

Two consequences bind a new provider.

**Undeclared is unsupported.** A provider that quietly honours a key its
descriptor does not carry has published a capability outside the manifest,
which is exactly the drift `docs/capabilities.md` exists to prevent.

**An endpoint is not a parameter.** `sandbox.params` is copied into the
signed evidence record **verbatim and unfiltered** — the redactor covers
adapter-originated strings, and nothing inspects a parameter value. The
rule holds today because no descriptor declares an endpoint: the docker
daemon comes from `DOCKER_HOST`, the cluster from `KUBECONFIG`, the bare
host from `PROBAVI_SSH_TARGET`, all environment-only. Most candidate
providers address a remote system by name, so each of them meets this
first: either the endpoint stays in the environment as it does for all
three, or the descriptor gate learns to refuse a parameter that carries
one. **It has.** `internal/sandbox/registry` reads every shipped
descriptor and fails the build gate on a declared parameter whose name
carries an endpoint word — `host`, `endpoint`, `url`, `socket`, `target`
and their kind — matched as whole segments of the key, so `keyspace` and
`network` are unaffected while `repo.host` and `daemon_socket` are not.
Before that gate, a provider declaring `host` would have compiled,
validated, and signed it.

The word list is where the conversation has to happen. A provider that
genuinely needs an endpoint in configuration cannot acquire one quietly:
it removes a word from that list and says why, in a pull request, which
is what the door above asks to happen before such a provider exists
rather than during it.

Credentials are not parameters either, for the same reason and more
sharply: no provider accepts a secret through config, and the same gate
refuses a declared parameter named like one.

**What that gate cannot reach, stated rather than implied:** it reads
what a *provider declares*, not what an *operator writes*. The `env.`
family accepts any key, so `env.PGPASSWORD` is a value an operator can
put into `sandbox.params` and therefore into a signed record. No
inspection distinguishes that from an ordinary string, which is why the
rule is stated where the operator writes it — `docs/drill-config.md` §3.4
— rather than enforced here.

## 6. What a record may say about a sandbox

`sandbox.params` records the values **as written in the drill
configuration**. A record therefore states what was *requested*, never
what ran.

### 6.1 What a provider must answer about what it ran

`probavi-evidence/3` closes half of that gap, and it does so by asking
providers a question they were not asked before. A provider MUST be able
to report, after a sandbox exists:

| What | Reported as | When it is null |
|---|---|---|
| The engine image actually run | `sha256:<64 lowercase hex>`, the registry digest the image reference resolved to | There is no image (a bare host), the runtime cannot be asked for one, or it holds no registry digest for the image (one built or loaded locally) |
| The memory limit actually applied | bytes | The provider cannot read back what it set, or nothing was applied |
| The CPU limit actually applied | thousandths of a CPU | The same |

Three rules hold this honest, and each exists because the alternative
would be worse than the missing value.

**A provider reports what it read back, never what it was asked for.**
Echoing the request would turn `sandbox.params` into evidence by copying
it under a different name, which is the exact confusion this section
opens by warning about. A provider that cannot read back a limit reports
null. *Read back* means the runtime's own state once the sandbox exists —
a container's host configuration as the daemon holds it, a pod as the
API server stores it after admission — and never the values the provider
handed in. The two can differ, which is the point of asking: a
`LimitRange` default or a mutating webhook changes a pod between what
the provider wrote and what the kubelet enforces.

**Null is always an acceptable answer, and never fails a drill.** A
Kubernetes Job without limits takes what the node has; a rootless runtime
may accept a cap and drop it; a bare host has no image at all. A record
that says *I do not know* is worth more than one that says a number
nobody applied — the podman measurement in §7 is exactly this hazard,
where a cap the runtime accepted and silently dropped would have left a
signed record stating a limit that never held.

**The image digest identifies bytes, not a tag.** `sandbox.params.image`
holds `postgres:16`, which points at different bytes over time; the
digest is what makes a record say which engine performed the restore.
That completes the set `adapter.digest` and `env.probavi_digest` began.

**The digest is the registry's, and for a multi-platform tag it is the
index.** Decided 2026-12-10, after a measurement found one image
recorded three ways. On `redis:7.2.15`, docker with its classic image
store answered with the image's configuration digest; docker with the
containerd image store, and a Kubernetes node that pulled the image,
answered with the index digest; a node that received the image by import
answered with a digest of the archive it was imported from. Each is a
`sha256:` of bytes the runtime held, and only one of them can be compared
across providers and looked up: the digest the image reference resolved
to in its registry, which is what `image@sha256:…` pulls. A provider
reports that one, or null. What it names is the image as published — on
a multi-platform tag, the set of platform images rather than the one that
ran — and the record does not say which platform the sandbox ran on,
because `env.arch` is the drill host's.

This narrows what a provider reports; it does not change what the record
field means. `docs/evidence-schema.md` §3 defines `sandbox.image_digest`
as the `sha256:` of the engine image the sandbox ran, and a configuration
digest satisfies that definition: records written before this decision —
the docker provider wrote configuration digests on a classic image store
— remain conforming `probavi-evidence/3` records, and `env.probavi_version`
says which side of the decision wrote them.

**How the docker provider finds it.** The container's own image id
names one image three ways — the configuration digest on docker's
classic image store, the index digest on its containerd image store, a
bare hex under podman — so the provider asks the image instead. It
inspects the image by the reference the container recorded, keeps the
answer only if its id is still the container's, and reads `RepoDigests`,
keeping the entries in that reference's repository. A reference that
names a digest selects that digest, if the runtime holds it; otherwise a
single entry is the answer. Several entries arise two ways, measured
2026-12-12. Docker's classic store keeps every digest an image was ever
pulled by, so a tag pulled after its platform manifest leaves both, and
nothing in the store says which one the tag resolved to: the provider
reports null. Podman lists the platform manifest beside the index on an
ordinary pull by tag and, asked by that tag, names the platform manifest
as the image's `Digest`, so setting that entry aside leaves the index.
That is a measurement of podman rather than a contract with it — asked
by id instead, podman named the index for an image pulled long before —
so the podman workflow compares the provider's answer with the registry,
as the docker suite does.

One residual is stated rather than filtered. A node whose image was
imported rather than pulled — `ctr images import`, which is how kind
loads an image — names a digest of the archive in the same
`<repository>@sha256:` form a pulled image's takes, and the repository it
names (`import-<date>`) is a habit of the tool, not a contract. A provider
cannot tell that value from a registry digest and reports it, so an
operator who loads images by import gets digests no registry holds. The
Kubernetes integration suite therefore delivers its image through a
registry, so that the value CI observes is the one a cluster that pulls
would record, and compares that value with Docker Hub's — which is what
fails if the image ever arrives by import again.

The docker provider meets the same residual by two other roads, measured
2026-12-12. An image built locally is listed in `RepoDigests` under a
digest of the manifest the build wrote — on docker's containerd image
store, and under podman, which files it under `localhost/` — and podman
lists an image loaded from an archive under a digest of a manifest it
wrote on load, in the image's original repository. The provider reports
these as it reports a registry's, for the same reason. Docker's classic
store lists no digest for either, so the record is null there, as the
table above says; and the containerd store keeps the index digest
through `docker save` and `docker load`, so a loaded image is reported
correctly there.

**A provider declares which of the three it fills, in its descriptor
(§5).** The capabilities manifest publishes the declaration as
`sandbox_providers[].facts`, and the reader of a record needs it: without
it, a null says either *this provider cannot answer* or *this drill had
nothing to report*, and nothing published tells the two apart. Declaring
a fact unfilled is a promise that the provider never fills it; declaring
it filled is a promise that the provider reads it back, as the first
rule above requires. Each promise is held by a test — the unit tests for
the first, the integration suite for the second — so the declaration
cannot drift from what `Facts` does.

### 6.2 A parameter is configuration, never evidence of isolation

What `probavi-evidence/3` does **not** close is the other half of the gap
above. Recording what was *requested* is exactly right for an image or a
memory cap, and not obviously right for a parameter naming an isolation
class — `runtime: runsc`, `runtimeClassName: kata` — which an auditor
will read as a fact about the drill.

**Decided 2026-09-30, and it is the narrower of the two answers §7's door
offered: such a parameter is configuration and nothing more.** A
parameter of that kind may ship, and **no surface may describe it as
evidence of isolation** — not this document, not `docs/capabilities.json`,
not a README, not a report built on a record. What a record says about
isolation is what §6.1 asks a provider to read back, and an isolation
class is not in that set.

The other answer — the core reads the class back from the runtime and
records what it observed — was not taken, and the reason is worth keeping
because it may change. It would be a new record field, so
`probavi-evidence/4` and a spec change first, for a parameter nobody has
asked for yet: a one-way door taken early.

As first written, this paragraph gave a second reason: that only docker
could make the claim, because a Kubernetes pod's `runtimeClassName` is
read back out of the spec that requested it, which §6.1's first rule was
said to forbid. **That reason was withdrawn on 2026-12-10.** The first
rule forbids a provider repeating the values it handed in; a pod as the
API server stores it is the object after admission, which a mutating
webhook can change between what the provider wrote and what the kubelet
runs, and it is where the Kubernetes provider already reads its applied
limits from. Read that way, both providers can report a class, so the
condition this decision named for revisiting it — a runtime readable
back on both — now holds. The decision stands on the first reason alone,
and nothing in it needs undoing: a parameter documented as configuration
can gain a fact beside it without contradicting anything already signed.

**The parameter still owes the per-engine table.** An isolation class
changes the syscall surface an engine runs against, and
`docs/capabilities.md` forbids widening "verified against" into
"supports", so the shipping unit is the parameter plus a measured table of
which engines were exercised under it — never a blanket statement.

The provider id has the same property as a parameter, and the podman
measurement sharpened it: an operator running podman through its
docker-compatible shim gets records that read `provider: docker`, because
the id names the code path and not the runtime that answered it — the same
way a remote daemon over SSH already does. That question is no longer
waiting on a door; it stands on its own, as a catalog question needing a
demand signal rather than a schema one. The decision above does constrain
one of its two answers: recording the observed runtime would have to be
read back from the runtime as a §6.1 fact, never inferred from the
configured provider id.

## 7. Three doors, each answered before the provider that needs it

These are one-way doors. Each is to be answered in a spec change *before*
the first provider that needs it, not during it. **All three are now
answered**; what follows is each answer and where it is specified.

1. **Where a remote provider's endpoint lives** — §5. **Answered
   2026-09-30: the environment, as for all three shipped providers, and
   the descriptor gate grew the refusal that makes it true.** What the
   answer settles is not that an endpoint may never be configured — it is
   that acquiring one means removing a word from a named list, with a
   reason, in a pull request, rather than declaring a parameter nobody
   looks at. §5 states the gate and the one thing it cannot reach.
2. **What a sandbox parameter proves** — §6.2. **Answered 2026-09-30: a
   parameter naming an isolation class is documented as configuration and
   nothing more, and no surface may describe it as evidence of
   isolation.** The other branch — the core reads the class back and
   records what it observed — would be `probavi-evidence/4` for a claim
   only the docker side can honestly make; §6.2 states the reason and what
   would make it worth revisiting.
3. **Whether a drill may run on the host that signs its record** — §4.1.
   **Answered 2026-09-30: only behind an isolation boundary.** The
   question's premise needed correcting first — a local Docker daemon is
   the README's first example, so the restored copy already shares the
   drill host with the key in the commonest deployment, inside a
   container. The axis is therefore not which machine but which boundary,
   and the answer keeps the door shut in the only direction that cannot be
   undone: a provider starting the engine as an ordinary process beside
   the signing key may not ship. §4.1 states the rule and the one residual
   no gate can reach.

## 8. Shipping a provider

Two rate limits, and they belong to this document rather than to the
closed non-goals list:

- **At most one new sandbox provider per release cycle.**
- **None while a shipped provider is still `experimental`.** All three are
  today, and the gaps that keep them there are documented — the k8s
  provider has no pod-level equivalent of `--network none`; the bare-host
  provider has no container isolation at all.

A candidate also needs the demand signal Phase 2 asked for when it chose
between the second and third providers. "It would fit the contract" is not
one: the contract is satisfied by many runtimes nobody drills on.

What a provider ships with, all of it in the same pull request:

- a `Descriptor` declaring every parameter, the isolation properties,
  which §6.1 facts it fills, the constraints an operator must meet, and
  what CI verified it against;
- unit tests through an injected runner, on the scale the shipped
  providers set, running `sandbox.HoldUnfilledFacts` over the answers
  they fabricate (§6.1);
- an integration suite against the real runtime, behind the `integration`
  build tag, plus its setup in the pull-request workflow, running
  `sandbox.HoldFacts` on a sandbox created with `memory` and `cpus` set;
- `go generate ./...` in the same commit, so `docs/capabilities.json`
  states the new surface;
- a design document of its own where the provider's model differs enough
  to need one, as the bare-host provider's does.

## 9. What the core will not grow for a provider

- **Engine knowledge.** A provider that needs to know which engine is
  being restored is the wrong shape (§1).
- **`--privileged`, or a sysctl parameter.** Decided 2026-08-16: it would
  dissolve the zero-ingress isolation every signed record leans on. Db2
  remains documented out of reach on the docker provider for this reason.
- **Secrets in parameters.** §5.
- **A verb of its own.** §2.

A provider whose runtime needs one of these is not blocked by an omission;
it is outside the model, and the honest answer is to record it by name
with the reason — as `ROADMAP.md`'s provider catalogue does — rather than
to widen the contract until it fits.
