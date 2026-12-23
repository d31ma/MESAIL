# Contributing to MESAIL

Thank you for helping. MESAIL is under construction, so please open an issue
before a large change.

## Before you start

The build tools (`kwyckr`, `kyckr`, `byckr`) have no public release yet. Without
builds of them you can still help with documents, issues and reviews. See
[README.md](README.md).

## Branches

- Start from `develop` on a `feat/<name>` or `fix/<name>` branch.
- Open your pull request against `develop`. `main` holds releases only.
- Do not force push a branch that others can see.

## Checks

- Write the test first, then the smallest change that passes it.
- Run `scripts/gates.sh`. It checks the apps your change touches.
- Say in the pull request which checks you ran and which you did not.

## Code

- The reader may read English as a second language: use plain words.
- One type per file, small functions, typed signatures, no magic values.
- Backend route methods only call one service method
  ([ADR 0009](docs/adr/0009-thin-controllers-and-numbered-error-codes.md)).
- Never commit a password, key or token.

By contributing you agree that your work is under the [MIT licence](LICENSE).
