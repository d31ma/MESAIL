# MSL-K42 package: images to Zot

Head: cb922672 on `feat/msl-k42` (from develop 30d4f395). Backup pushed to origin/feat/msl-k42. Not pushed to develop.

## Handover (K42 is NOT finished: no live image build and no push to Zot was run)
Done: code, tests, docs. Left: build and push every image live, then check `digests.yaml`. Needs `mesail-devhost up`, the K3s node installed with Zot up, and `~/.config/mesail/k3s/zot-auth.json` (that folder was empty on 2026-12-20, so run `install-node.sh` first). Then: `MAC_HEAVY_COORDINATOR=mesail-docker mac-heavy --owner msl-k42 --vm=colima... -- scripts/k3s/build-push.sh` (choose the root the CLAUDE.md names for dev host jobs).

## What K42 delivers here
- `Dockerfile`: new targets `container` (one Yon app, no Lambda adapter, user 10001, port 8080, env from `MESAIL_KEYCLOAK_URL`, `MESAIL_SERVICE_BASE`, `MESAIL_DATA_ROOT`) and `router-web` (router + `web`/`admin` bundles, `MESAIL_ROUTER_STATIC_FOLDERS`). Lambda, Floci and other targets are unchanged.
- `deploy/container/start.sh`, `write-container-profile.sh` (+ test).
- `scripts/k3s/build-push.sh`: builds all 16 images (10 apps + router, scheduler, keycloak, smtp, calls, realtime), skopeo push to 127.0.0.1:15000 as `<sha12>-<name>`, reads the digest back, refuses mismatch and a moved tag, writes `digests.yaml`.
- `scripts/k3s/check-digests.sh`: fails on a manifest image that names a tag, no tag, tag+digest, a short digest, or a kustomize `newTag`.
- `scripts/gates.sh` runs the three new tests in `--shared-only`. Docs: deploy/k3s/README.md, SLICES K42 note, CHANGELOG.

## Gates
| Gate | Command | rc | Counts | Log |
| --- | --- | --- | --- | --- |
| shared | `PATH=~/Developer/Tools/bin:$PATH mac-heavy --owner msl-k42 -- scripts/gates.sh --shared-only` | 0 | all steps rc=0, incl. 3 new | /Volumes/ANVIL/Logs/MESAIL/msl-k42/gates-shared.log |
| digest check (red then green) | `bash scripts/k3s/check-digests_test.sh` | 0 | 9 cases; red first: script missing, rc 127 | in gates log |
| build-push | `bash scripts/k3s/build-push_test.sh` | 0 | 5 cases (fake docker, fake skopeo) | in gates log |
| container profile | `sh deploy/container/write-container-profile_test.sh` | 0 | 2 cases | in gates log |
| shellcheck | `shellcheck -x` on the 4 new scripts | 0 | clean | none |
App gates: none run, no app source changed. Floci run (`--steps floci`): not run; nothing it uses was edited (Dockerfile only got appended stages).
Pinned tools were installed into `~/Developer/Tools/bin` from the repin5 builds for the gates (checksums verified).

## Not checked
- Dockerfile new stages never built (dev host was down; no Docker run). Possible problems: the warmed handler cache may not fit the `container` profile; the `web-bundles` copy path `dist/web`; `kwyckr bundle` for web apps.
- Push to Zot, `skopeo` login file, digest read-back against a real Zot.
- Whether the apps need `server.hosts` in the container profile (realtime sets it).
- No test that the image's start.sh runs.

## What K43 needs
Env per app: `MESAIL_KEYCLOAK_URL`, `MESAIL_SERVICE_BASE`, `MESAIL_DATA_ROOT=/mnt/data/<app>` (FYLO apps), a writable `/tmp` (emptyDir) and 8080 as the Service port. Router: `MESAIL_ROUTER_STATIC_FOLDERS` already set in `router-web`. Images from `digests.yaml` (`registry.mesail.local/mesail/<name>@sha256:...`); run `scripts/k3s/check-digests.sh` over PaaS manifests.
