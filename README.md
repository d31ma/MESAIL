# Mesail

Mesail is one app that is both a team messenger and an email client and
server. It is the rewrite of CADUCEUS.

- Workspaces, channels, direct messages and threads, like Slack or Teams.
- One composer: a colleague with a Mesail account gets a chat message, any
  other address gets an email. You see and can change the choice for every
  recipient.
- Email from outside shows up as a conversation.
- Several mail domains in one install.
- Sign-in through Keycloak (OpenID Connect).

The frontend (Tac) and the backend (Yon) are Go, built with
`kwyckr` (Tac) and `kyckr` (Yon), builds of [KWYCKR](https://github.com/d31ma/KWYCKR) develop 3d50a01 and [KYCKR](https://github.com/d31ma/KYCKR) develop a3e50c9 (both print 26.46.02). Data lives in
[BYCKR](https://github.com/d31ma/BYCKR) 26.45.07 (build f77f1ec, the storage program once called FYLO), one database per service.

## Status

Under construction. The plan and the contracts are in place; services are
built slice by slice.

| Document | What it says |
| --- | --- |
| [docs/mesail/SPEC.md](docs/mesail/SPEC.md) | user scenarios and acceptance criteria |
| [docs/adr/0004-mesail-go-serverless-keycloak.md](docs/adr/0004-mesail-go-serverless-keycloak.md) | the architecture decision |
| [docs/mesail/DOMAIN.md](docs/mesail/DOMAIN.md) | entities, FYLO collections, invariants, events |
| [docs/mesail/CONTRACTS.md](docs/mesail/CONTRACTS.md) | HTTP routes and models of every service |
| [docs/mesail/SLICES.md](docs/mesail/SLICES.md) | implementation slices and file ownership |
| [docs/THREAT_MODEL.md](docs/THREAT_MODEL.md) | threats and required controls (CADUCEUS; still applies) |

## Layout

```text
apps/<service>/server/   one Yon app per backend service (Go)
apps/web/client/         the messenger UI (Go Tac)
apps/web-admin/client/   the admin UI (Go Tac)
kit/                     shared plain Go packages, copied into apps by scripts/kit-sync.sh
tests/blackbox/          acceptance tests over HTTP and SMTP (build tag blackbox)
tools/crap/              CRAP score gate for plain Go packages
tools/gateplan/          chooses the apps a gate run tests from the changed files
scripts/gates.sh         every local gate
```

## Gates

```sh
scripts/gates.sh                  # the apps the change touches (tools/gateplan)
scripts/gates.sh --plan           # which apps that is, and why
scripts/gates.sh --all            # every app
scripts/gates.sh --app messaging  # one app plus the shared checks
```

An app is chosen for its own files and for any `kit/<package>` its
`server/packages/kit.list` names. Every app runs when the gate scripts,
`tools/`, `.github/`, a `go.mod` or `go.sum` changed, or when the changed
files cannot be found. `scripts/gates.sh --help` lists the rules.

The shared checks also need `jq` and `python3` on the `PATH`; `scripts/gates.sh` stops at the start and
names a missing one. The web app's browser layout tests need a Playwright Chromium (or
`chromium-headless-shell`); the gates fail without one (`tests/responsive/README.md`).

On Linux, byckr refuses a root on the system disk, on a memory filesystem and on a disk image whose file
is on the system disk, so set `MESAIL_BYCKR_ROOT` to the mount point of another disk or volume. CI uses the
runner's second disk at `/mnt` (`scripts/ci/byckr-root.sh`) and stops when there is none. The check is
never turned off there.

`scripts/gates.sh` needs the pinned `kwyckr` (KWYCKR develop 3d50a01) and `kyckr` (KYCKR develop a3e50c9), both version 26.46.02;
set `MESAIL_KWYCKR` and `MESAIL_KYCKR` to their paths if they are not the pinned copies), `byckr` 26.45.07 (set `MESAIL_BYCKR` to its
path if it is not the pinned copy), Go 1.27 or newer, and TinyGo with Binaryen for small
release WebAssembly. BYCKR, KWYCKR and KYCKR have no release for these builds, so `scripts/ci/install-tools.sh`
installs the `byckr` pin from the folder that `MESAIL_BYCKR_BUILDS` names (the folder that holds the
gated BYCKR builds, for example `<folder>/fylo-builds`) the `kwyckr` pin from the folder that
`MESAIL_KWYCKR_BUILDS` names (for example `<folder>/kwyckr-builds`) and the `kyckr` pin from the folder that
`MESAIL_KYCKR_BUILDS` names (for example `<folder>/kyckr-builds`). Only macos-arm64 and linux-arm64 have a `kwyckr` and `kyckr` build
in the lock; there is none for x64.
`scripts/gates.sh` exports the `byckr` it checked as `MESAIL_BYCKR` and sets `MESAIL_REQUIRE_TOOLCHAINS=1`,
so a package test that finds no `byckr` fails instead of skipping.

`scripts/start-pair.sh <app folder> --port <number>` starts one app the way `ty start` did: `kyckr serve
--production` on a loopback port, then `kwyckr start` with `--backend` set to it. Every script that
started an app (native runs, the Lambda image, the Floci run) calls it.

### Old names

| Old name | Now |
| --- | --- |
| TACHYON | KWYCKR (Tac, the frontend), KYCKR (Yon, the backend) and YCKR (shared crates and the `yckr` launcher) |
| FYLO | BYCKR (`byckr`) |
| `ty start APP` | `scripts/start-pair.sh APP` |
| `ty bundle APP --target web` | `kwyckr bundle APP --target web` |
| `ty test APP --coverage` | `kyckr test APP --coverage` (backend) and `kwyckr test APP --coverage` (frontend) |
| `ty migrate check APP` | `kwyckr migrate check APP` |
| `ty doctor APP` | `kwyckr doctor APP` |
| `MESAIL_TY`, `--ty`, `--ty-sha256` | `MESAIL_KWYCKR` and `MESAIL_KYCKR`, `--kwyckr` and `--kyckr` (each with `-sha256`) |
| `MESAIL_KEEP_TACHYON` | `MESAIL_KEEP_BUILD_OUTPUT` (the old name still works) |

Settings (since kyckr 534701bd, YCKR 8bb7f22): a setting is a property in `server/application.json` or in a
profile file `server/application.<profile>.json`, chosen with `kyckr serve --profile a,b` (or `kyckr test --profile`).
`application.test.json` is the test profile and `application.local.json` is yours (both are ignored by git).
A secret is a `${NAME}` placeholder in `server/application.secrets.json`; its value comes from the process
environment or the app's `.env` (see each `.env.example`), and `.env` sets no property any more.
The kwyckr in `scripts/ci/tools.lock` (48e34d3d) still refuses a project-root `.env` that holds a name without the `YON_`
prefix, so export the secrets in the shell until kwyckr is built on YCKR 8bb7f22; `scripts/native/run-all.sh` does this itself.
Machine settings (`cache.dir`, `handlers.compileSeconds`) are in `~/.yckr/config.json`.

The engines still use some old names inside: the `.tachyon` build folder,
the `TY` error codes, and the BYCKR root lock file names. Mesail keeps them as they are.

The CADUCEUS code (JavaScript server and client, the Go monolith and
SESAME) was removed when Mesail started. It remains in git history at commit
`4ef82f72` (branch `go/rewrite`).

## License

See [LICENSE](LICENSE).
