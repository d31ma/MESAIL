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
`ty`, a build of [KWYCKR](https://github.com/d31ma/KWYCKR) develop d3057120a (it prints 26.46.02). Data lives in
[BYCKR](https://github.com/d31ma/BYCKR) 26.45.07 (build 2007bd4, the storage program once called FYLO), one database per service.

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

`scripts/gates.sh` needs the pinned `ty` (KWYCKR develop d3057120a, version 26.46.02;
set `MESAIL_TY` to its path if it is not the pinned copy), `byckr` 26.45.07-develop.2007bd4 (set `MESAIL_BYCKR` to its
path if it is not the pinned copy), Go 1.27 or newer, and TinyGo with Binaryen for small
release WebAssembly. BYCKR and this KWYCKR `ty` have no release, so `scripts/ci/install-tools.sh`
installs the `byckr` pin from the folder that `MESAIL_BYCKR_BUILDS` names (the folder that holds the
gated BYCKR builds, for example `<folder>/fylo-builds`) and the `ty` pin from the folder that
`MESAIL_KWYCKR_BUILDS` names (for example `<folder>/kwyckr-builds`). Only macos-arm64 has a `ty` build
in the lock; there is none for Linux or x64.

The CADUCEUS code (JavaScript server and client, the Go monolith and
SESAME) was removed when Mesail started. It remains in git history at commit
`4ef82f72` (branch `go/rewrite`).

## License

See [LICENSE](LICENSE).
