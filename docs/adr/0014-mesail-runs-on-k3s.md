# ADR 0014: Mesail runs on K3s

- Status: Accepted (2026-11-21, the owner, quoted through the hub:
  "for Mesail i think we should use K3s ... so that when we can
  comfortable deploy to kestrel with the same tools with confidence";
  then "actually let mimic kestrel, no Floci. run k3s here as you would
  in kestrel"; and on scope "Yes, all to K3s (Rec.)").
- Date: 2026-11-21
- Supersedes: [ADR 0007](0007-on-premise-first.md) section 4 (Lambda
  images in Floci on kestrel) and the "Packaging" and "One writer per
  (service, domain)" Lambda parts of
  [ADR 0004](0004-mesail-go-serverless-keycloak.md) section 4. Every other
  part of ADR 0004 and ADR 0007 stays, including the on-premise rules,
  the FYLO layout and one writer per FYLO root.
- Slices: MSL-K41 (this ADR and the dev node), K42 (images to Zot), K43
  (Mesail's manifests in PaaS `develop`), K44 (MSL-INT on K3s), K45 (switch-over
  and Floci retirement on the dev host), K46 (kestrel's manifests, with PaaS).
- Sources: PaaS `apps/k3s-pilot` (kestrel's K3s pilot, read at commit
  `925e679a`: `deployment.json`, `registry.json`, `flux.json`,
  `guest_pilot.py`, `README.md`); FYLO ADR 0033 section 5.1 (a root's
  parent is a mount point); the FYLO Build Coordinator's answer on leases
  (2026-11-21).

## Context

ADR 0007 section 4 chose Lambda images in Floci on kestrel (the owner's
answer to SPEC Q18 on 2026-11-11). Since then kestrel changed:

- kestrel runs no Floci. Its staging sites left Floci S3, and its
  production snippet runner moved from a Floci Lambda to K3s on
  2026-11-19. Its production Colima runs no Floci (checked 2026-11-21).
- kestrel's tool set for containers is now its K3s pilot (PaaS
  `apps/k3s-pilot`): K3s `v1.37.2+k3s1` from airgap files, Zot as the
  image registry inside K3s, skopeo to push, and Flux with kustomize to
  deploy from git. Every image is named by digest.

So "Lambda images in Floci on kestrel" no longer describes a platform
that exists. The owner wants this Mac to run Mesail the same way kestrel
will, so that the kestrel deploy uses tools already proven here.

Lambdas were a choice made for Floci. Without Floci, no Mesail part needs
the Lambda form: one long-running process per FYLO root already gives
one writer per root, and `realtime` already runs as a long-running
process.

## Direction added 2026-11-21: PaaS's `develop` branch as the development platform

The owner, quoted through the hub: "that `develop` branch in `PaaS` repo is
looking real nice about now. we could use it for develop branches these
projects" and "use it stictly for development, it does not merge to
staging". So the K3s node on this Mac is meant to come from PaaS's
`develop` branch (its k3s-pilot node setup, Zot, Flux and kustomize files),
used only for development and never merged into PaaS `staging`, rather
than from a separate Mesail-only setup. The decisions below (K3s, Zot,
skopeo, Flux, kustomize, Deployments, FYLO roots) stay; only where the
node's files live may move to PaaS.

The owner added: "the develop branch is the same as the staging, but for
local development (localhost) and NEVER exposed to the internet". So:

- **The branch rule.** PaaS gets a new `develop` branch, made from
  `staging`, strictly for local development on this Mac. It is never
  merged into `staging` or `production`, and nothing on it is deployed to
  kestrel. The PaaS Build Coordinator owns the branch; Mesail never
  changes PaaS itself.
- **Localhost only** (section 7): the K3s API, Zot and every Service
  answer only on loopback, and nothing has an ingress to a public address,
  a Tailscale name or a public DNS name.

**The split** (agreed 2026-11-21 by the MESAIL and PAAS Build
Coordinators; PaaS plan `paas-develop-plan.md`):

- **Mesail's repository holds the node layer only:** K3s
  `v1.37.2+k3s1` in the `mesail` dev host, `registries.yaml`, the use of
  the image disk, Zot, the guard, the localhost rules and the node check
  (`deploy/k3s/`, `scripts/k3s/`), copied from the pilot at `925e679a`
  (`apps/k3s-pilot` on PaaS `staging`, `6e6aa3b3d`, is the same). It also
  keeps the image builds.
- **PaaS `develop` holds what Flux deploys:** Flux reads PaaS `develop`,
  path `clusters/mesail-dev/develop`, with PaaS's own read-only deploy key
  (PaaS slices PAAS-2 and PAAS-3, with the owner's yes). Mesail's app
  manifests for this Mac live there, in
  `clusters/mesail-dev/develop/mesail/`. Mesail's repository writes no app
  manifests, no GitRepository for `d31ma/MESAIL` and no deploy key.
- PaaS `develop` did not exist when this was written; the PAAS Build
  Coordinator creates it from `staging`.

## Decision

### 1. Every Mesail part runs on K3s, on this Mac and on kestrel

Every part that runs in the Floci stack today moves to K3s: the Yon
apps, the router, the schedulers, `realtime`, the SMTP edge and
Keycloak. No Lambda remains.

- **FYLO-owning apps** (directory, channels, messaging, attachments,
  notify, search, mail-in, mail-out, devicebox, realtime) are each a
  Kubernetes Deployment with `replicas: 1` and `strategy: Recreate`. Recreate
  stops the old pod before the new one starts, so a root never has two
  writers during a rollout. Each runs `ty start` with
  `YON_PROFILE=container`. The AWS Lambda Web Adapter is not used.
- **One writer per root** (ADR 0004 section 4) holds as before. FYLO's
  lease is 20 s; fencing stops an old pod with `EROOTLEASELOST` before it
  commits. Each FYLO-owning pod closes FYLO cleanly on SIGTERM
  (`TAC_SHUTDOWN_GRACE_SECONDS`) and sets `terminationGracePeriodSeconds:
  40` explicitly (never more than 120). FYLO needs about 30 s to close, and
  the dev host's drain waits up to 150 s (section 8).
- **What the cluster may not hold**, so a drain always finishes and nothing
  lands on the VM's OS disk:
  - no PodDisruptionBudget that can block an eviction (with one copy per
    app, any `minAvailable: 1` PDB would stop the drain);
  - no DaemonSets;
  - volumes only on the data disk, and only static local PVs (section 5);
    never local-path, never a `hostPath`, and nothing into the OS disk.
- **Plain Deployments, not Knative.** Knative starts a new pod before the
  old one stops, and scale to zero reopens FYLO cold. Knative may come
  later for `identity` alone (no FYLO root), by a new decision.
- **The router** runs in its proxy mode and sends each service prefix to
  that app's cluster Service. Its Lambda mode and its per-function queue
  are not used.
- **Schedulers** are Deployments with the same image (a CronJob cannot
  tick every 30 s). Keycloak is a Deployment (one copy, Recreate) with its
  SQLite file on a local volume on the node's own disk, never on NFS
  (OPERATIONS.md section 7).
- **Test-only parts** (the relay sink, test DKIM keys, test people) live
  only in PaaS `develop`'s Mesail folder (section 4). Kestrel's manifests
  never name them.

### 2. The node: K3s as on kestrel's pilot

| Setting | Value (the same on this Mac and on kestrel) |
| --- | --- |
| K3s | `v1.37.2+k3s1`, arm64, from the airgap files: `k3s-arm64` SHA-256 `a779ccf1e5e2e33a62f5a29c2f1c0bbf99431e100579d4c10f0aa0742a6aa84b`, `k3s-airgap-images-arm64.tar.zst` SHA-256 `ca384f1a77aa83024bd82ad26fa4774971adb038e656a3b5b9af926be445a442` |
| Datastore | SQLite (K3s default), one server node |
| Turned off | Traefik and ServiceLB (`disable: [traefik, servicelb]`) |
| Secrets | `secrets-encryption: true` |
| Kubeconfig | `write-kubeconfig-mode: "0600"` |
| API certificate | `tls-san: [127.0.0.1]` |
| Volumes | `default-local-storage-path` on a data disk, never the VM's OS disk |
| Unit | `k3s.service`, `ExecStartPre=mountpoint -q` for each disk it needs |
| Service range guard | the pilot's nftables rule that rejects untranslated `10.43.0.0/16` traffic before it leaves the VM |
| Network policies | every workload namespace denies outgoing traffic; each app gets only its declared hosts (ADR 0007 section 2) |

Every file is checked against its pinned SHA-256 before use. A file
whose checksum differs stops the install.

### 3. Images: Zot inside K3s, pushed with skopeo, pulled by digest

- **Zot `v2.1.23`** (`ghcr.io/project-zot/zot-linux-arm64@sha256:14006bb4ca46e1bc250f3fc227b850fe1f7a9f5a751869af684f3b65cdb2c713`)
  runs as Deployment `registry/zot`, set up as the pilot's
  `registry.json`: namespace pod-security `restricted`, user 10002,
  read-only root, no service-account token, one copy with Recreate,
  a `ClusterIP` Service (kestrel: NodePort 30500), dedupe, garbage collection (delay 1 h, every 24 h), a
  daily scrub. Anyone in the cluster may pull; only the user `pusher` may
  push; nobody may delete. On this Mac a second push user, `paas-pusher`,
  may push only to `paas-develop/**` (PaaS `develop`'s images, PAAS-4a); its
  password lives only in Secret `registry/paas-pusher`. The push password is made once inside the
  cluster, kept in a Secret and a 0600 auth file outside the repository,
  and never printed.
- **Reach:** a `kubectl port-forward --address 127.0.0.1 service/zot
  30500:5000` unit (the pilot's Headlamp pattern) puts Zot on the guest's
  loopback, and Lima forwards that to the host's loopback only,
  `127.0.0.1:15000` (the same host port as on kestrel). Nothing on the LAN
  reaches it.
- **Push:** `skopeo copy docker-daemon:<image> docker://127.0.0.1:<port>/mesail/<app>:<tag>`
  from the host, with the pusher's auth file.
- **Pull:** `/etc/rancher/k3s/registries.yaml` sends
  `registry.mesail.local/...` to Zot inside the node. Every manifest names
  an image by digest (`registry.mesail.local/mesail/<app>@sha256:<digest>`),
  never by tag. A check fails on a manifest that names a tag (K42).
- **Retention:** keep the last 2 pushed digests of each image; untagged
  images go after a day (see section 8 for why 2, not kestrel's 3).
- **Run time never downloads** (ADR 0007 section 3): the node pulls only
  from Zot inside the install.

### 4. Deploys: kustomize overlays applied by Flux

- **Manifests:** plain Kubernetes YAML with kustomize. No Helm. For
  this Mac they live in PaaS `develop`, `clusters/mesail-dev/develop/mesail/`
  (the split above). For kestrel they live where PaaS keeps kestrel's
  workloads (`clusters/kestrel-pilot/<staging|production>`), decided in
  K46 with PaaS.
- **Flux `v2.10.0`**, as the pilot: only the source and kustomize
  controllers, from the pinned `flux-install.yaml` (SHA-256
  `a8c838ccd9be5d30eba9df87cd229b7c4eb80c0049fba1bc3b9840829f267f28`)
  with the controller images pinned by digest
  (`ghcr.io/fluxcd/source-controller@sha256:611b6bca3eae95bcff471414d1fb14a4ab83d7f14e609cccef2bd389c121f37e`,
  `ghcr.io/fluxcd/kustomize-controller@sha256:37db29b25dae35b881a5e064acedb0cc954442da453a39eaa0eab7a90dbecc4e`). Each workload namespace has a
  least-privilege deployer service account. A merge into the deploy
  branch is the deploy.
- **Flux's source** on this Mac is PaaS `develop`, set up by PaaS (PAAS-3),
  not by Mesail. The node layer installs Flux's controllers with no source
  at all.
- `kubectl apply` by hand is allowed only for the node layer (Zot) and the
  node check. Everything else goes through Flux.

### 5. FYLO roots: one mount per app, the root one folder below it

FYLO refuses a root whose parent is not a mount point (FYLO ADR 0033
section 5.1; `ENOTVOLUMEROOT`), and refuses a root on the node's boot
disk (`ESYSTEMDISK`). So:

- The data area holds one folder per app: `<area>/<app>.vol/<app>`.
- **The node layer makes the folders**, before Flux applies anything:
  `scripts/k3s/node-folders.sh`, run as root through `mesail-devhost
  exec`, makes `/mnt/mesail-data/apps/<name>.vol` for every app that owns a
  FYLO root (directory, channels, messaging, attachments, notify, search,
  mail-in, mail-out, devicebox), plus `keycloak.vol` and `blobs.vol`, owned
  by uid and gid 10001 with mode 0700. It refuses a folder that exists with
  another owner and never deletes one, so it is safe to run again. Every
  Mesail image, Keycloak included, runs as uid 10001 (K42).
- **Static local PVs only:** one `local` PersistentVolume per folder
  (storage class `mesail-local` with no provisioner, `reclaimPolicy:
  Retain`, node affinity to the one node), and one PVC bound to it by
  `volumeName`. Retain keeps the data when a PVC is deleted. Not
  local-path: its default deletes the data with the PVC, and the kubelet
  would create a missing `subPath` folder as root, which a non-root pod
  under pod-security `restricted` cannot write into.
- Each FYLO-owning pod mounts only its own PV (its `<app>.vol` folder) at
  `/mnt/data`. The local volume's bind mount makes `/mnt/data` a mount
  point, and the app's root is `/mnt/data/<app>`. Each pod sees only its
  own app.
- Never a `hostPath`, on the node's boot disk or anywhere else.
- On this Mac the area is the dev host's ext4 data disk on HANGAR. On
  kestrel it is the Mesail-only area on ATLAS: `/Volumes/MESAIL/<app>`
  (ADR 0004 section 4) becomes `/Volumes/MESAIL/<app>.vol/<app>` (K46),
  opened by FYLO as a network root with leases on a `hard` NFS mount
  (needs a FYLO build with L1-5, DB-1 or later).
- The blob folder stays one shared folder (ADR 0007 section 7): the
  static PV of `blobs.vol`, bound to one PVC that attachments, mail-in,
  mail-out, the router and the SMTP edge all use (they run on the one node,
  so `ReadWriteOnce` allows it). Every one of them mounts it at `/blobs`,
  never nested inside another PV (for example at `/mnt/data/blobs`): the
  runtime would then make a root-owned mount folder inside that PV.

### 6. What does not change

- On-premise only, no cloud account, no hidden outbound traffic, run time
  never downloads (ADR 0007 sections 1 to 3, 5 and 8). The Floci rows in
  ADR 0007 section 5 now read: Lambda per service is a Deployment per
  service; the router serves the web bundles from its own image or a
  volume, not from Floci's S3; EFS is a static local PV per app on the data disk.
- One writer per FYLO root, the FYLO layout, bounded work per call, the
  outbox and the scheduler (ADR 0004 section 4, EVENTS.md).
- Native `ty start` runs (`scripts/native/run-all.sh`) stay the way every
  slice is tested.

### 7. Localhost only on this Mac

The development node is never exposed to the internet or the LAN:

- **The Mac:** every port on the Mac is a Lima forward with
  `hostIP: 127.0.0.1` (Zot's 15000 and the existing Mesail ports). The dev
  host has no shared or bridged network. PaaS's
  `tools/check_localhost_only.py --live` checks this.
- **Services:** no `LoadBalancer`, no external IPs, no `hostPort` on a
  non-loopback address, no Ingress to a public address, no Tailscale and
  no public DNS name (host names are `*.localhost`). A `NodePort` is
  allowed only because the guard keeps it inside the VM, and the Mac
  reaches it only through a `hostIP: 127.0.0.1` forward. The node layer's
  own Service (Zot) is `ClusterIP`, reached through a
  `kubectl port-forward --address 127.0.0.1` unit in the guest.
- **The K3s API:** the node layer does not forward it to the Mac; it is
  reached with `mesail-devhost exec sudo k3s kubectl ...`. Any later
  forward (for PaaS's tools) uses `hostIP: 127.0.0.1` and a port that does
  not clash with kestrel's. It is not bound to the guest's loopback,
  because the pods (Flux, CoreDNS) reach it through the node's address.
  Instead the guard (`node/service-cidr-guard.nft`) rejects the API,
  kubelet, kube-proxy, NodePort and flannel ports arriving on the VM's
  network interface `eth0`, so they answer only inside the VM.
- **The check:** `scripts/k3s/node-check.sh` fails when a Service is a
  `LoadBalancer` or has external IPs, when the Mac's port 15000 listens on
  anything but `127.0.0.1`, or when the guard is missing.

### 8. Where this Mac differs from kestrel, and why

| Part | kestrel's pilot | This Mac | Why |
| --- | --- | --- | --- |
| VM | its own Lima VM `paas-k3s-pilot`, 4 vCPU, 4 GiB | the existing `mesail` dev host (Lima, vz), 6 vCPU, 8 GiB | a third VM breaks the Mac's 2-VM cap; the dev host already has the `--vm=mesail` lock (Platform's choice) |
| Node name | `paas-k3s-pilot` | `mesail` | the dev host's name |
| Images and local volumes | K3s state and images in `/var/lib/rancher/k3s` on the VM's OS disk; local-path on the pilot's data disk on ATLAS | the dev host supervisor binds three folders onto a sparse K3s disk on HANGAR (made at 25 GiB, grown up to Platform's 30 GiB cap before it passes 85%; mounted by UUID at `/mnt/mesail-k3s`): `/var/lib/rancher/k3s` (state, images, containerd), `/var/lib/kubelet` (pod volume mounts) and `/var/log/pods` (container logs). They stay on the OS disk: `/var/log/containers` (only links into `/var/log/pods`), `/var/lib/cni` (tiny), `/etc/rancher` (configuration) and `/run/k3s` (memory only). Local-path and FYLO roots are on the existing data disk | the MESAIL BC's rule: nothing K3s writes may land on the VM's OS disk (already 63-76% full); development never uses ATLAS or HAVEN; HANGAR holds the VMs and virtual disks |
| Start at boot | `k3s.service` enabled at boot | `k3s.service` installed but never enabled; the dev host supervisor starts it after the image disk is mounted and bound | a K3s started before the bind writes to the VM's OS disk, the bind is then refused (the folder is not empty) and the whole dev host is blocked |
| Stopping and starting K3s | `systemctl stop k3s.service`, or `k3s-killall.sh` | the dev host supervisor's procedure (staged at `~/.local/share/mesail-devhost-staged/k3sdisk-v2/PROCEDURE.md`), used for every VM stop and hand-over. Stop: (1) `sudo k3s kubectl drain mesail --ignore-daemonsets --delete-emptydir-data --grace-period=-1 --timeout=150s`, so each pod gets its own grace period and the node stays cordoned, then wait up to 60 s until no container runs; (2) stop `zot-forward.service`, `develop-sites-forward.service` (PaaS `develop`'s forward, installed after `develop-sites` has a Ready pod) and `k3s.service`, each with its own `systemctl stop`; (3) TERM, then KILL, only leftover `containerd-shim-runc-v2` processes under `/var/lib/rancher/k3s/data`; (4) unmount the mounts below the binds, deepest first; (5) if `fuser -vm /mnt/mesail-k3s` shows anything, refuse the VM stop and retry every 15 s; otherwise unmount the binds and the disk with normal (never lazy) unmounts, then stop Docker and the VM. Start: the three binds are made only onto empty folders while K3s is stopped; `k3s.service` refuses to start without its mounts; the node stays cordoned until it is Ready, then the supervisor (and `install-node.sh`) runs `sudo k3s kubectl uncordon mesail`; not Ready in 3 minutes means it stays cordoned. `k3s-killall.sh` and `k3s-uninstall.sh` are never installed or run | K3s's unit has `KillMode=process`, so pods and shims outlive `systemctl stop`; on 2026-11-21 something wrote into `/var/lib/rancher/k3s` on the OS disk while the K3s disk was not mounted, and the next bind was refused. The drain stops pods with their own grace period (FYLO owners close cleanly) and nothing restarts; the killall script would unmount and remove the bind itself |
| Zot's store | its own 64 GiB disk on HAVEN | the HANGAR image disk | the same rule |
| Zot retention | the 3 most recently pushed tags | the last 2 digests | HANGAR is small (about 29 GiB free on 2026-11-21) |
| Mirror name | `registry.paas.local` | `registry.mesail.local` | Mesail's own images on this Mac; kestrel's manifests use kestrel's name (K46) |
| K3s API | forwarded to `127.0.0.1:16443` on kestrel | not forwarded; answers only inside the VM (the guard rejects 6443 on `eth0`); reached with `mesail-devhost exec sudo k3s kubectl ...` | other sessions on this Mac must not reach the cluster outside the dev host's lock; localhost only (section 7) |
| Zot Service | NodePort 30500, forwarded by Lima | `ClusterIP`, put on the guest loopback by a port-forward unit, forwarded by Lima to `127.0.0.1:15000` | the node layer opens no NodePort of its own (section 7) |
| Reach | the private front door and Tailscale serve chosen hosts (`lamp.del.ma`, `store.del.ma`) | nothing is served beyond this Mac: the only host ports are Lima forwards to `127.0.0.1` (Zot 15000 and the existing Mesail ports); the K3s API, kubelet and NodePorts stay inside the VM, whose Lima network the LAN cannot reach | the owner: the development platform is "for local development (localhost) and NEVER exposed to the internet" |
| Flux source | the PaaS repository (`staging`, `production`) over SSH with PaaS's deploy key | PaaS `develop`, path `clusters/mesail-dev/develop`, over SSH with PaaS's own read-only develop key (made by PaaS, never by Mesail; never a kestrel pilot title) | PaaS `develop` is the development copy of `staging` (the split, above) |
| Knative, Kourier, Headlamp | installed | not installed | Mesail uses plain Deployments (section 1); Headlamp may come later from the pilot's pin |
| Floci | none | keeps running beside K3s until K45 | today's blackbox suite stays green until K3s passes the same suite |
| Data area | ATLAS `/Volumes/MESAIL` (NFS) | the ext4 data disk on HANGAR | tests never use ATLAS |

## 9. State of the develop cluster on 24 December 2026

This section records facts. It does not change a decision above, except where
it says that the cluster differs. The cluster is PaaS `develop` at
`24e439b2`. It holds test data only.

### What runs

Every Mesail server part has a Deployment: 19 in total.

| Deployment | Needs (besides Keycloak and the router) |
| --- | --- |
| `mesail-router` | the `web` and `admin` screens in its image; the blob volume; the link secret |
| `mesail-keycloak` | its own volume; client secrets |
| `mesail-identity` | client secrets, a session key and a signing key; no volume |
| `mesail-directory`, `mesail-channels`, `mesail-messaging`, `mesail-devicebox`, `mesail-notify` | its own volume; client secrets |
| `mesail-search` | its own volume |
| `mesail-attachments` | its own volume; the blob volume; the link secret |
| `mesail-mail-in` | its own volume; the blob volume; client secret; link secret |
| `mesail-mail-out` | its own volume; the blob volume; client secret; the test DKIM private keys; the mail sink |
| `mesail-relay-sink` (test only) | the test DKIM public records; no volume |
| `mesail-smtp` | the blob volume; client secret; `mail-in` |
| `mesail-realtime` | its own volume; client secret; gateway secret; the call signing key |
| `mesail-calls` | the public call keys from `realtime`; no volume and no secret |
| `mesail-scheduler`, `mesail-scheduler-fast`, `mesail-scheduler-daily` | the scheduler client secret |

There are 12 volumes: one each for Keycloak, directory, channels, messaging,
devicebox, attachments, notify, search, mail-in, mail-out and realtime, and
one shared blob volume. `scripts/k3s/node-folders.sh` makes their folders.

| Secret or ConfigMap | Made by |
| --- | --- |
| Secret `mesail` (client secrets, session, signing, link and gateway keys) | PaaS `apps/k3s-pilot/mesail_secrets.py` |
| Secret `mesail-calls` | `scripts/k3s/calls.sh`, or the same PaaS tool |
| Secret `mesail-dkim` and ConfigMap `mesail-relay-sink-dkim` (test keys) | `scripts/k3s/dkim.sh` |

A difference from section 5: the blob volume is mounted at `/mnt/data/blobs`
in the router, `attachments`, `mail-in` and `mail-out`. In the last three it
sits inside the `/mnt/data` mount. Only the SMTP edge mounts it at `/blobs`.

### What is proven

- **The whole black-box suite** ran once on the cluster with the tests of
  Mesail `0fe1088e`: 188 tests, 183 passed, 0 failed, 5 skipped. The skips:

| Skipped test | Reason |
| --- | --- |
| `TestCallsAMadeUpJoinTokenIsRefused` | no runner set `MESAIL_CALLS_URL` in that run; `scripts/k3s/test.sh` sets it since MESAIL-92 |
| `TestFlowMailOutToAnOutsideAddressIsDeferredWithoutARelay` | it is for a stack without a mail sink; this cluster has one |
| `TestAcId16ExpiredChallengeIsRefused` | it waits 125 s and needs `MESAIL_PASSKEY_EXPIRY_TEST` |
| `TestK6ASmallDomainIsGoneSoonWhileABigOneIsRemovedInMinutes` | needs `MESAIL_K3_MEMBERS` |
| `TestK3SignInStaysQuickWhileADomainWithManyMembersIsRemoved` | needs `MESAIL_K3_MEMBERS` |

- **In a browser** (headless, 390 px and 1280 px, light and dark): a message
  appears in a second window without a reload; an email shows in a
  conversation; a second person sees a shared file; a notification appears in
  Activity; search finds a message, and finds nothing for a person of another
  domain. The image on the cluster has no Activity entry on wide screens, so
  Activity was checked on the narrow layout.
- **Test mail is signed.** The mail sink checked the DKIM signature of a test
  mail from `mail-out`, and it passed.
- **No mail leaves the cluster.** `mail-out` sends outside mail only to the
  mail sink, and direct delivery is off. A probe from `mail-out` to the
  internet (ports 443 and 25) was closed. `mail-in` could not reach the
  internet either. The sink has no probe (its image has no shell); its
  network policy allows no way out.
- **The SMTP port is closed to others.** The Service is `ClusterIP`, with no
  node port and no external address. No pod may connect to it. On the Mac it
  is reachable only on `127.0.0.1`, through the forward of the test runner.

### What is not there or not proven

- **No real call works.** The calls server runs with its signalling port only.
  The media port (UDP 8121) is not reachable, there is no TURN relay, and
  there are no call screens and no call client. AC-CL is not met.
- The calls black-box test is skipped by every runner.
- **The images are older than the code.** They were built from six commits,
  from `30340137` (router, identity, Keycloak) to `d2ee0b26`. So the cluster
  does not have the newest web screens (for example "Attach file" and
  "Download", and a tap on a notification that opens its conversation), and
  its calls health route does not yet report unreadable keys. This stays true
  until new images are deployed.
- The web image on the cluster is older than the buttons for upload and
  download. So nobody has uploaded or downloaded a file in a browser there.
- Browser push is off.
- No restart test: nobody checked that data is still there after a pod or the
  VM restarts.
- That only the router can reach `notify`, `search` and `realtime` is checked
  by tests of the policy files, not by a live probe.
- No test ran on a phone. No Linux or Windows test lane ran for these proofs.
- The steps in `deploy/k3s/README.md` were not run from an empty node in one
  go. The pieces were added one by one.
- Faults seen in the browser and not fixed: the sender's own copy of an email
  to another hosted domain says "Could not verify the sender"; the router's
  content security policy blocks two inline scripts of the web runtime.

## Consequences

- The kestrel deploy (K46) uses the same K3s version, settings, registry,
  push tool and deploy tool that every Mesail slice uses on this Mac.
- Floci leaves Mesail: after K45 nothing in Mesail runs Floci. The Floci
  rules of ADR 0007 section 4 (its own VM, its API never reachable, the
  egress container) are replaced by K3s network policies that deny
  outgoing traffic by default.
- The dev host grows from 6 to 8 GiB and gets a new image disk on HANGAR.
  It counts as one of the two VMs that may run at once, so it is taken
  down when no Mesail work needs it.
- New downloads, each pinned by SHA-256 or digest: the K3s files (copied
  from kestrel's checked cache), Zot, the two Flux controllers and skopeo.
- The Lambda parts of the images (the Lambda Web Adapter, the entrypoint
  that writes `.env` per function, the router's Lambda mode, the
  per-function queue) are removed after K45. Until then they stay, so the
  Floci stack keeps working.
- Docs that still describe Lambda in Floci (`CLAUDE.md`, SPEC's hosting
  line, OPERATIONS, `deploy/floci/README.md`, SLICES rule texts) are
  updated in K45, when the switch-over happens.
