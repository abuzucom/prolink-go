# Template drift

This file records local differences from the `abuzucom/agents` template.
The template revision is `122dbc77eb2f087285ae5fbed471e8c2a13a8ca0` (v2.92.0).

## Taken

Everything that the sections below do not list. That includes the policy with
its copies, `scripts/`, `hooks/`, `skills/`, `tests/`, `broker/`,
`integrations/pi/`, the client settings, and five policy workflows.

## Declined

- `release.yml`, `policy-size-report.yml`, `scripts/release.py`, and
  `hooks/workflow-scripts.local.txt`. These files serve the source repository.
- `docs/agent-policy/source-orientation.md`, `docs/gate-threat-model.md`,
  `docs/review-read-check-coverage.md`, `docs/codeql-triage.md`,
  `policy-digests.json`, `DRIFT.md`, and `adopters/`.
- `LICENSE`, `SECURITY.md`, `CHANGELOG.md`, `README.md`, and the `.github`
  templates as copies. A license needs its own decision.
- The test modules that read a declined file: `test_release_*`,
  `test_policy_size_report_*`,
  `test_policy_marker_names`, `test_head_sha_guard_execution`,
  `test_sha256_head_sha_wiring`, and `test_source_publishing_scripts`.

## Current drift

- `Makefile`, `sync-check.yml`, and `scripts/check_agent_prose_gate.py` name
  the prose files of this repository.
- `.gitattributes`, `.claudeignore`, `.editorconfig`, and `.gitignore` hold
  the local entries after the template entries.
- `hook-coverage-baseline.json` is the template file. The tool refuses to
  write a baseline as root.
- The review callers pin `abuzucom/agents-personas` v1.19.1 at
  `e66cbfd223eecf1172cb9bcefe9e4f8038acb631`.
  The template pins 1.6.2.
- `docs/repository-guide.md` holds the project sections that earlier
  versions of `AGENTS.md` or the orientation carried.

## Records from earlier updates

These records predate v2.92.0. Git history holds the full earlier file.
The release replaced every template file that these records call changed.

#### Expected to differ

- `.claudeignore`. This repository drops the JavaScript-oriented entries
  `node_modules/`, `dist/`, and `.next/`. It adds `vendor/` and `coverage.out`.
  The repository is a Go module.
- `.editorconfig`. A `[*.go]` section sets `indent_style = tab`. Gofmt uses
  tabs. The template default sets four spaces.
- `.gitignore`. This repository adds one, covering Python byte-compiled output
  from the policy tooling plus Go build and coverage artifacts.
- `Makefile`. `PROSE_FILES` names this repository's prose. A separate
  `HEDGING_FILES` list omits `README.md`. `README.md` carries inherited MIT
  prose in the original author's voice. Rewriting it falls outside adoption
  scope under Rule 4. `make check` also runs `sync.py --check-shared`.
- `.github/workflows/sync-check.yml`. Same job layout as the template:
  `tests-windows`, `tests-linux`, `tests-macos`, and `check-sync`. The prose
  file lists name
  this repository's prose. This repository drops the template's AgentLint
  step. No new third-party action dependency enters under Rule 9.
- `.github/workflows/main.yml`. The inherited Go build workflow, with two
  changes recorded under the license boundary below.
- `hook-coverage-baseline.json`. Copied from the template verbatim, not
  regenerated here. `check_hook_coverage.py --write-baseline` refuses to run as
  root, because a mode 000 file stays readable for root and the
  permission-dependent branches would record as unreached. The adopting
  environment ran as root. Every file under `hooks/` is byte-identical to the
  template. The template's CI-measured baseline therefore describes this
  checkout exactly. `python scripts/check_hook_coverage.py`
  exits 0 against it. Regenerate the baseline as an ordinary user after any
  future change to `hooks/`.
- `shared-files.json`. Regenerated locally with
  `python scripts/sync.py --write-shared`. The digests record local adjustments
  to `hooks/_gate_core.py`.
- `hooks/_gate_core.py`. Maps outward commands and forge deletion nouns to clean
  constant dictionaries to sever false-positive CodeQL taint tracking for
  clear-text secret logging.

#### Active wiring assertions

The immutable workflow assertions and scanner checks remain active. The
workflow fetches PR objects without checking out PR files. The preserved pin
check covers every workflow this repository ships.

#### Environment limitations

- Rule 16 routes hosted GitHub operations through
  `python scripts/trusted_gh.py run <gh arguments>`. The Claude Code web
  environment provides no `gh` executable. That routing stays unavailable
  there. The wrapper ships for local operator use. The instruction remains
  binding without mechanical coverage in that environment.
- The library needs a live PRO DJ LINK network with real CDJs. CI cannot
  exercise the protocol paths in `status.go`, `remotedb.go`, or `structs.go`.

### License boundary

The repository carries a split license. An active human approved both terms.

Files inherited from the initial fork of `evanpurkhiser/prolink-go` stay MIT,
copyright Evan Purkhiser, under `LICENSE`:

- `prolink.go`, `device.go`, `remotedb.go`, `status.go`, `structs.go`
- `bpm/bpm.go`, `mixstatus/handler.go`, `cmd/status-reciever/main.go`
- `README.md`, `go.mod`, `go.sum`, `.golangci.yml`, `LICENSE`
- `.github/workflows/main.yml`

Every path outside that list carries BSD-3-Clause, copyright ABUZUCOM LLC,
under `LICENSE.BSD-3-Clause`. The copied `abuzucom/agents` material retains its
applicable notices and conditions through that file.

Three edits touch inherited MIT files. The first sets
`persist-credentials: false` in `.github/workflows/main.yml`. The second pins
that workflow's three actions to full commit SHAs, resolved through
`git ls-remote` against each public repository:

- `actions/checkout` to `d23441a48e516b6c34aea4fa41551a30e30af803`, release
  v6.1.0, previously the `v6` tag.
- `actions/setup-go` to `be3c94b385c4f180051c996d336f57a34c397495`, release
  v3.6.1, previously the `v3` tag.
- `golangci/golangci-lint-action` to
  `3a919529898de77ec3da873e3063ca4b10e7f5cc`, release v3.7.0, previously the
  `v3` tag.

Each pin names the commit the tag already pointed at. The workflow keeps its
behavior. The third edit adds the License section to `README.md`. None of the
three moves its file to BSD-3-Clause. This adoption adds no SPDX header to an
inherited source.
