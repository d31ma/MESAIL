# MSL-K42 package: images to Zot

Images built and pushed live on 2026-12-20 from commit 69176a32 (old pin). Branch `feat/msl-k42` now also has the merge of develop 15b5aa87. Backup: origin/feat/msl-k42. Not pushed to develop. Host is down (HANGAR 76%).

## Live result
- Node was already installed (K3s active, disabled at boot; Zot up, `zot-auth.json` mode 0600). All 16 images built and pushed with `scripts/k3s/build-push.sh` (log `/Volumes/ANVIL/Logs/MESAIL/msl-k42/all.log`), digests read back from Zot, `check-digests.sh` rc=0 on the result.
- Pull by digest from inside the K3s node: `crictl pull registry.mesail.local/mesail/<name>@sha256:...` for identity and realtime: ok, repo digest matches.
- Fix found by the first real build: the container image set `YON_*` names the pinned kyckr does not read; it now passes `--profile` (commit 69176a32).
- Setting form used: no new `YON_*` names; `kyckr serve --profile container,deploy`.
- Not run: a K3s pod that starts an image (K43).

## Images (registry.mesail.local/mesail/<name>)
- identity `registry.mesail.local/mesail/identity@sha256:a2ef60dae9e82502907502e2ad09dfb4f16e882bd1b1e1807043454980d750a0`
- directory `registry.mesail.local/mesail/directory@sha256:16c4e4be1e14b6c9dc227916a5ffa1dd3b07f58116e385837c4cf93807997ce9`
- channels `registry.mesail.local/mesail/channels@sha256:2ee22e1942d1c172df5d3aed2e085434fa48261cce62a907cdfb2a767942b479`
- messaging `registry.mesail.local/mesail/messaging@sha256:0d77f10a545832a414b56ba93d21acca5924065d8a2d0a500e9a8e52abddb83f`
- attachments `registry.mesail.local/mesail/attachments@sha256:d53ac9c5245bf8c6e621e192092d78b1d19851a32f762c84e7489af9b0598b3d`
- notify `registry.mesail.local/mesail/notify@sha256:4282c6f071f8a1c7bb4c559fe782f6f95e5e58041f1173a8f84a3d1bf6753926`
- search `registry.mesail.local/mesail/search@sha256:9794ab6a29ead4feb14e221f7981aeecb1a1feb70d9ad0c7cacf11d7fcb776b0`
- mail-in `registry.mesail.local/mesail/mail-in@sha256:c53b1c02ba9da6e9245d65f4d7a9ddb0c70348b7ab025045d8c545165562a5af`
- mail-out `registry.mesail.local/mesail/mail-out@sha256:685dfd65f87f062fe400449b47fdcb96d58712982df0e72cf0485786719314df`
- devicebox `registry.mesail.local/mesail/devicebox@sha256:6717cbb9e659e8be6a919bf607ce69d5752a10e45a952e8005b344c22378975d`
- router `registry.mesail.local/mesail/router@sha256:a814171b92949af4a1ab3acef5c72a909d8f28b3f55b4e921fa171f8150f13a0`
- scheduler `registry.mesail.local/mesail/scheduler@sha256:3ad1045872446f09cf338517bb64904c762929e88f898728996725b561adf4d3`
- keycloak `registry.mesail.local/mesail/keycloak@sha256:19794434d801a086c729d33be40559d5853fbc93f425b266c317a17fa9274747`
- smtp `registry.mesail.local/mesail/smtp@sha256:c83a1ddbdce42779d7ea4f58614d7305ccf55cac0c145cb403fe5b536473e0c0`
- calls `registry.mesail.local/mesail/calls@sha256:3e29b8fa2b374117fa0912dc6c0b876e84a8f8bdf6b5a8ad005c0a3a74722c44`
- realtime `registry.mesail.local/mesail/realtime@sha256:c527ae665f7b4120073d07ed8d2d2a65cc238a84ebea0c44bedd911c53a1628a`

## Merge of develop (15b5aa87, pin kwyckr 3ebc5c95) and the Floci check
- Merged `origin/develop` into the branch (no rebase). One conflict, CHANGELOG.md only: both bullets kept.
- The images listed above were built from 69176a32 with the OLD pin: linux kwyckr 2d7db5d5 (KWYCKR 81a728e3). The merge changes the pinned linux kwyckr (now 5cfe9acf, KWYCKR 3ebc5c95). That is an input of every image that bundles with kwyckr (the 10 apps, router, realtime and the web bundles). The digests above would change on a rebuild with the new pin. Keycloak, smtp, calls and scheduler may not bundle with kwyckr (not checked). NO rebuild was run: waiting for the hub's word.
- Quick Floci run on the merged head with the new pin and the K3s node running beside Floci: GREEN (int-20261220-142521, 14:25 to 14:44 EST, floci rc=0, summary.md in ~/Library/Logs/local/MESAIL/int/). The earlier red runs (before the merge) came from other causes outside this branch (see the hub's note: port 18080 held by another program, stuck FYLO test image); port 18080 was free before this run.
- Host is down. HANGAR 80%.

## Gates
| Gate | Command | rc | Log |
| --- | --- | --- | --- |
| shared | `PATH=~/Developer/Tools/bin:$PATH mac-heavy --owner msl-k42 -- scripts/gates.sh --shared-only` | 0 | /Volumes/ANVIL/Logs/MESAIL/msl-k42/gates-shared-final.log |
| build-push live | `run-push.sh` through mac-heavy | 0 | all.log |
| shared after merge | `mac-heavy --owner msl-k42 -- bash run-gates-merge.sh` (REPIN6 builds by env) | 0 | gates-shared-merge.log |
| floci quick (before merge) | `scripts/int/run.sh --steps floci --quick` | 1 (timeouts, other causes) | floci-quick2.log |
| floci quick (merged head) | same, new pin | 0 GREEN | floci-quick3.log |
App gates: none run, no app source changed.

## Not checked
- A pod starting from these images; Floci green with the node running; the unused `web-bundles` and `server.hosts` questions (images start under `start.sh` in a one-off probe only).

## What K43 needs
Env per app: `MESAIL_KEYCLOAK_URL`, `MESAIL_SERVICE_BASE`, `MESAIL_DATA_ROOT=/mnt/data/<app>` (FYLO apps), a writable `/tmp` (emptyDir), 8080 as the Service port. Router: `MESAIL_ROUTER_STATIC_FOLDERS` already set in `router-web`. Take images from the list above; run `scripts/k3s/check-digests.sh` over manifests.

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
