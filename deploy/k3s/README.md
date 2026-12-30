# Mesail on K3s

Mesail runs on K3s, set up like kestrel's K3s pilot (PaaS `apps/k3s-pilot`).
The decision and every difference from kestrel are in
[ADR 0014](../../docs/adr/0014-mesail-runs-on-k3s.md).

## Files

| Path | What it is |
| --- | --- |
| `node/pins.json` | the pinned versions, SHA-256s and image digests (from the pilot's `deployment.json`) |
| `node/config.yaml` | `/etc/rancher/k3s/config.yaml`: the pilot's settings, node name `mesail` |
| `node/registries.yaml` | `registry.mesail.local` -> Zot on the guest loopback (`127.0.0.1:30500`) |
| `node/zot-forward.service` | `kubectl port-forward --address 127.0.0.1 service/zot 30500:5000`, as the pilot's Headlamp forward |
| `node/k3s.service` | the pilot's unit, with a mount check for each disk; installed but never enabled at boot |
| `node/service-cidr-guard.*` | the pilot's nftables guard for `10.43.0.0/16`, plus an input rule that rejects the K3s ports (API 6443, kubelet, kube-proxy, NodePorts, flannel) arriving on the VM's network interface `eth0` |
| `registry/` | Zot as the pilot's `registry.json`, keeping the last 2 digests per image; `pusher` (Mesail) may push anywhere except `paas-develop/**`, and `paas-pusher` (PaaS `develop`) only to `paas-develop/**` |
| `node-check/` | the BYCKR probe: a pod mounts its own static local PV (`apps/nodecheck.vol`) at `/mnt/data` and writes and reads the root `/mnt/data/nodecheck`, the same layout as the apps |

## Disks in the dev host

| Guest path | Disk | Holds |
| --- | --- | --- |
| `/mnt/mesail-k3s` | the image disk on HANGAR (`/Volumes/HANGAR/mesail/k3s/mesail-k3s-images.raw`, made at 25 GiB, UUID `413960ab-a6f0-40f0-9184-6cf725f54b5d`, guest `/dev/vdc`; Platform allows up to 30 GiB, so it is grown before it passes 85%); the dev host supervisor binds `/var/lib/rancher/k3s` onto `rancher/k3s`, `/var/lib/kubelet` onto `kubelet` and `/var/log/pods` onto `pod-logs` | K3s state, images and containerd, kubelet pod volumes, container logs, `registry/` (Zot) |
| `/mnt/mesail-data` | the existing data disk on HANGAR | `local-path/`, `apps/<app>.vol/<app>` (BYCKR roots), Floci's Docker volumes until K45 |

## K3s never starts at boot

Install K3s with `k3s.service` left disabled (as `INSTALL_K3S_SKIP_ENABLE=true` does).
The dev host supervisor starts `k3s.service` at each VM start, only after the image disk
is mounted and `/var/lib/rancher/k3s` is bound onto it. If K3s started at boot, it would
write to the VM's own disk; the next bind is then refused (the folder is not empty) and
the whole dev host is blocked. `install-node.sh` stops when it finds the unit enabled.

### Stopping and starting K3s

The dev host supervisor's procedure is the one to use (staged at
`~/.local/share/mesail-devhost-staged/k3sdisk-v2/PROCEDURE.md`). K3s's unit has `KillMode=process`, so pods and their
`containerd-shim-runc-v2` processes keep running after `systemctl stop k3s.service`. Stop:

1. `sudo k3s kubectl drain mesail --ignore-daemonsets --delete-emptydir-data --grace-period=-1 --timeout=150s`
   (each pod gets its own grace period; the node stays cordoned), then wait up to 60 s until no container runs.
2. `sudo systemctl stop zot-forward.service`, then `develop-sites-forward.service` (PaaS `develop`'s forward), then
   `k3s.service`. The supervisor runs each stop by itself and only logs its return code, so a forward unit that is
   not installed yet does not stop the procedure.
3. Leftover `containerd-shim-runc-v2` processes under `/var/lib/rancher/k3s/data`: TERM, then KILL, each pid logged.
4. Unmount only the mounts below the three binds, deepest first.
5. `fuser -vm /mnt/mesail-k3s`: if anything is open, the VM stop is refused and retried every 15 s; otherwise
   unmount the binds, then the disk (normal unmounts, never lazy), then stop Docker and the VM.

Start: the binds are made only onto empty folders while K3s is stopped; `k3s.service` refuses to start without its
mounts; the node stays cordoned until it is Ready, then `sudo k3s kubectl uncordon mesail` (the supervisor does it;
`install-node.sh` too). Never run `k3s-killall.sh` or `k3s-uninstall.sh`: they unmount and remove the bind itself.
`install-node.sh` copies only the `k3s` binary, so they are not installed.

Workloads on this node: BYCKR owners set `terminationGracePeriodSeconds: 40` (never over 120); no PodDisruptionBudget
that can block a drain; no DaemonSets; volumes only on the data disk, static local PVs only (one per `<name>.vol` folder that `node-folders.sh` makes), never a
`hostPath`.

## No `kubectl` link in the guest

`install-node.sh` copies only the `k3s` binary. It does not make `/usr/local/bin/kubectl`, and the dev host must
not have that link. Lima's guest agent runs `kubectl` about every 30 seconds as root. With the link in place, that
run unpacks K3s's tools into `/var/lib/rancher/k3s/data` on the VM's own disk, also at boot, before the supervisor
binds the image disk. The next bind is then refused (the folder is not empty) and the dev host is blocked (found
2026-12-04). So every command, script and unit here uses `sudo k3s kubectl ...`.

A K3s reinstall or upgrade with K3s's own install script makes the link again. Check for it before each host
start, and rename it (never delete it) if it is back:

```bash
mesail-devhost exec ls -l /usr/local/bin/kubectl
mesail-devhost exec sudo mv /usr/local/bin/kubectl /usr/local/bin/kubectl.off-<yyyymmdd>
```

On 2026-12-04 the dev host's link was renamed to `/usr/local/bin/kubectl.off-20261204`. To get the link back by
hand (only for a short debug session), rename it back with
`mesail-devhost exec sudo mv /usr/local/bin/kubectl.off-20261204 /usr/local/bin/kubectl`, and rename it again
before the VM stops.

## What the dev host session sets up first

- The dev host's memory from 6 to 8 GiB.
- The image disk, mounted at `/mnt/mesail-k3s` by UUID, with the supervisor's guards and the bind of `/var/lib/rancher/k3s` (staged in `~/.local/share/mesail-devhost-staged/k3sdisk/APPLY.md`).
- A Lima forward: guest `127.0.0.1:30500` -> `127.0.0.1:15000` on the Mac (the same host port as on kestrel).

## Order

1. `scripts/k3s/stage-node-files.sh`: copies the K3s files and `flux-install.yaml` from kestrel's cache and checks every SHA-256.
2. `scripts/k3s/install-node.sh`: installs K3s, Zot and Flux's controllers (no source) in the running dev host.
3. `scripts/k3s/node-check.sh --probe-image <image with byckr>`: K3s ready, Zot answers, a test image pushed with skopeo and pulled by digest, the BYCKR root probe, Flux, and memory and disk numbers.

## Deploy the apps and run the tests

What runs on the cluster, and what is proven, is in
[ADR 0014 section 9](../../docs/adr/0014-mesail-runs-on-k3s.md).

Do the node steps of "Order" first. Then do these steps in order. Commands that
name `apps/k3s-pilot` run in a clean PaaS checkout at its `develop` tip. All
other commands run in this repository. `sudo` here is inside the VM only.

1. Start the dev host:

```bash
mesail-devhost up
```

2. Make the data folders:

```bash
mesail-devhost exec sudo bash -s < scripts/k3s/node-folders.sh
```

3. Make the Secrets. An existing one is kept. First the app secrets (in PaaS):

```bash
python3 apps/k3s-pilot/mesail_secrets.py --execute
```

4. Then the test DKIM keys and the test call key:

```bash
scripts/k3s/dkim.sh
```

```bash
scripts/k3s/calls.sh
```

5. Build and push the images (only when the code changed). Then write each new
   digest and the Mesail commit into the Deployment files in PaaS `develop`.
   A change to an app setting needs a new image.

```bash
scripts/k3s/build-push.sh
```

6. Apply the volumes and network policies (in PaaS). Flux then deploys the apps.

```bash
python3 apps/k3s-pilot/develop_operator.py --file develop-mesail.json --file develop-mesail-files.json --file develop-mesail-search.json --file develop-mesail-mail.json --file develop-mesail-live.json --execute
```

7. The first time, add the test domains and test people:

```bash
scripts/k3s/test.sh --seed
```

8. Run the whole black-box suite:

```bash
MESAIL_K3S_TESTS='.' GOFLAGS=-timeout=60m MESAIL_K3S_LIFETIME_SECONDS=3600 scripts/k3s/test.sh --tokens
```

9. Stop the dev host:

```bash
mesail-devhost down
```

### Three rules

- **Port 28080.** The apps sign file links for `http://127.0.0.1:28080`. Tests
  that upload or download a file pass only on that port. Keep
  `MESAIL_K3S_PORT` at its default. A browser must also use exactly
  `http://127.0.0.1:28080`, or live updates are refused.
- **Tokens.** A sign-in token lives 60 seconds. Each test signs its person in
  itself and again when the token gets old. It needs the passwords that
  `--tokens` puts into the environment. A new test must ask for the token at
  each use and must not keep one.
- **Long runs.** The port forward ends after `MESAIL_K3S_LIFETIME_SECONDS`
  (900 by default), and `go test` has its own time limit. Raise both, as in
  step 8.

## What lives here and what lives in PaaS

This folder is the node layer only: K3s in the dev host, `registries.yaml`, the image disk's use, Zot,
the guard and the node check. Flux's source and Mesail's app manifests for this Mac live in PaaS
`develop` (`clusters/mesail-dev/develop`, Mesail's apps in `.../mesail/`), set up by PaaS with its own
read-only deploy key. `install-node.sh` installs Flux's controllers with no source. Never add a
GitRepository for `d31ma/MESAIL` or a deploy key here.

## Localhost only (the owner's rule for PaaS `develop`)

This node is for local development on this Mac and is NEVER exposed to the internet (ADR 0014 section 7):
- Every Mac port is a Lima forward with `hostIP: 127.0.0.1`; no shared or bridged network. PaaS's
  `tools/check_localhost_only.py --live` checks it.
- No `LoadBalancer`, external IPs, public Ingress, Tailscale or public DNS. A NodePort stays inside the VM:
  the guard rejects the K3s ports (API 6443, kubelet, kube-proxy, NodePorts, flannel) on `eth0`.
- Zot is `ClusterIP`, reached through a port-forward on the guest's loopback and the Lima forward to `127.0.0.1:15000`.
- The site Caddy of PaaS `develop` is reached the same way. PaaS owns the unit `develop-sites-forward.service`
  (`apps/k3s-pilot/develop-forwards/` in the PaaS repository, not here). It runs
  `/usr/local/bin/k3s kubectl ... -n develop port-forward --address 127.0.0.1 service/develop-sites 28000:8080` in the
  guest, and the Lima forward sends guest `127.0.0.1:28000` to `127.0.0.1:28000` on the Mac. The dev host installs the
  unit after `develop/develop-sites` has a Ready pod; until then port 28000 does not answer.
- `node-check.sh` fails on a `LoadBalancer` or external-IP Service, on port 15000 listening anywhere but
  `127.0.0.1`, or when the guard is missing.

Use the cluster only through `mesail-devhost exec sudo k3s kubectl ...`. The K3s API is not forwarded to the Mac.

## The BYCKR probe image

The node check needs an image with `byckr`. Build the Dockerfile's `lambda-tools` stage (Ubuntu with `kwyckr`, `kyckr`
and `byckr`) on the dev host's Docker, in the mesail-docker root. None of them has a Linux release, so give the
linux builds in the `int-tools` context: a folder that holds files named `kwyckr`, `kyckr` and `byckr`. The build
checks them against `scripts/ci/tools.lock`. For a build other than the pin, also pass its checksum as the
`INT_KWYCKR_SHA256`, `INT_KYCKR_SHA256` or `INT_BYCKR_SHA256` build argument, and `INT_BUILD=1`. Without
`INT_BUILD=1` the build is a release image build and stops when one of those checksums is set. Every image that holds these tools, or files they built, carries the label `org.mesail.int-build`: `1` for an integration build, `0` for a release build. `build-push.sh` does not push an image marked `1`, or one whose mark it cannot read.
The scripts pass
`INT_BUILD` from `MESAIL_INT_BUILD`:

```bash
eval "$(mesail-devhost env)"
MAC_HEAVY_COORDINATOR=mesail-docker mac-heavy --owner msl-k41-probe -- docker --context default buildx build --builder default --load --platform linux/arm64 --provenance=false --build-context int-tools=<folder with the pinned kwyckr, kyckr and byckr> --target lambda-tools --tag mesail/node-check-probe:local .
```

Then run `scripts/k3s/node-check.sh --probe-image mesail/node-check-probe:local`.

## First run on this Mac (2026-11-21, MSL-K41)

`install-node.sh` 22:00-22:02, `node-check.sh` 22:02-22:02: all steps passed. K3s v1.37.2+k3s1 node `mesail` Ready;
Zot answered on `127.0.0.1:15000`; a probe image pushed with skopeo and pulled by digest; the BYCKR probe wrote and a
second pod read the root `/mnt/data/nodecheck` (BYCKR 26.45.07 puts its root-owner lock files in `/mnt/data`, the
mount point, beside the root); Flux's controllers ran with no source. After: guest memory 1.4 of 7.7 GiB used, K3s
disk 2.4 of 25 GiB (10%), HANGAR 38 GiB free. Floci stayed healthy.

## Push users

| User | May push to | Password |
| --- | --- | --- |
| `pusher` | every repository except `paas-develop/**` (Mesail's images, `mesail/**`) | Secret `registry/zot-pusher` |
| `paas-pusher` | `paas-develop/**` only (PaaS `develop`) | Secret `registry/paas-pusher` |

Passwords are made once inside the cluster and never printed, logged or committed. To push, read the
password from its Secret and give it to skopeo through a pipe (`--dest-authfile <(...)`); never keep
`paas-pusher`'s password in a file on the Mac. `install-node.sh install_paas_pusher`
adds `paas-pusher`; `scripts/k3s/zot-scope-check.sh` proves each user's scope (it pushes the probe image).

## Images (K42)

| Piece | What it does |
| --- | --- |
| `Dockerfile` target `container` | one Yon app per image (`--build-arg APP=<app>`), user 10001, port 8080, no Lambda adapter. At run time `deploy/container/start.sh` needs `MESAIL_KEYCLOAK_URL` and `MESAIL_SERVICE_BASE`, rewrites the app's `application.json` (a development stack may also set `MESAIL_DNS_RESOLVER` for domain checks), writes the `container` profile (`MESAIL_DATA_ROOT`, for example `/mnt/data/<app>`) and starts the pair on `0.0.0.0` |
| `Dockerfile` target `router-web` | the router image plus the `web` and `admin` bundles in `/srv/static`, with `MESAIL_ROUTER_STATIC_FOLDERS` set |
| other targets | `scheduler`, `mesail-keycloak`, `smtp`, `calls`, `realtime` are built as they are (they already run as containers) |
| `scripts/k3s/build-push.sh [--list] [--no-push] [name ...]` | builds in the dev host's Docker (`mesail-docker` root job), saves, `skopeo copy` to `127.0.0.1:15000/mesail/<name>:<sha12>-<name>` with the 0600 auth file `~/.config/mesail/k3s/zot-auth.json` (made by `install-node.sh`), reads the digest back from Zot, refuses a mismatch and a tag that was pushed before with another digest, and writes `digests.yaml` (`MESAIL_DIGESTS_FILE`) with `registry.mesail.local/mesail/<name>@sha256:...` lines for the Deployment files in PaaS `develop` |
| `scripts/k3s/check-digests.sh <file or folder>...` | exits 1 on any `image:` that is not `name@sha256:<64 hex>` and on any kustomize `newTag` |

Manifests (K43, in PaaS `develop`) name `registry.mesail.local/mesail/<name>@sha256:<digest>`, never a tag.

## Test call key

The realtime app signs the join tokens of group calls with a P-256 key. `scripts/k3s/calls.sh`
(also run by `scripts/k3s/test.sh --seed`) makes a throwaway one and sends it to the node on standard input. It is
never printed or written to a file on the Mac. An existing Secret is kept.

| Object (namespace `develop`) | Key | Pod variable |
| --- | --- | --- |
| Secret `mesail-calls` | `MESAIL_REALTIME_CALLS_KEY`: base64 of the PKCS #8 DER, one line | `REALTIME_CALLS_KEY`, with `secretKeyRef` |

Restart realtime after a new key is made. `node-folders.sh` makes its data folder `apps/realtime.vol`.

## Test DKIM keys (MESAIL-72)

Mail-out signs every message of a hosted domain and defers the message when it has no key. `scripts/k3s/dkim.sh`
makes the keys on the dev node, for this local test cluster only. `scripts/k3s/test.sh --seed` runs it; run it
by hand before the first start of mail-out and the mail sink.

| Object (namespace `develop`) | Holds | Read by |
| --- | --- | --- |
| Secret `mesail-dkim` | `MESAIL_SECRET_DKIM_EXAMPLE_COM_MESAIL`, `MESAIL_SECRET_DKIM_EXAMPLE_ORG_MESAIL`: throwaway Ed25519 private keys (PEM) | mail-out, with `envFrom` |
| ConfigMap `mesail-relay-sink-dkim` | `RELAY_SINK_DKIM_RECORDS`: JSON from `<selector>._domainkey.<domain>` to the public record | the mail sink |

- The private keys go from `openssl` to `kubectl apply` over ssh on standard input. No file, no command line and
  no output of the script holds them.
- When both objects are on the node they are kept. When one is missing, both are made again: then restart
  mail-out and the sink, which read them at start.
- To make new keys, delete both objects and run the script again.
- The domains are `hostedDomains` of `deploy/floci/stack.json`. The selector and the variable prefix come from the
  directory and mail-out settings, through `scripts/floci/dkim.sh`, which the Floci deploy uses too.
