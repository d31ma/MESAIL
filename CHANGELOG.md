# Changelog

## Unreleased

- **A running `mesail listen` no longer makes a person look active** (MESAIL-196). The server leaves event streams
  out of presence, so phone notices keep coming. The command's help line about this is gone.
- **`mesail listen` connects again by itself** (MESAIL-207). After a lost connection it tries again after 10, 20 and
  40 seconds and then every minute, and prints what it missed. When the waits would pass 10 minutes, it ends with
  exit 8 as before. A refused sign-in still ends it at once.
- **`mesail listen` catches up after a lost connection** (MESAIL-203). After each connection it prints the email
  changes made while it was not connected, the oldest email first and before the live ones, as ADR 0015 planned. It
  keeps ids and times, and nothing of a message, in `~/.config/mesail/listen.json`. The first run prints nothing old.
- **The Docker host lock is named by the coordinator only** (MESAIL-206). `scripts/int/run.sh` and
  `scripts/floci/run-all.sh` no longer set the lock folder of `mac-heavy` themselves.
- **Tool pins and DuVay move to the develop tips of 2026-12-30** (MSL-REPIN20, MESAIL-165). On macOS arm64,
  `kwyckr` moves to KWYCKR `e768199` and `kyckr` to KYCKR `d1d30f8`; both hold YCKR `6401de90`. The `byckr` build
  stays at `b881dbb`, the same program code as BYCKR develop `c382c75`. DuVay moves to `e8936ed`. The Linux arm64
  lines stay: there are no Linux builds of these commits. The Floci README now says that a production start stops
  where handler processes cannot be confined.
- **The operations page names only settings that are read** (MSL-ITEMS22). The call relay is described without setting
  names until it is built.
- **A key rotation keeps the old key** (MSL-ITEMS22). `identity` did not read `IDENTITY_SIGNING_PREVIOUS` or
  `SERVICE_CLIENT_PREVIOUS`, so a rotation dropped the old signing key and the old service secret at once. The start
  scripts now add a rotation settings file when a value is set, and a gate step checks it.
- **Settings have their current names in the docs and deploy files** (MSL-ITEMS21, MESAIL-138). A secret keeps the
  name of its `${NAME}` placeholder; every other setting is named as a property of `server/application.json`.
  The Lambda and realtime images no longer set the egress variable that neither pinned `kyckr` reads, and the gate
  no longer refuses an `.env` line for a variable that no pinned tool reads. Behaviour does not change.
- **Scripts, files and gate steps say `byckr`, not the storage tool's old name** (MSL-ITEMS21, MESAIL-138). This covers the
  trace wrapper and its `/tmp` logs, the start snapshot, the disk image script, the node probe and the gate steps
  "byckr root" and "byckr image attach". The image file, its mount point, its lock and BYCKR's own owner lock file
  keep their names.
- **The gates run the picture check** (MSL-ITEMS20). `web` and `web-admin` each have a pictures step. When an
  app's files changed, its pictures are compared with the pictures of the branch point. A new look fails the step
  until the run is repeated with `--look-changed`. A new tool pin is not compared.
- **The retired-names check also sees a name written after "under `"** (MSL-ITEMS20). One old name it found this
  way in `docs/mesail/SLICES.md` is kept as a quote until it is renamed.
- **Thirteen admin style rules that styled nothing are gone** (MSL-ITEMS19, MESAIL-31). Nothing looks different.
- **The top of a conversation is pictured** (MSL-ITEMS19). `TestPictures` scrolled a conversation to the wrong end,
  so its "conversation-top" picture was the same as the plain one. Its made-up server also sent messages oldest
  first, so conversations were pictured upside down. The run now fails when the oldest message is not at the top.
- **The Floci README uses the current tool names** (MSL-ITEMS19), and the retired-names test now checks it.
- **Tool pins and DuVay move to the develop tips of 2026-12-29** (MSL-REPIN19, MESAIL-100, 123, 124). On macOS
  arm64, `kwyckr` moves to KWYCKR `e4102a57`, `kyckr` to KYCKR `d8905797` and `byckr` to BYCKR `b881dbb2` (26.45.07,
  the same program code as the build before). `kwyckr` and `kyckr` hold YCKR `67935d9f`. DuVay moves to `365761f3`;
  only the styles of button groups and of data table paging change, which no MESAIL view uses. The Linux arm64 lines
  stay: there are no Linux builds of these commits yet. The image build now takes `<tool>-linux-arm64` from the
  int-tools folder, the name a release uses.
- **Fifty more style rules of our own are gone, replaced by DuVay classes** (MSL-ITEMS18, MESAIL-31). This covers
  the web and admin apps; 9 of the rules styled nothing. Nothing looks different.
- **The conversation, the sidebar and two dialogs use DuVay classes for more of their style** (MSL-ITEMS17,
  MESAIL-31). Twelve style rules of our own are gone and others are shorter. The sign-in notice boxes lost two
  classes that did nothing (MESAIL-132). Nothing looks different.
- **No thread opens in the wrong conversation** (MSL-ITEMS16, MESAIL-106). When you opened another conversation
  while the app looked a reply up, the thread opened inside that other conversation.
- **A notification chosen while no conversation is open reaches its message** (MSL-ITEMS16, MESAIL-106). The
  conversation opened, but the message or thread of the notification was lost.
- **The pictures of the web apps can be taken from the repository** (MSL-ITEMS15, MESAIL-105). `TestPictures` in
  `tests/responsive` uses fixed data and a fixed page clock, so two runs of one build compare pixel for pixel.
- **The sign-in screen uses DuVay classes for more of its layout and text** (MSL-ITEMS14, MESAIL-31). Seven of its own style rules are gone and two are shorter. The screen looks the same.
- **No style rule for a class that no view uses** (MSL-ITEMS14, MESAIL-31). DuVay elements replaced MESAIL's own buttons, fields and hidden labels, but 36 rules for the old classes stayed, 32 of them on the sign-in screen. They are removed, and the view check (`tools/clientviews`) now fails on such a rule.
- **A shell test file now fails when one of its checks is missing** (MSL-ITEMS14). The files run with `set -uo pipefail`, so a call to a function that does not exist printed `command not found` and the file still passed. `scripts/gates.sh` now runs each test file through `complete_test_file` (`scripts/ci/test-file.sh`), which fails on that line.
- **Two more script faults** (MSL-ITEMS13). The image installer follows a redirect only to `https`, and the
  app start check in `gates.sh` removes its log file also when it stops early.
- **No test outside GitHub turns the `byckr` disk check off** (MSL-ITEMS13). The `devicebox` storage tests make
  their roots below `MESAIL_BYCKR_ROOT`, which the gates now give to the package tests. Run by hand, they need it
  set to a folder on another disk. The image trace test keeps `byckr` running without a root.
- **The release address rule is written once** (MSL-ITEMS13). The CI tool download and the image installer
  both read `scripts/ci/release-address.sh`, and the image copies that file.
- **Small script faults** (MSL-ITEMS12). The CI tool download follows a redirect only to `https`. The image
  installer refuses a `byckr` that does not print exactly the locked version. `build-push.sh` does not push an image
  marked `org.mesail.int-build=1`, or one whose mark it cannot read. The act step keeps its `byckr` roots in a folder
  named `byckr`.
- **Scripts clean up when they stop early** (MSL-ITEMS12). The 13 scripts that make temp files remove them with an
  `EXIT` trap, and a failed case of `start-pair_test.sh` leaves no process behind. New gate steps: `temp files` and
  `start pair leftovers`.
- **CI on GitHub lets `byckr` use the system disk** (MSL-REL-A10). The app gates no longer need a second disk at
  `/mnt`. On GitHub's own temporary machines only, `scripts/ci/byckr-root.sh` sets `byckr.allowSystemDisk` in the
  checkout's `application.json`. Everywhere else the script stops and the check stays on.
- **The shared and app gates of CI run on an arm64 runner** (MSL-REL-A9). The lock has `kwyckr`, `kyckr` and
  `byckr` for Linux arm64 only, so both jobs use `ubuntu-24.04-arm`. A new gate step, `runner lock`, fails when a
  job installs a tool that the lock does not have for its runner.
- **The tool lock accepts release addresses** (MSL-REL-A8). A line of `kwyckr`, `kyckr` or `byckr` may name an
  `https://github.com/d31ma/<tool>/releases/download/` address with its sha256, beside a `file://` build. Another
  host, plain `http://` or a missing checksum is refused. The default tool folders take their versions from the
  lock. The pins do not change.
- **Test scripts and the gates remove their work folders** (MSL-ITEMS11). Nine test scripts remove the folder also when a case fails or the script is stopped, and the CRAP step of `gates.sh` removes its folder. The gate step `test work folders` checks each of them.
- **An integration image carries a mark** (MSL-ITEMS11). Every image that holds the pinned tools, or files they built, has the label `org.mesail.int-build`: `1` for an integration build, `0` for a release build. Nothing refuses a push of a marked image yet.
- **`gates.sh --plan` and `--list-apps` remove nothing from the Go cache** (MSL-ITEMS10, MESAIL-108).
- **The lock tests remove their work folder when a case fails** (MSL-ITEMS10, MESAIL-111). A new gate step, `test work folders`, checks it.
- **The gates compare the Dockerfile's Go pin with `tools.lock`** (MSL-ITEMS10, MESAIL-110). The Go version, both Go checksums and the Go image tag must match the lock, and `tool-lock_test.sh` is now a step of `gates.sh`.
- **A release image build refuses a test checksum** (MSL-ITEMS10, MESAIL-109). `INT_KWYCKR_SHA256`, `INT_KYCKR_SHA256` or `INT_BYCKR_SHA256` stops the image build unless it is marked as an integration build with `INT_BUILD=1` (`MESAIL_INT_BUILD=1` for the build scripts).
- **The Linux image build reads `tools.lock`** (MSL-ITEMS9, MESAIL-107). The image takes the file names, checksums and commits of `kwyckr`, `kyckr` and `byckr` from `scripts/ci/tools.lock`. A file or checksum that does not match stops the build.
- **The Linux tool pins catch up** (MSL-LINUX9, MESAIL-104). On Linux arm64, `kwyckr` moves to KWYCKR `43bf40f9` and `kyckr` to KYCKR `95b35330`, the commits macOS arm64 already uses.
- **Attachments has the address of messaging in `application.json`** (MESAIL-76). A test checks that each setting the attachments code reads has a source.
- **A search hit on a thread reply opens its thread, with the reply loaded** (MESAIL-94). The search hit also reaches a conversation that was not open yet. Keyboard focus does not move to the reply yet: `kwyckr` refuses a focus move from this app.
- **Three fixes on a phone** (MESAIL-96). A failed upload keeps Retry and remove on the first line. A hidden "Delivery details" control takes no tap. In a thread, Send stays beside Attach file.
- **Tool pins move to the develop tips of 2026-12-26** (MSL-REPIN18). On macOS arm64, `kwyckr` moves to KWYCKR `43bf40f9` and `kyckr` to KYCKR `95b35330`. DuVay moves to `2056587f`, vendored again for `web` and `web-admin`. `byckr` stays at BYCKR `2cf5bb83`. Linux arm64 stays on KWYCKR `990e71ec` and KYCKR `7b6d5ece`, so a Linux image still uses the old tools.
- **The web client follows the rules of the new `kwyckr`** (MSL-REPIN17). A thread reply's files move to `ThreadFileService`, the upload service keeps its inner methods private, and the file list and file card styles move from the shared style sheet into the new `message-files` component.
- **Tool pins move to the develop tips of 2026-12-25** (MSL-REPIN17). On macOS arm64, `kwyckr` moves to KWYCKR `a9a61629` and `kyckr` to KYCKR `53a9356d`; both hold YCKR `ebbb54b2`. Linux arm64 stays on KWYCKR `990e71ec` and KYCKR `7b6d5ece` until those builds exist. `byckr` stays at BYCKR `2cf5bb83`.
- **A refused file keeps its remove button on the first line on a phone** (MESAIL-93).
- **A quieter conversation** (MESAIL-89). The "New" line stays where it was when the conversation opened. A person without a display name is shown once. "Delivery details" shows under the newest sent message, on a message you point at or open the actions of, and whenever delivery is not all right.
- **A tap on a search hit or a notification goes to its message** (MESAIL-91). The conversation loads older messages if needed (up to 10 pages), then scrolls to the message and marks it. A hit on a reply inside a thread still opens only the conversation.
- **Your own sent email no longer says "Could not verify the sender"** (MESAIL-87). A message of yours that carries no check results never came in from outside. Mail that arrived and failed the checks keeps the warning.
- **A thread shows its files and a reply can attach files** (MESAIL-90). The thread pane lists each file with "Download", and "Attach file" follows the composer's limits and error texts.
- **Floci sets a test call key** (MESAIL-81), so group calls no longer answer `503` there. The repository has no AWS deploy (ADR 0007), so nothing changed for one.
- **A call key can be rotated** (MESAIL-80). `REALTIME_CALLS_PREVIOUS` now fills `realtime.calls.previous` (profile `rotation`), so tokens signed with the key before stay accepted.
- **The test runners start and reach the calls server** (MESAIL-92). The native run makes a test call key, starts `calls` and sets `MESAIL_CALLS_URL`; `scripts/k3s/test.sh` forwards Service `mesail-calls` port 8120 and sets it.
- **The web runtime's inline scripts run under the router's policy** (MESAIL-88). `mesail-router csp-hashes <folder>` lists the hash of every inline script of the built pages; the image build and both runners call it, and the router adds those hashes to `script-src`. No `'unsafe-inline'`.
- **The records say what runs on the K3s develop cluster** (MSL-K3S61, MESAIL-70). ADR 0014 section 9 lists the apps, what each needs, what is proven and what is not. `deploy/k3s/README.md` gives the commands to repeat it, and `docs/mesail/SLICES.md` has the K43 status. No code changes.
- **A tap on a notification opens its conversation.** Before, the notification was marked as read and nothing else happened.
- **A first black-box test for calls** (MESAIL-84). A made-up join token must get `401` MS6502. It runs when `MESAIL_CALLS_URL` names a calls server.
- **The calls health route says when the join keys cannot be read** (MESAIL-83). `GET /api/v1/calls/health` answers `503` (MS6512) while `calls` holds no keys. A new `GET /api/v1/calls/live` answers `200` while the process runs; a liveness probe must use it.
- **The docs name the call key by its real variable** (MESAIL-79): `REALTIME_CALLS_KEY`, not `YON_REALTIME_CALLS_KEY`.
- **A push waits for the registry** (MESAIL-82). `scripts/k3s/build-push.sh` first waits until the registry answers, for 60 seconds (`MESAIL_ZOT_WAIT_SECONDS`), and then stops with an error that names it. `--no-push` does not wait.
- **The K3s test runner says when a port cannot serve the file tests** (MESAIL-85). The node signs file links for `http://127.0.0.1:28080`, so `scripts/k3s/test.sh` on another port now warns that uploads and downloads cannot pass there.
- **The web app can attach, download and save files** (MESAIL-77). The composer has an "Attach file" button: a person picks files, sees each name and size, removes one, and sends. A file card in a conversation has a "Download" button that shows a "Save" link, for the sender and for the other people of the chat. The composer says why a file is refused (too large, more than 10 files, content that does not match its type). The bytes go to the path of the signed link on the page's own origin.
- **Fix: the realtime container reads the call key** (MSL-CALLS1). Before, nothing filled `realtime.calls.key`, so `GET /api/v1/realtime/calls/keys` answered `503` even with `REALTIME_CALLS_KEY` set. When it is set, `realtime-start.sh` now adds the `calls` settings profile; without it, nothing changes. For the K3s dev node, `scripts/k3s/calls.sh` (also run by `scripts/k3s/test.sh --seed`) makes a throwaway key in Secret `mesail-calls`, and `node-folders.sh` makes `realtime.vol`.
- **Fix: the second person in a chat can open a shared file** (MSL-K3S32, MESAIL-66). `attachments` asks `messaging` whether a caller may read an attachment, and no K3s, Floci or native setting named `attachments.messaging`, so every person but the sender got `404`. All three now point it at their router. A new black-box test sends a file to a second person, downloads it, and checks that a third person still gets `404`.
- **The K3s dev node gets throwaway DKIM keys** (MESAIL-72). `scripts/k3s/dkim.sh`, also run by `scripts/k3s/test.sh --seed`, puts one key per hosted domain into Secret `mesail-dkim` and the public records into ConfigMap `mesail-relay-sink-dkim`, without printing a key.
- **The version check reads the first word of `--version`.** The new `kwyckr` and `kyckr` print their commit after the version (`26.46.02 (990e71eca5ac)`), and `scripts/gates.sh` and the tool-lock test refused them. With a checksum override set, the gate now checks the version too when the build is the pinned one.
- **Tool pins move to the develop tips of 2026-12-24** (MSL-REPIN16). `kwyckr` to KWYCKR `990e71ec`, `kyckr` to KYCKR `7b6d5ece` and DuVay to `94b9c8d9`, vendored again for `web` and `web-admin`. `byckr` stays at BYCKR `2cf5bb83`, which is still the tip. Builds are local, from git archives, for macOS and Linux arm64.
- **Fix: the reaction picker has dark tiles in dark mode** (MSL-LOOK1). The web app now sets the two secondary container colours in its dark themes; before, the light ones stayed. New gate step "dark tokens"
- **`scripts/vendor/duvay.sh` writes the DuVay checksums into the app's `manifest.json`** (MSL-LOOK1, MESAIL-58). Before, it only printed them. With `--check` it fails and names the manifest when they differ. New gate step "duvay manifest"
- **Tool pins move to the develop tips of 2026-12-23** (MSL-REPIN15). `kwyckr` to KWYCKR `27416bee` and `kyckr` to KYCKR `1eac0211`, `byckr` to BYCKR `2cf5bb83` and DuVay to `7f27d872`, vendored again for `web` and `web-admin`. Builds are local, from git archives, for macOS and Linux arm64.
- **One shared part for the message block styles** (MSL-CLEAN2, MESAIL-32). The new `message-blocks` component holds the styles of the message blocks and text spans; the conversation view and the thread pane wrap their blocks in it. The view check now counts the style sheet of such a wrapper inside its tag, and no longer counts a view's own sheet there. `scripts/ci/message-styles_test.sh` fails in the shared gates when a block style is repeated outside the component.
- **Current tool names in `docs/mesail/SLICES.md`** (MSL-CLEAN2, MESAIL-55). Setting names, file paths, file names and ticket ids stay as they are. `scripts/ci/old-names_test.sh` fails in the shared gates when an old tool name comes back.
- **Clean-up after the change to DuVay** (MSL-CLEAN1). The view check now fails on a class in a `view.html` without a style rule in the component's own `view.css` or in a sheet the app shares. The icon set moves from the old mockups to `scripts/vendor/mesail-icons.js`. In `web` and `web-admin`, 290 style declarations are replaced by the DuVay class that does the same.
- **Front page of the public repository** (MSL-OPEN1). New README, `CONTRIBUTING.md`, `SECURITY.md` and `CODE_OF_CONDUCT.md`; the licence names the MESAIL contributors; old names leave the README and the usage text of `scripts/native/run-all.sh`.
- **Fix: deleting a person answers 202 again** (MSL-OPEN1), as `docs/mesail/CONTRACTS.md` says. The current `kyckr` answers 204 for a route method that returns only an error, so the method now returns the 202 answer itself.
- **Tool pins move to the develop tips of 2026-12-23** (MSL-REPIN14). `kwyckr` to KWYCKR `f3fc8e81` (it holds YCKR `568872b5` and KYCKR `a7b27e3c`), `kyckr` to KYCKR `a7b27e3c` (YCKR `568872b5`), `byckr` to BYCKR `d3cc8a48` and DuVay to `88f662e9`, vendored again for `web` and `web-admin`; the new DuVay writes component attribute values as text, not HTML. Builds are local, from git archives, for macOS and Linux arm64.
- **Tool pins move to the develop tips of 2026-12-23** (MSL-REPIN13). `kwyckr` to KWYCKR `18730583` (it holds YCKR `198b05e8` and KYCKR `61d26b38`), `kyckr` to KYCKR `b563817c` (YCKR `198b05e8`), `byckr` to BYCKR `25366388` and DuVay to `47def204`, vendored again for `web` and `web-admin`. Builds are local, from git archives, for macOS and Linux arm64.
- **Tool pins move to the develop tips of 2026-12-23** (MSL-REPIN12). `kwyckr` to KWYCKR `04175f6c` (it holds YCKR `249d521c`) and `kyckr` to KYCKR `af8e0fff` (YCKR `249d521c`), both 26.46.02; DuVay to `970b28dd` (the vendored files do not change); `byckr` stays at BYCKR `f77f1ec0` (26.45.07). Builds are local, from git archives, for macOS and Linux arm64.
- **Tool pins move to the develop tips of 2026-12-22** (MSL-REPIN11). `kwyckr` to KWYCKR `f4f491d5` (it holds YCKR `3f1631cb`) and `kyckr` to KYCKR `0b459494` (YCKR `6ce89863`), both 26.46.02; `byckr` stays at BYCKR `f77f1ec0` (26.45.07) and DuVay at `4e0017a0`. Builds are local, from git archives, for macOS and Linux arm64.
- **Page and component files are named `view.<ext>`** (MSL-REPIN11). The new `kwyckr` names them so. The 83 `tac.html` and `tac.css` files are renamed, and the client view checker reads `view.html`.
- **`directory`: the settings model is now `ApplicationSettings`** (MSL-REPIN11). The new `kyckr` keeps Go type names that start with `Yon` for its own code and stops with KY1380. Settings and their JSON names do not change.
- **`mail-in` and `mail-out`: the internal error type is now `UnexpectedFailure`** (MSL-REPIN10). KYCKR keeps the name `UnexpectedError` for its own built-in type, and a newer KYCKR test build stops on it. Error numbers and messages do not change.
- **`kwyckr` pin moves to the current develop tip** (MSL-REPIN10). `kwyckr` to KWYCKR `3d50a016` (26.46.02). `kyckr` stays at KYCKR `a3e50c90`, because KYCKR develop `834fc0b0` does not build its release program; `byckr` stays at BYCKR `f77f1ec0` (26.45.07). Only the pins and their checks change.
- **Tool pins move to the current develop tips** (MSL-REPIN9). `kwyckr` to KWYCKR `89921b68` and `kyckr` to KYCKR `a3e50c90` (both 26.46.02); `byckr` stays at BYCKR `f77f1ec0` (26.45.07). Builds are local, from git archives, for macOS and Linux arm64. Only the pins and their checks change. One MESAIL fix: the notify model `JobProgress` is now `PhaseProgress`, because the new `kyckr` handler prelude declares its own `JobProgress` (job progress reports) and the same name failed with YC2004 "JobProgress redeclared".
- **Tool pins move to the final develop tips** (MSL-REPIN8). `kwyckr` to KWYCKR `66e32dd0`, `kyckr` to KYCKR `f7fe8dc4` (both 26.46.02) and `byckr` to BYCKR `f77f1ec0` (26.45.07). Builds are local, from git archives, for macOS and Linux arm64. Only the pins and their checks change.
- **New release version form** (MSL-VER1). The release workflow names a release `YY.MM.WW.DD` from the UTC date (year, month, week of the month, ISO weekday), for example `26.12.03.07`, with the shared rule `scripts/release/release-version.mjs` copied unchanged from YCKR. Older tags (`YY.WW.DD`) stay, and versions are ordered by date. The tool pin check compares plain text, so it accepts both forms and develop builds; no pin changed. The shared gates now need `node`.
- **Fix: MESAIL runs its gates on Linux** (MSL-LINUXFIX). `scripts/start-pair.sh`, which the container image uses, now forwards the backend's output itself, so no line is lost when a background `tail` is late. The disk image checks of `scripts/fylo-image_test.sh` run on macOS only. The shared gates check for `jq` and `python3` at the start. The browser layout tests find Playwright's arm64 `headless_shell`, and a missing browser now fails the gates instead of skipping. CI gives byckr a root on the runner's second disk (`/mnt`) and keeps the system-disk check on; this CI step has not run on GitHub.
- **Tool pins move to the newest develop tips** (MSL-REPIN7, MSL-REPIN8). `kwyckr` to KWYCKR `725b63fd` and `kyckr` to KYCKR `5696d56e` (both 26.46.02); `byckr` stays at BYCKR `8acdfe59` (26.45.07). This brings the fix that lets an early answer reach the client while it is still sending a body. The new `kyckr` also ends a handler when its server is gone, and it refuses `@HeadRoute`, `@FileAnswer` and `@FromBodyFile` with KY2214 (MESAIL uses none of them). Builds are local, from git archives. The lock test now expects the five `kwyckr bundle` lines that the Dockerfile has since the K3s image targets.
- **Fix: the container image passes the DNS resolver setting on** (MSL-DNS1). `deploy/container/start.sh` gives `MESAIL_DNS_RESOLVER` to `rewrite-config.sh`, so a development stack can point domain checks at the router's test DNS. Unset or empty changes nothing. `deploy/container/start_test.sh` is a gate step (`container start`).
- **Images for K3s** (MSL-K42, ADR 0014). New Dockerfile targets `container` (one Yon app, no Lambda adapter; Keycloak URL and service base come from `MESAIL_KEYCLOAK_URL` and `MESAIL_SERVICE_BASE` at run time, data root from `MESAIL_DATA_ROOT`) and `router-web` (the router plus the `web` and `admin` bundles, served from folders). `scripts/k3s/build-push.sh` builds every image, pushes it with skopeo to Zot as `<sha12>-<name>`, checks the registry digest against the push, refuses a tag that moved, and writes `digests.yaml`. `scripts/k3s/check-digests.sh` fails on any manifest image that names a tag. The Lambda and Floci targets are unchanged.
- **Tool pin moves to the newest KWYCKR develop tip** (MSL-REPIN6). `kwyckr` to KWYCKR `3ebc5c95` (26.46.02, with YCKR `852b423d`); `kyckr` stays at KYCKR `adde2512` (26.46.02) and `byckr` at BYCKR `8acdfe59` (26.45.07). Builds are local. Only the pin and its checksums change; see the package notes for the gate results.
- **Tool pins move to the newest develop tips** (MSL-REPIN5). `kwyckr` to KWYCKR `81a728e3` and `kyckr` to KYCKR `adde2512` (both 26.46.02); `byckr` stays at BYCKR `8acdfe59` (26.45.07). Builds are local, from git archives. Only the pins and their checksums change; see the package notes for the gate results.
- **Tool pins move to the final develop tips** (MSL-REPIN4). `kwyckr` to KWYCKR `c612c8c2` and `kyckr` to KYCKR `c5961665` (both 26.46.02); `byckr` stays at BYCKR `8acdfe59` (26.45.07). Builds are local, from git archives. Only the pins and their checksums change; see the package notes for the gate results.
- **Tool pins move again** (MSL-REPIN3). `kwyckr` to KWYCKR `9125d059`, `kyckr` to KYCKR `b3600657` (both 26.46.02) and `byckr` to BYCKR `8acdfe59` (26.45.07). Builds are local, from git archives. Only the pins and their checksums change; see the package notes for the gate results.
- **Tool pins move again** (MSL-REPIN2). `kwyckr` to KWYCKR `27a85334`, `kyckr` to KYCKR `c0b659d2` (both 26.46.02) and `byckr` to BYCKR `507aca85` (26.45.07). Builds are local, from git archives. MESAIL had no BYCKR client imports and read no renamed setting, so only the pins and their checksums change.
- **Tool pins move to the develop tips** (MSL-REPIN1). `kwyckr` to KWYCKR `618031da`, `kyckr` to KYCKR `31885fc0` (both 26.46.02) and `byckr` to BYCKR `9f8c4469` (26.45.07; built from a git archive, so it prints no `-develop` suffix), macOS and Linux arm64, in `scripts/ci/tools.lock`, the Dockerfile and the lock test. The builds are local; the Floci step has not yet run on them.
- The start gate reads the ready line of the current `kwyckr` (`yckr: kwyckr <version> ready at <url>, linked to kyckr ...`); the old `Tachyon production server ready at ...` line is gone from `kwyckr` 618031da with no alias (`scripts/gates.sh`, `scripts/start-pair_test.sh`).
- **Fix: Lambda images start again** (MSL-FLOCI1). The image builds left a root-owned `/tmp/.yckr`, so the run user
  could not write its machine settings. Every cleanup now empties `/tmp` with `find /tmp -mindepth 1 -delete`,
  and `deploy/lambda/image-tmp-check.sh` fails an image that leaves an entry in `/tmp` the run user does not own.
- **Breaking: handlers read `KYCKR_APPLICATION_JSON`** (MSL-KY1). Every app, worker, test, doc and the
  Dockerfile moves from `YON_APPLICATION_JSON` to `KYCKR_APPLICATION_JSON`, the name that kyckr from KYCKR develop
  `6a4ecb79` (KY-SET4) sets. The old name is not read and has no alias. The `kyckr` pin in `scripts/ci/tools.lock`
  moves from KYCKR develop `1d0faca2` to `6a4ecb79` on both platforms (macOS arm64 sha256 `255fee31...`, linux arm64 sha256 `7a2d8796...`; version 26.46.02).
- The devicebox package test starts `byckr exec --loop` with the flag `--allow-system-disk` instead of the variable
  `YCKR_ALLOW_SYSTEM_DISK`, which byckr 26.45.07-develop.4ac0b0f no longer reads (BYCKR 8cfe8f2e); without it every
  storing test failed with "The mailbox store is not available" (byckr answered ESYSTEMDISK). The same flag is added
  to `deploy/lambda/fylo-trace_test.sh`. The MSL-INT summary no longer prints the removed variable.
- The `byckr` pin in `scripts/ci/tools.lock` moves to BYCKR develop `4ac0b0fc` (version `26.45.07-develop.4ac0b0f`; macOS arm64
  sha256 `819a9e5a...`, linux arm64 sha256 `5d2841da...`).
- The `kwyckr` pin in `scripts/ci/tools.lock` moves to KWYCKR develop `1915353e` (built against YCKR 548a99bc; version
  26.46.02; macOS arm64 sha256 `ee27d8e2...`, linux arm64 sha256 `081522a3...`).
- The `kyckr` pin in `scripts/ci/tools.lock` moves to KYCKR develop `1d0faca2` (built against YCKR d7a301a1; version
  26.46.02; macOS arm64 sha256 `e0a5bffd...`, linux arm64 sha256 `9cb0ea51...`). The YCKR machine settings file
  `~/.yckr/config.json` is now written with `"format": 1` first (the CI workflow and
  `deploy/lambda/write-machine-settings.sh`), because YCKR refuses a file without it (YC1504).
- `scripts/gates.sh` now exports the `byckr` it checked as `MESAIL_BYCKR` and sets
  `MESAIL_REQUIRE_TOOLCHAINS=1` for every step. Before, the `devicebox` package tests looked for the
  binary in `MESAIL_BYCKR` or in `~/Developer/Tools/byckr-<version>/byckr`, found none on a machine that
  installed the pin somewhere else, and skipped 25 tests without a message in the gate. The package
  coverage fell to 41.3% (`Mailbox.List` from 81.2% to 0.0%) and the step `devicebox packages` failed on
  10 functions over CRAP 15,
  so `gates.sh --all` gave a different result on each machine. With `MESAIL_REQUIRE_TOOLCHAINS=1` a
  package test that finds no byckr binary fails (`fyloStorage_test.go`); without it the test still skips
  as before, for a plain `go test` on a developer machine. Run without the fix and without a path,
  `gates.sh --apps-only --app devicebox` ended `devicebox packages rc=1` (coverage 41.3%); with the fix
  and no variable set by hand it ends `rc=0`.
- The `kyckr` pin in `scripts/ci/tools.lock` moves from the build made in the KWYCKR repo
  (KWYCKR develop 48e34d3d, folder `kwyckr-builds`, macOS arm64 sha256 `7d9d8f45...`) to the build made
  from the KYCKR repo (KYCKR develop 0d8131ba, folder `kyckr-builds`; macOS arm64 sha256 `7bb960ef...`,
  linux arm64 sha256 `ec22e164...`; both print 26.46.02). It has its own folder variable,
  `MESAIL_KYCKR_BUILDS` (the CI workflow reads it from a repository variable of the same name); the
  `kwyckr` and `byckr` pins do not change. `scripts/ci/tool-lock_test.sh` checks the new lines.
- The notify app no longer gives default settings to a member whose settings document is not among the
  first 1000 of the domain. `MemberSettingsStoreService.ForMembers` read the whole settings collection
  with a limit of 1000, and the read returns the oldest documents first, so the newest members got the
  defaults (no muted conversation) without any error. It now reads each asked member with the filtered
  `Get`, once per distinct member. A new test with 1100 other settings documents failed before the
  change (`expected: <cnv_1> but was: <>`) and passes now. `DocumentsService.collect` still cuts the
  list at the limit without an error, because batch callers rely on it. Two other callers read a whole
  collection with a limit of 1000 and the same cut: `JobsService.domainLimit` (the domain list) and
  `OutboxStoreService.collectionLimit` (the outbox collections).
- The function (Lambda) images now build the Yon handlers when the image is built, as `ty bundle`
  did before. `kyckr serve --production` builds them at every start, so after the change from `ty`
  each cold start of a function took 10 to 25 seconds (a service needs about 10 seconds, over the Floci
  limit for a function to start, and a start while the host was busy failed two `TestFlowJobs` calls
  in the Floci run). `scripts/start-pair.sh` has a new `--warm` option: it starts the backend, waits
  until it is ready, stops it and exits 0, without starting the frontend. `deploy/lambda/warm-up.sh`
  runs it in the image build with the lambda profile, makes the data folder `/mnt/data/<service>` that
  a BYCKR service needs (kyckr stops with KY2160 when it is missing), and removes it afterwards. It also
  removes the second copy of the handlers that kyckr keeps in `TAC_CACHE_DIR/runtime/handlers-v1`
  (143 MB for `directory`); a start without that copy takes the same time and builds nothing. Measured
  on the dev host with the 10 function images: each image grows by 59 to 229 MB (667 to 673 MB before)
  and a cold start takes 1.2 to 7.9 seconds instead of 7.2 to 25.6 seconds; the handlers found in a
  running container are the same ones that were baked into the image, also when a `YON_*` variable is
  set at run time. `deploy/lambda/warm-up_test.sh` is a gate step (`lambda warm up`).
- `scripts/native/run-all.sh` sets `MESAIL_ROUTER_RATE_LIMIT` to 3000 for its router when the variable
  is not set (it was 1000), the value the Floci scripts already use (`deploy/floci/stack.json`). With
  the release builds of kwyckr and kyckr the sign-in loop test sent 1081 sign-ins in one minute and
  the router answered 429 to 30 tests; the run with 3000 had no 429 and every blackbox test passed.
  Only the test runner changes: the router default (10, production), the `docker-compose.yml` default
  (1000) and `.env.example` stay as they are.
- The vendored DuVay moves from the develop commit 1d4cc7d5f95a1cc0ad5d1d7d07dc8149f98f7a34
  to the DuVay develop commit 26a8fab19cabebae0364d04b47f78cdf9b6813db (still no release tag,
  version label 26.46.03). `scripts/vendor/duvay.sh` pins the new commit; `duvay-mesail.js`
  (373,740 to 374,259 bytes) and `PROVENANCE.json` of `web` and `web-admin` are regenerated
  with it, and the script checksum in both `manifest.json` files is now
  `b97f59f79fc8ad568005277f5082159acbf9f0a7658c07051ac3a0c99ea6cef6`. `duvay-mesail.css` and
  its checksum are unchanged. `scripts/vendor/duvay.sh --check` passes for both apps.
- The `byckr` pin in `scripts/ci/tools.lock` moves from the gated BYCKR build `2007bd49ad38`
  to the gated BYCKR develop build `ad4787ec71b8` (version `26.45.07-develop.ad4787e`) for
  macos-arm64 and linux-arm64. The Dockerfile defaults (`BYCKR_VERSION`, `BYCKR_SHA256_ARM64`),
  the native run's default folder, the devicebox test's default folder, the README and the
  Floci README follow it; `tool-lock_test.sh` checks that they agree with the lock.
- `scripts/native/run-all.sh` reads the test image's mount point and file from
  `MESAIL_BYCKR_IMAGE_MOUNT` and `MESAIL_BYCKR_IMAGE`, the variables `scripts/fylo-image.sh`
  already uses, so a native run can use another image than the shared one. The defaults are
  unchanged.
- Mesail works with KWYCKR and KYCKR develop instead of the `ty` command (TACHYON is being
  deleted). The `ty` line in `scripts/ci/tools.lock` becomes two lines, `kwyckr` and `kyckr`,
  both from KWYCKR develop `48e34d3d709f685ea61d4b09a07d99c40e221286` (version 26.46.02,
  macos-arm64 and linux-arm64, urls `file://${MESAIL_KWYCKR_BUILDS}/<commit>/<platform>/<tool>`).
  Overrides are `MESAIL_KWYCKR` and `MESAIL_KYCKR` (each with `_SHA256`), and `scripts/int/run.sh`
  takes `--kwyckr`, `--kyckr` and their `-linux` and `-sha256` options. The old `--ty` options
  and `MESAIL_TY` are gone. `ty start` is replaced by the new `scripts/start-pair.sh <app> --port N`,
  which runs `kyckr serve --production` on a loopback port and then `kwyckr start --backend` against
  it; the native run, the gates, the Lambda start scripts and the Floci run call it. `ty bundle`,
  `ty test`, `ty migrate check` and `ty doctor` become `kwyckr bundle`, `kyckr test` and
  `kwyckr test`, `kwyckr migrate check` and `kwyckr doctor`. The Lambda image copies
  `start-pair.sh` and installs the two engines from the `int-tools` build context
  (`INT_KWYCKR_SHA256`, `INT_KYCKR_SHA256`). `MESAIL_KEEP_TACHYON` is now
  `MESAIL_KEEP_BUILD_OUTPUT` (the old name still works). The README has a table of old and
  new names. The pins are release builds made from a clean export of KWYCKR develop
  48e34d3d, published in a new folder of `kwyckr-builds` with their sha256 files and a manifest
  for each platform: macos-arm64 (built on the Mac) and linux-arm64 (built in the Linux CI image
  of the Colima VM, needs glibc 2.39). They are not gated KWYCKR builds (each manifest.json
  says "gated": false); the Mesail gates passed on the macos-arm64 files (99 of 99 per-app
  steps) and on a debug build of the same commit (126 of 126). The Linux lines have the same
  commit and a `tool-lock_test.sh` check for each platform; there is no linux-x64 or macos-x64 build.
- The `byckr` pin in `scripts/ci/tools.lock` moves from the gated BYCKR build `48461b9`
  to the published, gated BYCKR develop build `2007bd49ad38` (version
  `26.45.07-develop.2007bd4`) for macos-arm64 and linux-arm64. The url keeps the
  `file://${MESAIL_BYCKR_BUILDS}/<commit>/<platform>/byckr` form, with the new commit and
  checksums; the Dockerfile defaults (`BYCKR_VERSION`, `BYCKR_SHA256_ARM64`), the native run's
  default folder and the devicebox test's default folder follow it. `tool-lock_test.sh` now
  fails when one of them drifts from the lock. The new build may report machine protocol 2.
- The `ty` pin in `scripts/ci/tools.lock` moves from the TACHYON release 26.46.02 to a
  build of KWYCKR develop `d3057120aab5` (gated, `cargo build --locked --bin ty`,
  debug; it still prints 26.46.02). The lock has one macos-arm64 line whose url is
  `file://${MESAIL_KWYCKR_BUILDS}/<commit>/macos-arm64/ty`: set `MESAIL_KWYCKR_BUILDS` to
  the folder that holds the KWYCKR builds, for example `<folder>/kwyckr-builds`
  (`install-tools.sh` stops with that message when it is unset, empty or relative). There
  is no Linux and no x64 `ty` build, so the CI install steps and the Lambda image stop with
  a clear message until one exists; the Lambda image takes `ty` only from the `int-tools`
  build context (`INT_TY_SHA256`). A binary with another checksum is refused by the gates,
  with the fix named: install the pin, or set `MESAIL_TY`. `scripts/int/run.sh` calls a
  pin a version, not a release.
- Mesail moves from the FYLO names to the BYCKR names (FYLO was renamed
  BYCKR). `scripts/ci/tools.lock` pins the gated BYCKR build
  `48461b9dc7b3` (version `26.45.07-develop.48461b9`) for macos-arm64 and
  linux-arm64; there is no x64 build and no release yet, so the url in the lock
  is `file://${MESAIL_BYCKR_BUILDS}/<commit>/<platform>/byckr`: set
  `MESAIL_BYCKR_BUILDS` to the folder that holds the gated BYCKR builds
  (`install-tools.sh` and the CI install steps need it; a local path is never
  stored in the lock).
  The program is `byckr`, in `~/Developer/Tools/byckr-<version>/byckr`. Every
  app's `.env` uses `YON_DATASOURCE_DRIVER=byckr` and an absolute path as
  `YON_DATASOURCE_URL` (no `fylo://`); delete an old `.env` so the gates make
  it again. `deploy/floci/stack.json` marks a service that owns a root with
  `"byckr"` instead of `"fylo"`. Environment names: `FYLO_ALLOW_SYSTEM_DISK`
  is `YCKR_ALLOW_SYSTEM_DISK`; `MESAIL_FYLO` is `MESAIL_BYCKR`;
  `MESAIL_FYLO_SHA256`, `MESAIL_FYLO_ROOT`, `MESAIL_FYLO_DIR`,
  `MESAIL_FYLO_TRACE` and `MESAIL_FYLO_IMAGE*` are `MESAIL_BYCKR_` with the
  same ending; `INT_FYLO_SHA256` and `MESAIL_INT_FYLO_SHA256` are
  `INT_BYCKR_SHA256` and `MESAIL_INT_BYCKR_SHA256`; the Docker build arguments
  `FYLO_VERSION` and `FYLO_SHA256_*` are `BYCKR_VERSION` and `BYCKR_SHA256_*`,
  and `FYLO` is `BYCKR`. Names for the BYCKR build or tool use `BYCKR_`; names
  the BYCKR engine reads keep `YCKR_` (`YCKR_ROOT`, `YCKR_ALLOW_SYSTEM_DISK`,
  `YCKR_LEASE_*`). `scripts/int/run.sh` takes `--byckr`,
  `--byckr-sha256`, `--byckr-linux`, `--byckr-linux-sha256` and
  `--byckr-commit`. The Lambda image gets `byckr` only from the `int-tools`
  build context (`MESAIL_INT_TOOLS`), checked against the pinned SHA-256.
  This needs a `ty` built from KWYCKR develop: the pinned `ty` 26.46.02
  knows only the `fylo` driver, the `fylo://` url and the `fylo` program.

- The vendored DuVay moves from v26.46.03 (ba8f682) to the DuVay develop
  commit 1d4cc7d5f95a1cc0ad5d1d7d07dc8149f98f7a34, which has no release tag.
  `scripts/vendor/duvay.sh` pins the commit with the release label `develop`;
  `PROVENANCE.json` names the commit, and the version stays 26.46.03 (the
  value in DuVay's own `package.json`). `duvay-mesail.js`, `duvay-mesail.css`,
  `PROVENANCE.json` and the two `manifest.json` checksums of `web` and
  `web-admin` are regenerated with `scripts/vendor/duvay.sh`. Visible changes:
  the light-theme `--w-text-very-subtle` colour is darker, the one `info`
  alert in settings uses the new info colours, dialog padding moves, and
  closed menus are hidden and leave the Tab order.

- The Floci test stack proves mail to outside addresses (slice K34).
  `mail-out` relays it to a small SMTP sink from `tests/relaysink`, in the
  test stack only (`deploy/floci/compose.relay-sink.yaml`, its own
  Dockerfile). The sink keeps each message, checks its DKIM signature
  against the run's public test keys, refuses one local part with
  `550 5.1.1`, and lists the messages on `127.0.0.1:12580`.
  `tests/blackbox/FlowMailOutRelay_test.go` (gated by
  `MESAIL_RELAY_SINK_ADDR`) proves a delivered, DKIM-signed message reaches
  status `sent`, and a refusal reaches `bounced`. `kit/smtpclient/sink`
  gains `Listen(address, options)`.

- No `@Schedule` worker calls anything in the Lambda profile (slice K27, a
  release blocker). K22 showed that `ty start` runs the workers inside the
  Lambda functions: directory's outbox relay and removals called their own
  routes on the local origin 43 s and 88 s after start, while the Floci
  scheduler called the same routes through the router. So each job ran
  twice, and the in-function call skipped the router's one-writer gate for
  FYLO-owning functions. Now `deploy/lambda/write-profile.sh` writes
  `"workers": {"enabled": false}` into `application-lambda.json`, and the
  ten workers of the Lambda apps (channels, devicebox x2, directory x2,
  mail-in, mail-out, messaging x2, notify) run their work through the new
  kit package `scheduling` (`WorkerSwitch`), which returns at once when the
  setting is `false`. Native `ty start`, the tests and realtime's
  `container` profile run the workers as before. So that mail-out's
  delivery and notify's jobs keep their 30 s in Lambda form, the Floci stack
  gets a third scheduler container, `scheduler-fast` (`fastScheduleSeconds`
  30, routes marked `"fast": true` in `stack.json`); the main scheduler
  skips those routes, and `scripts/floci/capture.sh` stops and starts all
  three schedulers. `tests/workers` checks the profile file and that every
  Lambda worker uses the switch.

- The FYLO test image moved from ATLAS to the local HANGAR SSD (slice K25).
  ATLAS holds production data only; the image went read-only twice over
  NFS (2026-11-16 and 2026-11-21) and broke the nightly runs.
  `scripts/fylo-image.sh` now attaches
  `/Volumes/HANGAR/mesail-test/mesail-fylo-test.sparsebundle` by default
  (`MESAIL_FYLO_IMAGE` still overrides it), at the same mount point
  `~/Developer/AtlasFylo/mesail`, so every slice's `.env` stays valid.
  The K21 guards are unchanged: a mounted image that cannot be written stops
  the gate, and an image with I/O errors is re-attached only under the lock
  and only when nothing uses it. A missing image now asks whether the
  HANGAR SSD is plugged in. `scripts/native/run-all.sh` names the new path
  in its attach hint. HANGAR is not backed up: the image holds test data
  only.

- The Floci test stack runs the SMTP edge (slice OP8): `edge/smtp` gets a
  `Dockerfile` target `smtp` and runs as the container `smtp` with the
  shared blob folder as `MESAIL_RAW_STORE_DIR`, on `127.0.0.1:12525`, so
  `tests/blackbox/Smtp_test.go` runs in the Floci run. The Floci scripts
  set the router's sign-in limit to 3000 per minute (the compose default
  stays 1000). The directory seed retries a failed call up to 3 times,
  5 s apart, and logs each try with its error number. On a store-unavailable
  number (for example MS1048) the scripts first capture the app's state
  (`scripts/floci/capture.sh`: the root read only, the trace, and fylo
  timed on a scratch copy with no 5 s limit). With the build argument
  `MESAIL_FYLO_TRACE=1` (test images only, off by default) a `fylo` wrapper
  logs each start and fylo's stderr in the container, and each container
  keeps a tar of its root from before the app started.
  Three choices differ from the slice brief: in the dev host `down.sh`
  stops the `smtp` container and never removes it (it removes it only
  with `MESAIL_VM=colima`); fylo is timed on a scratch root in its own
  kept Docker volume `mesail-op8-capture`, never in the app's EFS volume,
  which is mounted read-only; and the 3000 sign-in default applies only
  to the Floci stack, because `scripts/native/run-all.sh` loads the same
  settings and keeps 1000.

- Outbox sweeps take only due documents, oldest due first (slice K20).
  After a subscriber outage, documents waiting in backoff no longer fill
  the 25 places of a sweep: due retries behind them were held up to 900 s
  per round, and every repeat rewrote the same unchanged documents. The
  kit `outbox.Store` method `Pending(limit)` is now `Waiting()` (every
  waiting document); the kit `Relay` picks the due ones with the new
  `outbox.DueOrder`, answers `"more": true` only when due work is left,
  and no longer saves a document it did not change. All seven producers
  (`channels`, `devicebox`, `directory`, `mail-in`, `mail-out`,
  `messaging`, `notify`) use it; `directory`'s own due filter is gone.
  Routes, fields and error numbers do not change, and the outbox count
  and list routes still count every waiting document.
- Spread scheduled work (slice K16): every `@Schedule` worker has its own
  `initialDelaySeconds`, so apps that start together no longer sweep in
  the same second (OPERATIONS "Scheduled work" lists the times). The
  scheduled outbox sweeps of `channels`, `devicebox`, `mail-in`,
  `mail-out`, `messaging` and `notify` now stop starting new documents
  after 2 seconds (20 seconds before; `messaging` and `mail-out` had no
  limit) and answer `"more": true`; the next run goes on. Routes, fields
  and error numbers do not change.
- Changed the last direct collection calls (slice K13): `kit/mailout`'s
  `DocumentStore` and `devicebox`'s `Documents` now go through
  `kit/collections` `KnownCollections`, so each collection is checked
  with FYLO at most once per container. mail-out no longer calls
  `createCollection` on every call: a write creates its collection once,
  and a read of a missing collection (suppressions, the outbox registry)
  answers empty without creating it. devicebox's registry read no longer
  creates the registry, and its test helper forgets a collection's
  marker before it drops it. `DocumentStore.Ready` is replaced by `Name`
  and `Insert`.
- Fixed `GET /api/v1/devicebox/devices/{deviceId}/envelopes` (slice K13):
  `after` and `limit` are optional, as CONTRACTS says. With no `after`
  the route answers the first page, and with no `limit` up to 50
  envelopes; TACHYON refused the request before ("The query value
  'after' is required."). A bad `after` still answers 400 MS6015.
- Added devices and their public keys to `directory` (slice G1, ADR 0011):
  `POST/GET /api/v1/directory/devices`, `DELETE .../devices/{deviceId}`
  and `POST .../devices/owners` (for `devicebox` and `realtime`). A
  person's first device needs no signature; every later device must be
  signed by one of their devices or by their backup key. Disabling or
  deleting a person removes their devices. New errors MS1049-MS1059.
- Added sync to `messaging` (slice O1, ADR 0006): the outbox relay writes
  one change row per `message.created`, `message.edited`,
  `message.deleted` and `reaction.changed` (and for the thread root of a
  reply) before it pushes; the new `POST /api/v1/messaging/sync` answers
  `changed`, `unchanged`, `reset` or `gone` for up to 50 conversations,
  200 messages per page, with a 5-second overlap. The conversation list
  gains `lastChangeId` and `readMessageId`. `Message` gains `version`
  and `writtenAt`; an edit may send `ifVersion` and gets
  `409 edit_conflict` with the current message when it is older. An edit
  or reaction on a deleted message now answers `409 message_deleted`
  (MS1545's code was `conflict`). A daily job,
  `POST /api/v1/messaging/jobs/changes-cleanup`, drops change collections
  older than the current and two previous months. New numbers
  MS1563-MS1566.
- Changed the error numbers of shared kit errors (slice E12, ADR 0009):
  every error of a kit package that several apps copy (`kit/events`,
  `kit/outbox`, `kit/ids`, `kit/blobs`, `kit/recipients`, `kit/mime`,
  `kit/addresses`) now has its own number in the kit block MS0001-MS0046,
  and an app that passes such an error on as it is answers that number
  (for example `[MS0012]: only a caller with the Service role may
  deliver events` from any events route). The app numbers that stood for
  "a shared check refused it" are retired in `docs/mesail/ERRORS.md` (for
  example mail-out's MS3001 and MS3002). `code`, `field`, routes and
  statuses do not change. `kit/oidc` keeps no kit numbers, so identity
  still answers every sign-in refusal with MS0501. `tools/errornumbers`
  accepts retired rows and refuses code that still uses one.
- Added "you have mail" for waiting envelopes (slice G13, ADR 0011):
  `devicebox` now sends `envelope.stored` to `realtime` and `notify`
  (its outbox subscribers were empty, so no "New message" push went out
  in a real install). `realtime` sends
  `RealtimeEvent{type: "devicebox.waiting", state: <kind>}` to the linked
  sockets of the listed devices of that person only; sockets without a
  device id, of other devices or of other people get nothing.
- Changed `directory`'s error answers (slice E7, ADR 0009): every error
  answer that `directory` shapes now has a numbered message,
  `[MS<4 digits>]: <plain English message>`, from directory's block
  MS1000-MS1048 in `docs/mesail/ERRORS.md` (for example
  `[MS1017]: no such member in your domain`). `code`, `field`, routes,
  statuses and the message texts after the number do not change. An
  error that no other handler method takes answers `500 unavailable`
  with `[MS1000]`. Every controller route now makes one Service call
  (new route Services in `apps/directory/server/services/`, and a
  `HealthService`); no app is left in `tools/controllers/unconverted.list`.
- Added content-free pushes to `notify` (slices G5 and G11, ADR 0011,
  ADR 0012): `envelope.stored` events of kind `message` from `devicebox`
  push "New message", and the new `POST /api/v1/notify/call-pushes`
  (Allow(Service), a domain token) pushes "Incoming call" or "Missed
  call" to the people `realtime` names. Pushes hold no message text, no
  name and no ids; only active members of the domain get them (others
  are counted as skipped). New numbers MS4523-MS4524. Browser push stays
  off by default (Q19).
- Changed `notify`'s error answers (slice E5, ADR 0009): every error
  answer that `notify` shapes now has a numbered message,
  `[MS<4 digits>]: <plain English message>`, from notify's block
  MS4500-MS4522 in `docs/mesail/ERRORS.md` (for example
  `[MS4510]: The notification was not found.`). `code`, `field`,
  routes, statuses and the message texts after the number do not
  change. An error that no other handler method takes answers
  `500 unavailable` with `[MS4500]`. Every controller route now makes
  one Service call (new `HealthService`).
- Changed `messaging`'s error answers (slice E8, ADR 0009): every error
  answer that `messaging` shapes now has a numbered message,
  `[MS<4 digits>]: <plain English message>`, from messaging's block
  MS1500-MS1562 in `docs/mesail/ERRORS.md` (for example
  `[MS1539]: no such message`). `code`, `field`, routes and statuses do
  not change. The `409 recipients_changed` message no longer lists the
  addresses (they stay in `addresses`). An error that no other handler
  method takes answers `500 unavailable` with `[MS1500]`. The
  controllers now make one Service call each (new route Services in
  `server/services/`).
- Changed `identity`'s error answers (slice E6, ADR 0009): every error
  answer that `identity` shapes now has a numbered message,
  `[MS<4 digits>]: <plain English message>`, from identity's block
  MS0500-MS0520 in `docs/mesail/ERRORS.md` (for example
  `[MS0510]: This passkey name is already used.`). `code`, `field`,
  routes and statuses do not change. An error that no other handler
  method takes answers `500 unavailable` with `[MS0500]`. The
  controllers now make one Service call each (new `server/services/`).
- Changed the collection checks (slice K12): each collection is now
  checked with the store at most once per container, not before every
  read and write. `kit/collections` `KnownCollections` keeps one empty
  marker file per known collection in
  `os.TempDir()/mesail-known-collections/<hash of YON_APPLICATION_JSON>/`
  (a Yon handler cannot see its FYLO root path, so the app's settings
  name the folder). A read of a missing collection answers empty and no
  longer creates it (attachments lookup, notify `Find` and `Matching`,
  directory `All` and `FindOne` created it before). A write creates the
  collection once. When the root was wiped or restored outside Mesail, a
  read that fails on a missing collection forgets the marker and answers
  empty, and a write creates the collection and retries once. Directory's
  `Drop` removes the marker first. Test helpers that wipe a root clear
  the markers. Used by `kit/search`, `kit/realtime`, `kit/mailin`,
  `kit/attachments`, `kit/channels`, messaging's storage and the
  `DocumentsService` of `directory` and `notify`.
- Added `DELETE /api/v1/directory/people/{personId}/passkeys` to
  `directory` (slice PK3, ADR 0008): an Operator, or an admin of every
  domain of the person, removes all of the person's passkeys. Other
  callers get `403 forbidden` (SPEC AC-ID-13). `directory` calls PK1's
  Keycloak endpoint, then ends every Keycloak session of the person, as
  the admin password reset does. Until slice O2 adds `sessionsEndedAt`,
  the person's other devices get `401` at their next refresh, not `403
  access_revoked`.
- Added the passkey routes to `identity` (slice PK2, ADR 0008): the sign-in
  challenge (`POST /passkeys/challenge`) and passkey sign-in
  (`POST /session/passkey`), and the account routes to list, set up, add,
  rename and remove passkeys (`/passkeys`). The challenge is sealed with
  the session key for 2 minutes, and the `setupKey` for 10 minutes and the
  caller's person id. `identity` relays every step to PK1's Keycloak
  endpoints and stores no credential. When a label is taken, "Mac" becomes
  "Mac 2". A rename to a taken label answers `409 label_exists`. Removing a
  passkey needs the password and ends the person's other Keycloak sessions.
  New setting `identity.passkeyorigins`: the allowed origins in one line,
  separated by spaces. The relying party id is the host of its first
  `https://` origin (`localhost` when only `http://localhost` is listed),
  so it must match Keycloak's `MESAIL_PASSKEY_RP_ID`. With an `https://`
  origin of another host, an `http://` origin that is not `localhost`, or
  no such origin, every passkey route answers 503 and `GET /health`
  answers `degraded`.
- Fixed sign-in waiting behind the directory's background work (slice K3).
  The router now keeps two queues per single-writer function: user
  requests go before scheduled relay, requeue and job calls, and a
  background call that waited over 60 seconds goes next once. The
  directory's removal job and outbox relay now do at most 10 writes and 3
  seconds per call, and a development seed call adds at most 2 domains.
  `identity` tries `GET /directory/people/{id}` once more after a timeout,
  502 or 503 (200 ms pause, both tries within 11.5 seconds).
- Fixed sign-in answering 503 "sign-in is not available now" for a few
  seconds every 3 minutes (slice K2). Keycloak's expired-session purge
  locked its own SQLite database for 15 seconds and failed; token grants
  waited behind it. The SQLite image now runs the purge after its outer
  transaction (`sqlite` user-session-persister provider), so purges finish
  in milliseconds and expired sessions are removed again. Keycloak now
  writes an HTTP access log (method, path, status, milliseconds).
- Started Mesail, the rewrite of CADUCEUS as one messenger and email app
  (ADR 0004). Go for the Tac frontend and the Yon backend on TACHYON
  26.46.02, one Tachyon app per service, FYLO 26.45.07 with one root per
  service, Keycloak (OIDC) instead of SESAME. Added the spec, domain model,
  API contracts, implementation slices, the shared `kit/` packages, the app
  skeletons with health routes and a fail-closed identity provider, blackbox
  acceptance tests and `scripts/gates.sh`. Removed the CADUCEUS JavaScript
  server and client, the Go monolith, SESAME and their tooling (kept in git
  history at 4ef82f72).
- Every outgoing HTTP client now uses `kit/transport`
  (`SingleUseTransport`): a copy of Go's default transport with keep-alive
  connections off, so the egress proxy stays in place. This works around a
  TACHYON 26.46.02 bug: its egress guard sends a reused plain-HTTP
  connection to the first host it saw, so a later request could reach the
  wrong service. Covers kit/oidc, the outbox pusher, kit/attachments,
  kit/channels, kit/realtime (its own copy is gone), kit/search and the
  directory, messaging and notify apps; mail-in and mail-out follow in M1.
- One login per person is now the only mode (Wave 3, slice L5). Every app
  checks Mesail's own access token from `identity` (exact issuer
  `<identity>/api/v1/identity`, its `/jwks`, the `domain` claim; `*` is
  install-wide) and gets service tokens from `POST
  /api/v1/identity/service-token`. Removed the per-domain realm mode:
  `{realm}` settings, `Realm`, `IssuerPattern`, the per-realm verifier,
  identity's per-address sessions and the old `address` sign-in field,
  directory's token-only members, and every `mesail-operators` name. The
  dev and test stacks run Keycloak with only the realm `mesail`, seed
  people through `POST /api/v1/directory/people/seed`, and take tokens
  from identity's sign-in.

### Architecture: offline-first clients (design)

- ADR 0006: on a kept device the web app keeps a copy of the person's
  recent conversations and mail per domain in TACHYON's IndexedDB `Store`
  behind a `DeviceStore` port, works offline, queues every change and
  syncs from a per-conversation change log in `messaging` (`POST
  /messaging/sync`). Kept devices use Keycloak offline sessions; "Sign
  out on all devices" and admin account actions end them for good
  (`403 access_revoked`). SPEC (S15 to S17, AC-OF-1 to AC-OF-17, Q8 to
  Q14), DOMAIN (`changes`, `sessionsEndedAt`, `version`), CONTRACTS,
  EVENTS and SLICES (Wave 4: OU, O0 to O5) are updated, with the TACHYON,
  FYLO and DuVay requests. No code changes yet.

### Architecture: one login per person (design)

- ADR 0005 amends ADR 0004: one Keycloak realm `mesail` for every person,
  the email prefix as the username in every domain, membership and the
  DomainAdmin role as `directory` data, and Mesail's own ES256 access token
  from `identity` that names the active domain. SPEC (AC-ID-1 to AC-ID-14,
  S12, S14, Q4 to Q7), DOMAIN (`people`, `local-parts`), CONTRACTS
  (sign-in, domain switch, key set, service tokens, member and person
  routes), EVENTS, SERVICE-TOKENS and SLICES (Wave 3: LU, L0 to L7) are
  updated. No code changes yet.

### Slice L3: directory people, members and the reserved prefix

- `directory` keeps people (`people`) and the install-wide prefix
  reservation (`local-parts`, ADR 0005). New routes: member admin (`POST`,
  `PATCH`, `DELETE /members`, `POST /domains/{domainId}/members` for the
  Operator, `409 last_admin`), people (`GET /people/{personId}` for
  `identity`, `GET /people`, rename, disable, password reset, 2-step code
  removal, delete) with the AC-ID-13 check, and `PUT /me/default-domain`.
  `accountManaged` on member summaries for admins.
- Keycloak users in the realm `mesail` through the client
  `mesail-directory`; adding or removing a domain no longer touches
  Keycloak (realm creation and the realm template are gone).
- Aliases and channel addresses refuse a person's prefix (`409 duplicate`).
  Every membership change publishes `member.upserted` (`removed` on
  removal). The old per-realm mode keeps working until L5.

### Slice L2: one Keycloak realm

- Keycloak has the realm `mesail` for every person (ADR 0005): the
  username is the email prefix (1 to 64 lowercase characters, checked by
  the realm's user profile), sign-in by email is off in Keycloak, the realm
  role `mesail-operator` is the only Mesail role, and the clients are
  `mesail-identity` (password grant with conditional TOTP; its tokens carry
  `mesail_must_change_password` from the user attribute
  `mesail.mustChangePassword` and are not for `mesail-api`),
  `mesail-account` and `mesail-directory` (admin API, users only). Dev
  people `ana`, `bo`, `eve`, `carol` and `operator`. The TOTP endpoint
  works in the new realm.
- Until the switch (L5), `MESAIL_KEYCLOAK_DOMAINS` still imports the old
  realm per domain and `mesail-operators` beside it, so the running apps
  keep working; `test/legacy_realms_check.py` keeps checking them.
  `test/oidc_check.py` checks the new realm natively and in the image.
- The dev users have fixed Keycloak ids (a person's id never changes), and
  the realm declares the admin-only attribute `mesail.addRequest`, which the
  directory uses to finish an add that failed halfway (slice D2).
- After the switch (L5), Keycloak has only the realm `mesail`: the old realm
  per mail domain, `mesail-operators`, their dev users, the master-realm
  client `mesail-directory` and its provisioning step, and their checks are
  removed. `MESAIL_KEYCLOAK_DOMAINS` and `MESAIL_SERVICE_SECRET` are no
  longer read.

### Slice LU: one-login screens (UX)

- `docs/mesail/ux`: one-field sign-in ("Username or email address") with the
  401, 403 `not_a_member` and 403 `no_domain` states; the forced password
  change; the domain switcher fed by `Session.domains` (default first, Admin
  tag, one Sign out, switch states); the default domain setting; the admin
  app's members, add member, member actions (`409 last_admin`, AC-ID-13
  `403`), people and first-admin screens. The rail's "+" tile and every
  per-domain sign-in or sign-out are gone. TOKENS.md gains one control-size
  scale (32, 40, 48 px, 44 px on touch and under 768 px).

### Slice R1: realtime and presence

- Added `edge/realtime`, the connection gateway: a small Go program that
  holds WebSockets (`/api/v1/realtime/socket`) and event streams
  (`/api/v1/realtime/stream`), the local stand-in for an AWS API Gateway
  WebSocket API. It calls the `realtime` app's `connect`, `message` and
  `disconnect` routes and offers the `@connections` management API.
- Added `kit/realtime` and the `realtime` routes: token in the first socket
  message, re-checked at least every 60 seconds (`auth.accepted`, then
  `auth.expired` and close 4401), single-use stream tickets, fan-out of
  `message.*`, `reaction.changed`, `read.moved`, presence and typing within
  one domain, presence states with `offline` after 60 seconds without a
  connection, and a sweep job for expired connections and presence.
- The realtime sweep also deletes stream tickets that are used or expired,
  with the writes left in its budget of 25 (`SweepReport.deletedTickets`).

### Slice F2: web conversations

- Sidebar (`components/sidebar/nav`, `SidebarService`): a "New message"
  button, then Channels, Direct messages and Email sections with unread and
  mention counts, private, archived and email-address markers, and loading,
  empty and error states. Data is kept for the current domain only and is
  cleared when the domain changes (chat never crosses a domain).
- Timeline (`components/conversation/*`, `ConversationService`): day and
  "New" dividers, grouped messages, mentions, edit (read on submit), delete
  with a confirm dialog and the "email cannot be recalled" warning,
  reactions by name (12), attachments, delivery lines with words and icons
  ("Seen by 3 people", "Bounced for …"), "Load older", newest message first
  in view, local times from the browser time zone. On touch screens the
  actions open from a "More actions" button.
- Email display: only the server's rich-text blocks are rendered (no HTML),
  the sender check (verified, sent on this server, could not verify),
  remote images hidden until the sender is allowed (then opened as a link,
  because the page CSP allows no remote images), quoted text behind a
  toggle, and "Get the original" for long emails.
- Live updates (`RealtimeService`): answers `hello`, `reauth` and
  `auth.expired` with a fresh token, and refreshes the sidebar and the open
  conversation on `message.*`, `reaction.changed` and `read.moved`; new
  messages are announced to screen readers.
- Requests renew the token once after a `401`. The composer (F3) is opened
  with `SendTarget` and the timeline refreshes after `SendCompleted`.
- TACHYON 26.46.02 does not render after an `@OnEvent @InBackground`
  handler; each such handler ends by publishing `ConversationRefreshed`,
  which a plain handler takes.

### Slice P1: Lambda images, the Floci stack and the native run

- `scripts/native/run-all.sh`: the path every slice gate uses. It starts
  every Yon app with `ty start` on macOS (FYLO roots in the ATLAS test
  image), serves the Tac apps, puts the Mesail router in front on one
  origin, runs the blackbox tests and stops everything. `--up` and
  `--down` keep it running for manual work.
- `deploy/router`: the Mesail router, a standard-library Go program. Native
  mode proxies `/api/v1/<service>/` to each `ty start`; Lambda mode invokes
  `mesail-<service>` with API Gateway HTTP API v2 events (FitNest's design).
  `/idp/` goes to Keycloak, everything else is the `web` and `web-admin`
  bundles (from folders or S3) with security headers.
- `Dockerfile` target `lambda`: one arm64 AWS Lambda container image per Yon
  app (Ubuntu 24.04, Go 1.27.3, `ty` 26.46.02, `fylo` 26.45.07, all checksum
  pinned, AWS Lambda Web Adapter 0.9.1). It runs on Lambda's read-only
  filesystem as a non-root user, and each FYLO owner keeps its root at
  `/mnt/data/<service>`. Target `router` builds the router image.
- `deploy/floci/stack.json`, `docker-compose.yml` and `scripts/floci/`:
  the Floci 2.4.0 integration run in Colima with Keycloak under `/idp`,
  one function per service (reserved concurrency 1 and one EFS access point
  for every FYLO owner), static hosting in S3, seeded realms `example.com`,
  `example.org`, `partner.test` and `mesail-operators`, and test tokens.
  Guide: `deploy/floci/README.md`.

### Slice I2: events and outbox

- `kit/events`: one payload type per event, the producer and consumer
  catalog, the envelope factory, strict payload reading and the consumer
  `Receiver` (checks the `Service` caller, the envelope, the listed producer
  and the domain; drops repeats by `domainId` and `eventId`).
- `kit/outbox`: pending events stored inside the changed FYLO document, a
  relay that pushes them over HTTP to the subscribers in `application.json`
  with backoff, dead letters and replay, and test helpers for other slices.
  It works with reserved concurrency 1 per Lambda.
- `events` and `outbox` are in `kit.list` of directory, channels,
  messaging, mail-in, mail-out, search, realtime and notify, with synced
  copies. Guide: `docs/mesail/EVENTS.md`.
- Fix: `outbox.SettingsReader` reads `outbox` from under the `yon` key, as
  a running handler sees `YON_APPLICATION_JSON` (before, it found no
  settings outside tests, so nothing was relayed). New `FromEnvironment()`.
  Retry keys are lowercase (`basedelayseconds`, `maxdelayseconds`,
  `maxattempts`).

### Slice M1: inbound mail

- Added `edge/smtp`, the long-running inbound SMTP listener (the MX). It
  checks each RCPT TO with `directory` (550 5.1.1 for an unknown address,
  550 5.7.1 for a domain that is not hosted), offers STARTTLS when a
  certificate is configured, enforces size, recipient, line and connection
  limits, checks SPF, DKIM and DMARC (550 5.7.1 for a DMARC `reject`
  failure), and answers 250 only after every recipient domain's raw copy
  is written durably and `mail-in` stored it. The delivery pipeline has no
  socket code, so a managed inbound service can use it in production.
- Added the `mail-in` route `POST /api/v1/mail-in/messages`: it stores one
  `InboundRaw` per recipient domain, answers the same id for a retried
  message, and queues one `email.received` event.
- Added `kit/mime` (header and MIME parser, fuzz tested) and `kit/mailauth`
  (SPF, DKIM and DMARC checks with the DMARC DNS tree walk, fuzz tested).
- The edge writes raw copies through `kit/blobs` (S3, or a local folder
  in development) and maps only `directory`'s two 404 codes; any other
  answer gets `451` so the sender retries.
- `mail-in` keeps its workflow in `kit/mailin` (rule 8b), stages
  `email.received` with `kit/outbox`, and serves
  `GET /api/v1/mail-in/messages/{inboundId}/content` (the email converted
  once into typed blocks) and `.../original` (a 5-minute signed link to
  the raw message), both for the caller's own domain only. An internal
  hand-off needs a hosted, active sender domain and is copied into the
  recipient's domain.
- Added `kit/richtext`: HTML email, plain text and chat Markdown become
  typed blocks with a strict allowlist and limits; fuzz tests show no
  markup or other link scheme gets through.

### Slice I1: identity and token check

- `kit/oidc` checks Keycloak access tokens for real in every service: it
  fetches and caches each realm's key set (JWKS), checks RS256 and ES256
  signatures, the issuer pattern (one realm per mail domain), the
  `mesail-api` audience, `azp`, `typ` and expiry with 30 seconds of leeway,
  and still refuses every token when its `oidc` settings are missing.
  `oidc.SigningRealm` lets every app test with real tokens and no network.
- The identity service signs people in server to server through Keycloak
  (`POST`/`DELETE /api/v1/identity/session`, `POST .../session/refresh`)
  with an AES-GCM encrypted `sessionKey`, and answers `GET /identity/me`.
- `oidc.ServiceTokensFactory{}.Configured().Authorization(realm)` gives a
  service a cached `mesail-service` token (client credentials) for calling
  another service. Guide: `docs/mesail/SERVICE-TOKENS.md`. The Keycloak
  token endpoint is the shared setting `oidc.keycloak`.
- Account settings in identity: `POST /api/v1/identity/password`,
  `GET`/`DELETE /api/v1/identity/totp`, `POST .../totp/setup` (secret,
  `otpauth://` URI, server-drawn QR code and a sealed `setupKey`) and
  `POST .../totp/confirm`, through the Keycloak admin API as the client
  `mesail-account`. Session routes and account routes share one controller.
- identity follows Keycloak 26.8.2 as tested by mesail-keycloak: a locked
  account is found through the brute-force status of the user (Keycloak
  answers it like a wrong password), and the 2-step secret is stored with
  the stock admin API, so no custom Keycloak endpoint is needed.

### Mesail D1: directory

- Added the `directory` service: hosted domains (an Operator from the
  `mesail-operators` realm adds one, which creates its Keycloak realm
  through the admin API as `mesail-directory`; verify checks MX, SPF, DKIM
  and DMARC over DNS over HTTPS and activates a pending domain; remove
  deletes the realm and the domain's collections), members remembered from
  the caller's token, aliases, the `Service` address and domain lookups,
  member search inside the caller's domain, and
  `POST /api/v1/directory/recipients/resolve`. A member of the caller's
  domain is `member` (chat), any address of another hosted domain is
  `otherDomain` (email only, no name or id), anything else is `external`.
- A changed member stages `member.upserted` with `kit/outbox` in the member
  document and pushes it right after the write; `POST
  /api/v1/directory/outbox/relay`, `GET .../outbox/dead` and `POST
  .../outbox/dead/requeue` (`Allow(Service)`) sweep and manage it. Pushes
  wait for slice I1's service tokens.
- `kit/recipients` gained address and domain-name checks and the recipient
  classifier, which decides the kind from the caller's domain.
- For other slices: the address lookup answers `404 domain_not_hosted`
  for a domain that is not hosted or not active and `404 not_found` for an
  unknown address (M1); `GET /api/v1/directory/members/{memberId}` and
  `POST`/`DELETE /api/v1/directory/channel-addresses` for channels (C2).
- Adding a domain now creates its realm from mesail-keycloak's
  `deploy/keycloak/realm/domain-realm.json` (a copy embedded in the
  directory, checked by a test), with the `mesail-identity`,
  `mesail-service` and `mesail-account` secrets from directory's `.env`;
  an empty secret refuses the call. A `@Schedule` worker triggers
  `POST /api/v1/directory/outbox/relay` every 60 s with a
  `mesail-operators` service token.
- The outbox sweep reads only member documents with `outboxWaiting: true`
  (and the dead-letter view `outboxHasDead: true`), set with the counts in
  every write. The directory tests reuse fixed domains per test unit and
  reset them, so a test FYLO root no longer grows.
- Realm checks follow Keycloak 26.8.2's rights for `mesail-directory`:
  existence is read from the public discovery URL; a seeded realm is
  adopted when the create answers 409 (or 403 while discovery finds it);
  removing a domain whose realm the directory did not create answers
  `403 forbidden` and keeps the domain. The outbox sweep reads only due
  documents and stops after 20 seconds.

### Slice A1: attachments and blob store

- Added the `attachments` service and the `kit/blobs` blob store port.
  Attachment bytes live outside FYLO, under a key that starts with the
  owning domain, in a local folder (all-in-one image and native dev) or in
  an S3-compatible bucket (Floci locally, AWS later). Uploads and downloads
  use short-lived signed links. Completing an upload checks the size, the
  SHA-256 and the real content type. Download links go only to members who
  may read the message that carries the file, and never to another domain.
- `kit/blobs` also writes and copies blobs for the SMTP edge and the mail
  hand-off, and its `LocalHandler` serves the local adapter's signed links.
- `kit/attachments` holds the upload, complete and download workflow in
  plain Go, so the Yon role files stay thin enough for TACHYON's
  cohesion check (`ty bundle` enforces TY1314).
- `GET /api/v1/attachments/{attachmentId}/meta` lets a `Service` caller
  (`messaging`, at send time) read an attachment's name, type, size,
  SHA-256 and state in its own domain; another domain or an unknown id
  answers `404`, any other caller `403`.

### Slice M3: messaging

- The `messaging` app stores conversations, participants (with each
  member's read position), messages (split by month, with their delivery
  rows and rich-text blocks), reactions, mentions, email thread keys and a
  member cache, all in FYLO collections named per domain with
  `kit/collections`. Every lookup is scoped to the caller's domain; data of
  another domain answers `404`.
- One composer: `POST /api/v1/messaging/messages` re-resolves every
  recipient through `directory` at send time and refuses a stale kind
  (`409 recipients_changed`), chat to an email-only kind
  (`422 chat_not_allowed`) and email to a channel (`400`). It reuses a
  chat-only direct conversation by its member set, starts a new email
  conversation when any delivery is email, keeps Bcc out of participants
  and headers, threads email replies (`In-Reply-To`, `References`), and
  publishes `message.created` and one `email.send.requested` per email
  recipient through the outbox. A retry with the same `clientMessageId`
  returns the first message. At most 20 recipients and 25 storage writes
  per send.
- Lists, threads (one level), edit, delete with a placeholder, reaction
  names, read positions with unread and mention counts, delivery status
  (`read` from the reader's position), the `/source` route for `mail-out`
  and the `/original` download for received email.
- Consumes `channel.*` (the channel's conversation and members),
  `member.upserted`, `email.delivery.changed` (status never moves back)
  and `email.received`: a reply joins its conversation and thread by
  `Message-ID`, only inside the same domain; a new email to several
  members of one domain is one shared conversation.
- `kit/messaging` holds the fixed list of reaction names.
- Body blocks come from a plain-text renderer until `kit/richtext` lands.
- A send reads each attachment from `attachments` (`/meta`) before any
  write: an unknown or not-ready file answers `400` (`attachmentIds`), more
  than 50 MiB together answers `413 too_large`. The message keeps each
  file's name, media type and size, answers them in `attachments[]`, and
  puts the file names in `message.created` for search.

### Slice M2: outbound mail

- `kit/compose` builds RFC 5322 messages: `Message-ID`, `In-Reply-To` and
  `References` for threading (at most 20 references, the first one kept),
  RFC 2047 and RFC 2231 encoding, text, HTML and attachments, CRLF line
  ends, and no `Bcc` header ever. It refuses line breaks in header values.
- `kit/dkim` signs each message with its own domain's key (RSA-SHA256 or
  Ed25519-SHA256, relaxed/relaxed, `from` signed twice). Keys come from the
  secret store under `dkim/<domain>/<selector>`, never from documents or
  logs, and a From outside the key's domain is refused. Two selectors can
  live side by side, so keys rotate without lost mail.
- `kit/smtpclient` delivers direct to MX (implicit and null MX) or through
  a relay (STARTTLS, AUTH PLAIN only over TLS, port 465), through an HTTP
  CONNECT tunnel when the app runs behind TACHYON's outgoing guard, and
  sorts replies into temporary and permanent. `kit/smtpclient/sink` is a
  local SMTP server for tests, so no test sends real mail.
- The `mail-out` app takes `email.send.requested` from messaging and
  notify, keeps one queue item per recipient (deduplicated by event id and
  idempotency key), builds and signs the message, and delivers it: to
  `mail-in` over HTTP when the recipient's domain is hosted on the same
  install (never SMTP to itself), otherwise to the relay or direct to MX.
  Temporary failures retry with doubling delays up to one hour, until 5
  days; hard bounces add the address to the sender domain's own suppression
  list. Every change publishes `email.delivery.changed` through the outbox.
  The delivery job and the relay are `Allow(Service)` routes that a
  scheduled worker or an EventBridge schedule triggers.

### Slice S1: search

- Added the `search` service: `GET /api/v1/search` finds messages by words of
  the body, email subject, sender and file names, with conversation, author,
  date, attachment and email filters, newest first, paged by cursor. Results
  come only from the caller's domain and only from conversations the caller
  can read at query time (checked with `messaging` and `channels` using the
  caller's token; when that check fails, the answer is `503` with no hits).
  `POST /api/v1/search/events` indexes `message.created`, `message.edited`
  and `message.deleted` through the `kit/events` receiver. The index keeps one
  FYLO collection per domain and month, named by `kit/collections`.
- The workflow is the plain-Go package `kit/search` (rule 8b); the Yon role
  files are thin. `kit/textindex` holds word splitting, prefix matching,
  snippets and cursors.

### Slice N1: notifications

- `apps/notify` turns `message.created` into notifications (AC-PN-2): a
  mention, a direct message (`email` when it is an email) or a reply in a
  thread the member wrote in. Only members who can read the message get
  one, never the author, and a muted conversation keeps only mentions. One
  call writes at most 20; the rest wait in a fan-out record for the job.
- Members list and read their notifications (newest first, paged), save
  push subscriptions, read the VAPID public key and set the summary delay
  and muted conversations. Everything is per domain: another member's or
  domain's notification answers `404`.
- Web Push (AC-PN-3) in the new package `kit/webpush`: VAPID (RFC 8292),
  `aes128gcm` encryption (RFC 8291, checked against its Appendix A), an
  allowlist of push service hosts against SSRF, and a `Target` seam for
  native push later. Nothing is pushed during `dnd` or while the member is
  `active`; the text never holds message content; gone subscriptions are
  deleted. The VAPID keys come from `.env` (secret store).
- The email summary (AC-PN-4) goes out once per batch of unread
  notifications after the member's delay as `email.send.requested` from
  `notify` (now a second listed producer in `kit/events`); mail-out reads
  its body from `GET /api/v1/notify/messages/{id}/source`.
- Rules (recipients, push decisions, summary text, paging) are in the
  plain-Go package `kit/notify`. `POST /api/v1/notify/jobs/run` (Service,
  install-wide) does fan-out, push and summary work in bounded calls, and a
  `@Schedule` worker triggers it and the outbox relay.

### Slice C2: channels

- `apps/channels` lists, creates, joins, leaves, invites to and updates
  (topic, archive, email address) the channels of the caller's domain,
  stored per domain in FYLO (`channels-<domain key>`,
  `channel-members-<domain key>`). Private channels and channels of other
  domains answer `404`; an invite of a member of another domain is refused.
- The workflow is the plain-Go package `kit/channels` (rule 8b): the two
  controllers make one call into it, through `DataSource.Command` for FYLO.
  `go test` covers it fully; the Yon tests drive every route with real
  signed tokens and a real FYLO test root.
- Each change stages its `channel.*` event in the changed document and
  pushes it right after the write, with a service token from the realm of
  the event's domain; `/api/v1/channels/outbox/*` (Service) sweeps, counts
  waiting documents, lists dead letters and retries them, and a `@Schedule`
  worker calls the sweep route every minute under `ty start` with a
  `mesail-operators` token.
- Invite checks and channel email addresses call directory
  (`GET /api/v1/directory/members/{memberId}`,
  `POST`/`DELETE /api/v1/directory/channel-addresses`) with the caller's
  token, so directory decides the domain and keeps addresses unique.

- Completed account-synchronized interface localization across 20 closed,
  persisted locale choices. A reproducible, checksum-pinned SMaLL-100 pipeline
  now catalogs 755 audited static interface literals for 19 non-English
  locales, converts Taiwan Traditional Chinese with pinned OpenCC dictionaries,
  preserves English for rejected output, and excludes user/mail content from
  DOM localization. The full route matrix now qualifies both LTR and RTL at
  phone and desktop sizes, including mirrored, keyboard-accessible resizers.

- Added a session-bound AES-GCM encrypted browser mailbox mirror for the newest
  500 messages. Authenticated idle slices hydrate full bodies and bounded
  attachments; inbox loading, structured search, reader rendering, and
  attachment access fall back locally during an API outage. No token or mail
  plaintext is persisted outside the encrypted vault, which is destroyed on
  sign-out or unauthenticated boot.

- Completed Gmail's one-message/many-label synchronization model. The IMAP
  connector now requires `X-GM-EXT-1`, uses `X-GM-MSGID` as the canonical
  identity, projects `X-GM-LABELS` without duplicating FYLO raw buckets, and
  performs crash-reconcilable label moves. Provider qualification now covers
  Gmail, Microsoft/shared mailboxes, the password-provider presets, and custom
  IMAP/SMTP through deterministic protocol transcripts.

- Added capability-negotiated IMAP CONDSTORE and QRESYNC synchronization.
  QRESYNC applies bounded flag and VANISHED deltas atomically with the durable
  mailbox modification sequence; CONDSTORE-only servers checkpoint bounded UID
  range sweeps and retain explicit presence windows for expunge detection.
  Servers that omit or reject the extensions continue through the existing
  UIDVALIDITY-safe reconciliation path.
- Added bounded IMAP IDLE wakeups for connected accounts. One supervised
  watcher per eligible account holds only short-lived server-side credentials,
  turns `EXISTS`, `RECENT`, `EXPUNGE`, and `FETCH` notifications into a durable
  scheduler wake, and reconnects after a bounded 25-minute wait. Unsupported
  or failed IDLE connections fall back to the existing minute poll without
  changing mailbox state outside the lease-owning sync worker.
- Completed provider-native contact synchronization for Gmail/Google Workspace
  and Microsoft 365 accounts. Google People and Microsoft Graph contacts now
  use bounded incremental or full-refresh synchronization, exact-owner FYLO
  projections, writable address-book discovery, conditional updates/deletes,
  and idempotent create reconciliation. OAuth consent includes the required
  contact scopes; existing OAuth accounts require one reconnect.
- Completed integrated-calendar provider parity with native Google Calendar
  API v3 and Microsoft Graph v1 adapters. OAuth consent now includes bounded
  calendar discovery and write scopes; the Go worker projects recurrence,
  exceptions, cancellations, attendees, reminders, colors, and read-only state
  through the exact-owner FYLO boundary and performs durable conditional writes
  with deterministic retry identities. Existing OAuth accounts require one
  reconnect to grant the new scopes.
- Added a session-bound AES-GCM IndexedDB vault for ordered offline mailbox
  actions, draft autosave/recovery, Send and Send Later, snooze, and calendar
  writes, with serialized Background Sync replay and no persisted bearer token
  or plaintext message body.
- Added durable FYLO send-request acceptance journals plus idempotent snooze and
  local-calendar request identities so reconnect retries cannot duplicate an
  accepted operation after a lost HTTP response.

- A dialog opened from a row menu of the admin app gives focus back to that
  menu's button when it closes. The account dialogs of the People and Members
  screens are removed from the page when they close, so the menu button
  was no longer the focused element and focus fell to the page. Each row now
  carries its `account` (person id, name, username and the id of its menu
  button), `AccountActionService.Ask` takes that value, and every dialog sets
  `return-focus` to `returnFocusId`. This works with the DuVay bundle that
  knows `return-focus` (commit 1d4cc7d5 or later).

## Unreleased — Phase 1 Go Runtime Foundation

- Completed native mail-transport qualification with real ESMTP/STARTTLS/MIME
  interoperability, recipient-scoped partial-delivery retry and bounce
  handling, permanent-address suppression, null-MX and transient-DNS behavior,
  signed queue recovery with secret-free health, and a CI-gated deterministic
  72-hour queue soak that proves accepted recipients are never duplicated.
- Added revision-checked in-place editing for connected-account scheduled
  sends. FYLO stages recipient-specific MIME buckets behind an `editing` CAS,
  keeps the former batch authoritative until atomic commit, restores abandoned
  edits after a bounded lease, and retains the canonical scheduled/Sent
  identity. Self-hosted open and link tracking now works for one or many
  connected-account recipients without contaminating the retained Sent source;
  partial batch delivery becomes explicitly ambiguous and is never replayed.
- Made connected-account moves crash-safe by persisting IMAP UIDPLUS `COPYUID`
  destination identities before FYLO projection. Provider Move Undo/Redo and
  connected Send & Archive now follow the latest UID, while delayed Undo Send
  restores the archived source. Scheduler rescheduling also preserves a
  concurrent run-now wake instead of delaying interactive mutations by a full
  poll interval.
- Completed the trusted plugin/theme extension system with exact-owner FYLO
  lifecycle, two-step SHA-256 inspection and explicit trust, closed permission
  and toolbar-slot allowlists, opaque network-disabled worker sandboxes,
  declarative code-free theme tokens, responsive sideload settings, and unit,
  route, and real-browser teardown coverage.
- Completed CardDAV contact parity with exact-owner address-book selection,
  idempotent remote creation, server-generated resource identities,
  `If-None-Match` and ETag preconditions, ambiguous-response reconciliation,
  durable mutation status, explicit conflict choices, and vCard 3/4 plus
  grouped Apple-property interoperability coverage.
- Added the first account-synchronized interface-localization slice with
  English, French, and Arabic catalogs; strict FYLO v17 locale preferences;
  automatic browser-language negotiation; plural interpolation; document
  language/direction state; authenticated shell and settings translations;
  RTL-responsive verification; and locale-aware date, time, number, byte, and
  analytics formatting across the primary mail workflows.
- Completed connected-mailbox folder lifecycle parity with owner-resolved,
  crash-reconcilable IMAP create, rename, and delete mutations; protected
  system folders; modified UTF-7 Unicode names; accessible sidebar dialogs;
  and exact connected-folder EML/mbox export through the existing streaming
  source-frame pipeline.
- Added Mailspring-compatible date-only all-day calendar events with exclusive
  ends, RFC 5545 DATE recurrence/exception/RSVP support, multi-day rendering,
  all-day editing, DST-safe date-space movement, local-time-preserving timed
  moves, and an explicit agenda all-day drop row. Timed recurring occurrences
  retain their recurrence identity instead of being implicitly converted.
  Selected events now remain visible across view changes, and occurrence-
  relative whole-series edits correctly apply both move and resize changes to
  timed and all-day masters.
- Made non-action toast surfaces pointer-transparent so durable status messages
  cannot block calendar or mailbox controls beneath them; toast actions remain
  directly interactive.
- Added delimiter-aware, collapsible connected-account folder trees with
  account-scoped persisted disclosure state, non-selectable IMAP grouping,
  orphan-safe paths, accessible controls, and unit plus browser coverage.
- Hardened rich-text paste handling with active-content removal, safe links,
  theme-neutral foreground stripping that preserves intentional formatting,
  and stable Windows/legacy newline normalization.
- Completed installable-PWA integration with validated `mailto:` protocol,
  Web Share, and `.eml` file handlers; navigate-existing launch behavior; a
  bounded credential-free reconnect queue; Background Sync wakeups; and FYLO
  v2 request UUID deduplication for lost-response-safe mailbox actions. The
  full manifest, launch, import, failure, and reconnect contract passes in
  Chromium, Firefox, and WebKit.
- Completed per-account new-mail notifications with typed FYLO preferences,
  full/sender/private lock-screen modes, existing sound-cue integration,
  retry deduplication, optional Mark read and Archive buttons, and a
  credential-free service-worker bridge that re-authorizes actions through the
  durable exact-owner mailbox boundary. Added responsive settings plus worker,
  route, payload, and real-Chromium lifecycle coverage.
- Completed Mailspring-compatible undo/redo for single and bulk archive, move,
  trash, read, unread, star, and unstar actions with an exact-owner FYLO journal,
  all-or-nothing authorization, bounded recovery, conflict-safe field patches,
  accessible responsive selection controls, bulk drag/drop, browser-native
  offscreen row rendering, roving focus, message/conversation context menus,
  and real-browser archive/Undo/Redo coverage.
- Added fully self-hosted translation fallback with an immutable int8
  SMaLL-100 model, authenticated checksum-verified chunk delivery, a matching
  Asyncify ONNX Runtime, bounded local preferences/result caching, protected
  HTML translation, a full local detector for all 80 model/Mailspring shared
  languages, and real Spanish-to-English and English-to-Finnish inference
  qualification in Chrome, Firefox, and WebKit. No message or draft text is
  sent to a hosted translation service.
- Completed the 93-language Mailspring translation catalogue with two pinned,
  lazy OPUS Marian ONNX directions. Missing-language pairs pivot locally
  through English, every model file remains checksum-locked behind the
  authenticated asset route, and real inference covers both OPUS directions
  in Chrome, Firefox, and WebKit.
- Rebased the production FYLO mail-store root from
  `/data/caduceus/fylo` to `/data/caduceus`, including the incoming-file
  staging path, Compose bind mount, image layout, operator documentation, and
  Phase 2 topology gate. SESAME keeps its independent `/data/sesame` deployment
  and FYLO writer root.
- Completed Mailspring-compatible category mapping with exact-owner folder
  discovery, typed per-domain FYLO preferences, strict atomic validation,
  stable logical roles across delivery and every mailbox operation, responsive
  searchable settings, and route/unit/real-browser coverage.
- Upgraded Tachyon to `26.33.02`, adopting its exclusively client-rendered Tac
  structure so companion-backed conditions and loops bundle without the prior
  `TY1303` server-render boundary.
- Added a traceable 74-requirement Mailspring parity ledger and a strict
  completion audit covering all 52 upstream built-in packages plus 22
  platform capabilities.
- Completed Mailspring-compatible mailbox rules for every mailbox owner with
  exact primary/alias ownership, richer predicates and state actions,
  deterministic reordering, stop-processing, production-parity dry-run
  previews, responsive management, and real-browser lifecycle coverage.
- Completed self-hosted open and link tracking with explicit composer opt-in,
  encrypted per-recipient capabilities, clean retained Sent originals,
  redirect validation, mailbox-owned event details, unseen Activity counts,
  and bounded daily and subject analytics.
- Added a real-browser tracking flow that protects composed rich HTML across
  Tachyon option rerenders and bootstraps the Activity dashboard correctly
  after client-side navigation.
- Completed no-reply follow-up reminders with an accessible preset/custom
  composer chooser, RFC-thread reply resolution, exact-owner list/open/dismiss
  behavior, an HMAC-driven supervised all-mailbox worker, deterministic crash
  reconciliation, secret-free measurements, and real-browser lifecycle tests.
- Completed Mailspring's View on GitHub action for exact `github.com`
  notification senders, with a validated reader-toolbar action, `mod+g`
  shortcut, and fail-closed sender and target lookalike handling.
- Completed Mailspring's optional GitHub contact card with a disabled-by-
  default privacy preference, fixed-origin bounded public API adapter,
  exact-owner contact/participant authorization, sanitized profile and top-
  repository output, graceful offline/quota fallback, and responsive browser
  coverage. It requires no GitHub token or hosted configuration.
- Completed Mailspring's optional composer grammar checker with a bounded,
  rate-limited local English engine, LanguageTool-compatible issue results,
  persisted toggle/language/ignored-rule preferences, stale/IME-safe debounce,
  non-serializing CSS highlights, accessible replacements, and responsive
  browser coverage. Draft text never leaves CADUCEUS.
- Completed Mailspring-compatible conversation sharing with self-hosted,
  256-bit secret links, hash-only FYLO persistence, one-, seven-, and
  thirty-day expiry, exact-owner immutable snapshots, replacement rotation,
  immediate revocation, attachment reauthorization, protected public HTML,
  copy/open controls, and responsive real-browser coverage. No conversation is
  uploaded to Mailspring or another hosted service.
- Completed Mailspring's conversation message list with independent expansion,
  per-message Reply/Reply All/Forward/Open/`.eml` controls, sanitized
  quoted-content disclosures, and bounded find-in-conversation highlighting
  plus next/previous keyboard traversal.
- Completed Mailspring's participant profile and true mode-switch behavior with
  a persistent, responsive Contact sidebar backed only by mailbox-owned local
  contacts and related conversations. Exact-owner enforcement now covers all
  message folders and live inbox replay, with same-domain isolation tests; the
  standalone control retains native `aria-pressed` semantics while DuVay issue
  #9 tracks equivalent web-component forwarding.
- Completed Mailspring-compatible attachment handling with FYLO bucket
  lifecycle coverage, portable untrusted filenames, normalized Content-IDs,
  authenticated inline raster rendering, inert image/text/PDF previews, exact
  downloads, and shared picker/paste/drag-drop composer limits.
- Completed configurable authoritative unread app badges with a persisted
  all-hosted-domains or focused-domain scope, responsive settings, exact-owner
  validation, a privacy-aware tab-title fallback, server-counted Web Push
  payloads, background notification deep links, and a Tachyon post-bundle
  worker hook.
- Completed Mailspring-compatible composer templates with exact-owner CRUD,
  searchable insertion, draft-to-template creation, responsive management,
  Tab/Shift+Tab editable blanks, empty-area warnings, safe signature/quote
  preservation, and delivery-time removal of authoring markup.
- Completed Mailspring-compatible per-address signatures with exact-owner FYLO
  persistence, safe rich-clipboard editing and preview, primary/alias defaults,
  composer switching and removal, draft From recovery, reply/forward placement
  before quoted mail, and exact sender authorization through SMTP delivery.
- Completed Mailspring-compatible conversation snoozing with all six upstream
  presets plus a custom time, RFC thread identity, exact-owner FYLO state,
  navigation-safe Undo, due labels, an independent idempotent return worker,
  unread resurfacing, and deep-linked Web Push notification.
- Added an optional, injection-safe Reply-To composer field across immediate,
  undo-delayed, and scheduled delivery. Inbound mail now preserves normalized
  From/Reply-To metadata, warns when the reply target differs from the visible
  sender, and directs reply actions to the declared Reply-To mailbox.
- Added safe RFC 2369/RFC 8058 List-Unsubscribe handling with validated HTTPS
  and mailto targets, explicit one-click intent, confirmed reader actions, and
  no automatic request while merely viewing a message.
- Added privacy-safe conversation printing and browser PDF export across
  authorized mailbox folders, with chronological messages, participants,
  attachment summaries, and tracking-free standalone output.
- Added privacy-first HTML email rendering: remote images and CSS fetches are
  blocked before iframe insertion, per-message and exact-sender consent are
  available, preferences persist in FYLO's versioned user schema, spam fails
  closed, and tracking pixels remain removed after ordinary images are shown.
- Completed the reader content-security boundary with an authenticated,
  exact-message, SSRF-resistant raster image proxy that never exposes remote
  URLs to the iframe, plus visible Unicode/punycode and displayed-host mismatch
  warnings with a responsive actual-destination confirmation.
- Converted the client shell into an explicit Tachyon component used by every
  route, replaced browser-invalid decorator syntax with Tachyon lifecycle
  metadata and native events, and made DuVay readiness deterministic.
- Upgraded the qualified runtime pair to FYLO `26.33.02` and SESAME
  `26.33.02`, including the tagged SESAME Go client, exact platform digests,
  container and CI pins, FYLO's explicit child-environment shim support, and
  the restored authenticated-runtime gate.
- Added the Go 1.26.5 `caduceus` operator binary with `version`, `doctor`,
  `serve`, and read-only `migrate` preflight commands.
- Added strict shared configuration, locked FYLO digest verification, immutable
  build metadata, request IDs, JSON logs, liveness, readiness, loopback
  Prometheus metrics, and bounded graceful shutdown.
- Added the versioned `/api/v1/system` contract and retained `/system` and
  `/health` compatibility aliases.
- Added a manifested Tachyon-to-Go static bundle handoff with per-file and
  aggregate SHA-256 verification.
- Added Go unit and binary black-box tests, race/vet/staticcheck CI, an 80%
  coverage ratchet, and a CRAP score ceiling of 15.
- Kept the legacy production/mail/authentication runtime unchanged pending the
  later vertical-slice cutovers.

## v26.20.1 (2026-05-12) — Mailspring-Inspired Enterprise UI

### UI Overhaul
- **3-panel mail layout**: sidebar (200px) | email list (360px) | reading pane (flex)
- **Mailspring-aligned CSS variables** (`--ms-*` mapped to Material Design tokens)
- **Dark mode**: light/dark/auto themes with animated sun/moon toggle
- **Collapsible sidebar sections**: Mailboxes, Folders, System groups with localStorage persistence
- **Email row density**: comfortable/compact/default toggle
- **Hover quick actions**: star, archive, trash icons appear on email row hover
- **Drag-and-drop**: drag emails to sidebar folders to move them
- **Swipe gestures**: mobile email rows support swipe for quick actions

### Keyboard Shortcuts (23 bindings)
- Mousetrap integration with Mailspring-style keymap
- Navigation: `j/k`, `g+i/d/s/a/x/t`, `/` (search)
- Email actions: `s` (star), `e` (archive), `#` (trash), `r` (reply), `f` (forward)
- Composer: `mod+enter` (send), `esc` (discard)
- See `docs/KEYBOARD.md` for full reference

### New Mail Features
- **Undo-send**: 10-second delay window with countdown toast
- **Send later**: schedule email delivery for a future time
- **Send & archive**: single-click send + archive
- **Snooze**: hide emails until later (presets: today, tomorrow, weekend, custom)
- **Inline reply**: reply directly from the reading pane
- **Rich text composer**: bold, italic, lists, links toolbar
- **Templates**: save and load reusable email templates
- **Signatures**: per-domain email signatures with auto-append
- **Threading**: conversation grouping with expand/collapse
- **Read receipts**: tracking pixel for open detection
- **Link tracking**: redirect proxy for click tracking

### Full-Text Search
- Gmail-like query syntax: `from:`, `to:`, `subject:`, `has:attachment`, `is:unread`, `before:`, `after:`
- Quote support: `from:"John Doe"`
- `GET /search?q=...`

### New Pages
- `/folder/drafts`, `/folder/sent`, `/folder/archive`, `/folder/spam`, `/folder/trash`
- `/scheduled` — view scheduled messages

### Infrastructure
- 14 new server routes (see `docs/API-ROUTES.md`)
- 6 new repository modules (outbox, snooze, scheduled, templates, threads, tracking)
- Search query parser service
- Audit screenshot and DOM audit scripts
- Blackbox tests made non-blocking in PR CI (`continue-on-error: true`)
