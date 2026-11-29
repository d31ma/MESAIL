# Mesail's own DuVay components

DuVay keeps only the components that copy an HTML tag. Mesail owns the others
it uses. They live here, made with the DuVay SDK. This is the trial in the
DuVay SDK plan (DuVay's `PLAN.md`, part 4).

## What is here

| Path | What it is |
|---|---|
| `duvay.project.json` | The DuVay pin, Mesail's prefix (`mesail`) and the list of components. |
| `components/<tag>/` | One component: code, styles, spec, tests and a demo page. |
| `.duvay/base/` | The DuVay files as they were copied. `update` needs them for its three-way merge. Keep them in git. |
| `vendor/duvay/` | The pinned DuVay source. Not in git; the helper script makes it. Never edit it. |
| `DUVAY-LICENSE` | DuVay's MIT license. The copies come from DuVay, so it covers them. |

A copy keeps its `w-` name, so no page changes. Its styles still come from
DuVay's CSS.

Mesail's rules (`CLAUDE.md`, ADR 0004) allow JavaScript only for these DuVay
copies, their tests and their test tools, so `ui/` holds copies only. A new
component of Mesail's own needs a rule change first.

## How the app gets them

`scripts/vendor/duvay-components.txt` lists the DuVay modules Mesail bundles.
A line `ui:<tag>` bundles the component `<tag>` from here instead.
`scripts/vendor/duvay.sh --app <app>` builds `duvay-mesail.js` for each app.
`PROVENANCE.json` records, under `ui`, which copies went into the bundle and
from which DuVay commit.

Until DuVay releases the SDK, the build needs
`MESAIL_DUVAY_COMMIT` set to the commit in `duvay.project.json`.

## Commands

Run these from the repository root.

Check every component (the files, the rules and the tests):

```bash
scripts/vendor/duvay-ui.sh check
```

Run another SDK command, for example `new`, `copy`, `note`, `pin` or `update`:

```bash
scripts/vendor/duvay-ui.sh sdk note w-alert "why it changed"
```

The web app's gates run `check` too. The tests need Playwright's Chromium
headless shell (Playwright 1.60.0), the same one the responsive test setup
installs.

The SDK guide for people and agents is `ui/vendor/duvay/sdk/AGENTS.md`.

## Take a DuVay change into a copy

1. Move the source: `MESAIL_DUVAY_COMMIT=<new commit> scripts/vendor/duvay-ui.sh source`.
2. Record the pin: `MESAIL_DUVAY_COMMIT=<new commit> scripts/vendor/duvay-ui.sh sdk pin`.
3. Every copy Mesail changed needs a note first (`sdk note`).
4. Merge: `scripts/vendor/duvay-ui.sh sdk update`.
5. Fix any conflict, then `sdk note`.
6. Add a note to each copy whose code changed (`sdk note <tag> "why"`); the
   rules ask for a note on every change.
7. Run `check`, then rebuild both apps' bundles.
