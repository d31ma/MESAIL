# MESAIL

MESAIL is one app that is both a team messenger and an email client and
server. You run it on your own machines; it needs no cloud account.

- Workspaces, channels, direct messages and threads.
- One composer: a colleague with a MESAIL account gets a chat message, any
  other address gets an email. You see and can change the choice for every
  recipient.
- Email from outside shows up as a conversation.
- Several mail domains in one install.
- Sign-in through Keycloak (OpenID Connect).

The frontend and the backend are written in Go and built with `kwyckr` (frontend) and `kyckr` (backend), builds of [KWYCKR](https://github.com/d31ma/KWYCKR) and [KYCKR](https://github.com/d31ma/KYCKR) develop: e768199 and d1d30f8 on macOS arm64, 43bf40f and 95b3533 on Linux arm64 (each prints its version, then its commit). Data lives in
[BYCKR](https://github.com/d31ma/BYCKR) 26.45.07 (build b881dbb on macOS arm64, the same program code as BYCKR develop c382c75; 2cf5bb8 on Linux arm64), one database per service.

## State today

MESAIL is under construction and has no release yet. Services are built slice
by slice on the `develop` branch. The `v26.*` tags and GitHub releases in this
repository belong to the earlier program that MESAIL replaces.

- The tools above have no public release, so you cannot build MESAIL from a
  fresh clone unless you have builds of them.
- The lock file has `kwyckr`, `kyckr` and `byckr` builds for macOS arm64 and
  Linux arm64 only.

## Run it

You need macOS on Apple silicon or Linux on arm64, the three tools above, Go
1.27 or newer, `jq` and `python3`. The native run also needs a JDK 21, because
its first run downloads and builds a local Keycloak. The pinned versions and checksums are in
[scripts/ci/tools.lock](scripts/ci/tools.lock).

Point the scripts at your tool builds:

```sh
export MESAIL_KWYCKR=/path/to/kwyckr
export MESAIL_KYCKR=/path/to/kyckr
export MESAIL_BYCKR=/path/to/byckr
export MESAIL_BYCKR_DIR=/path/to/folder-of-byckr
export MESAIL_OWNER=my-run
```

Then, on macOS:

```sh
scripts/native/run-all.sh --up     # start every service, print MESAIL_BASE_URL
scripts/native/run-all.sh --down   # stop them
```

The native run has two needs that this repository does not meet for you:

- A separate volume (for example a disk image) mounted at
  `MESAIL_BYCKR_IMAGE_MOUNT`, for its data. The script stops when nothing is
  mounted there.
- `~/.local/bin/mac-heavy`, the maintainers' job queue. `--up` and the test run
  start through it and fail without it.

`scripts/native/run-all.sh --help` lists every setting.

## Test it

```sh
scripts/gates.sh --plan                  # which apps the change touches, and why
scripts/gates.sh --app directory         # one app plus the shared checks
scripts/native/run-all.sh                # the black-box tests in tests/blackbox
bash scripts/ci/tool-lock_test.sh        # the tool lock and the pin lines above
```

`scripts/gates.sh` without arguments checks the apps your change touches, and
`scripts/gates.sh --all` checks every app. The web app's browser layout tests
and the pictures of `web` and `web-admin` need a Playwright Chromium or
`chromium-headless-shell`
([tests/responsive/README.md](tests/responsive/README.md)). When a change gives an
app a new look, the pictures step fails. Look at the pictures it names, then run
the gates again with `--look-changed`.

On Linux, `byckr` refuses a data root on the system disk, on a memory
filesystem, or on a disk image whose file is on the system disk. Set
`MESAIL_BYCKR_ROOT` to the mount point of another disk. The one exception is
CI on GitHub's temporary machines, where `scripts/ci/byckr-root.sh` sets
`byckr.allowSystemDisk`.

To install the pinned tools with
`scripts/ci/install-tools.sh <folder> byckr kwyckr kyckr`, set `MESAIL_BYCKR_BUILDS`,
`MESAIL_KWYCKR_BUILDS` and `MESAIL_KYCKR_BUILDS` to the
folders that hold the builds. A lock line may name a GitHub release address of the
tool's own repository instead. Such a line needs no folder.

## Documents

| Document | What it says |
| --- | --- |
| [docs/mesail/SPEC.md](docs/mesail/SPEC.md) | user scenarios and acceptance criteria |
| [docs/adr/0004-mesail-go-serverless-keycloak.md](docs/adr/0004-mesail-go-serverless-keycloak.md) | the architecture decision |
| [docs/mesail/DOMAIN.md](docs/mesail/DOMAIN.md) | entities, data collections, invariants, events |
| [docs/mesail/CONTRACTS.md](docs/mesail/CONTRACTS.md) | HTTP routes and models of every service |
| [docs/mesail/SLICES.md](docs/mesail/SLICES.md) | implementation slices and file ownership |
| [docs/mesail/OPERATIONS.md](docs/mesail/OPERATIONS.md) | how to operate an install |
| [docs/THREAT_MODEL.md](docs/THREAT_MODEL.md) | threats and required controls (written for the earlier program; still applies) |

## Layout

```text
apps/<service>/server/   one backend app per service (Go)
apps/web/client/         the messenger UI (Go)
apps/web-admin/client/   the admin UI (Go)
kit/                     shared plain Go packages, copied into apps by scripts/kit-sync.sh
tests/blackbox/          acceptance tests over HTTP and SMTP (build tag blackbox)
tools/crap/              CRAP score gate for plain Go packages
tools/gateplan/          chooses the apps a gate run tests from the changed files
scripts/gates.sh         every local gate
```

## Settings

A setting is a property in `server/application.json` of an app, or in a profile
file `server/application.<profile>.json`, chosen with `kyckr serve --profile a,b`
or `kyckr test --profile`. `application.test.json` is the test profile and
`application.local.json` is yours; git ignores both. A secret is a `${NAME}`
placeholder in `server/application.secrets.json`, and its value comes from the
process environment or the app's `.env` (see each `.env.example`). Machine
settings (`cache.dir`, `handlers.compileSeconds`) are in `~/.yckr/config.json`.

`scripts/start-pair.sh <app folder> --port <number>` starts one app: the backend
on a loopback port, then the frontend in front of it.

## Contributing, security and licence

[CONTRIBUTING.md](CONTRIBUTING.md), [SECURITY.md](SECURITY.md),
[CODE_OF_CONDUCT.md](CODE_OF_CONDUCT.md). MIT licence: [LICENSE](LICENSE).
