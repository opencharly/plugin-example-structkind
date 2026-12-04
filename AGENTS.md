# AGENTS.md — plugin-example-structkind

Standalone plugin repo for the `examplestructkind` capability
(`kind:examplestructkind`) — the reference structural kind-class plugin (F5). The
plugin is a Go module at `candy/plugin-example-structkind/` (module path
`github.com/opencharly/plugin-example-structkind/candy/plugin-example-structkind`);
the root `charly.yml` only declares `discover: candy` so the repo is a project
and its candy is scanned.

Canonical files:

- `candy/plugin-example-structkind/charly.yml` — the `plugin-example-structkind:`
  candy entity (`plugin:` block, `plan:` check).
- `candy/plugin-example-structkind/plugin.go` — the provider (`NewProvider()` +
  `NewMeta()` with `Structural:true`) and the `OpLoad` member-tree reconstruction.
- `candy/plugin-example-structkind/schema/examplestructkind.cue` — the
  self-contained `#ExamplestructkindInput`.
- `.github/workflows/tag-on-merge.yml` — the CalVer tag at every merge commit.
- `README.md` — user overview only; never agent guidance.

## Load these skills first (R0)

- `/charly-internals:plugin` — the plugin authoring reference: the `plugin:`
  block, the unified Provider model (incl. the structural `kind` class and the
  `uf.Deploy` fold), the per-plugin CUE-schema contract, placement.
- `/charly-internals:git-workflow` — before any git/PR action.

## Build / validate / test

- `go build ./...` in `candy/plugin-example-structkind/` — compile the plugin
  module.
- `go test ./...` in `candy/plugin-example-structkind/` — the plugin's Go tests.
- `charly box validate` at the repo root — the structural check (the candy +
  `plugin:` block, CUE schema).
- The merge gate is the **org-wide** `charly/pr-validator` (required check
  `validate / validate`, defined in `opencharly/.github`); this repo has **no**
  per-repo candy gate.

## Modify this repo

- Edit the `plugin-example-structkind:` candy entity, the Go source, and
  `schema/examplestructkind.cue` **together**.
- The plugin is **out-of-process only** (deliberately not in
  `compiled_plugins:`); do not add it to the compiled set — it exists to witness
  the wire reconstruction of an authored `uf.Deploy` member tree.
- The authored member children arrive host-pre-decoded via `op.Env`; only the
  kind-specific scalar body arrives via `op.Params` (closed against the schema).
  Do not synthesize members — attach the host-threaded ones.

## Landing

- PR-only. Every change lands through a pull request; the org-required
  `charly/pr-validator` validates the diff and body and arms native auto-merge on
  PASS. Direct pushes to `main` are blocked.
- History is `git log`: one squash commit per PR, whose message is the PR title and
  body, at its CalVer tag.
- The authoritative rulebook is the umbrella `AGENTS.md` in
  `opencharly/opencharly` and `charly/AGENTS.md` in the charly repo. Do not
  restate its rules here.
