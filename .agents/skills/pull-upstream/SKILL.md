---
name: pulling-upstream
description: Use when syncing this fork (gabriel-vasile/headscale) with upstream (juanfont/headscale) — pulling upstream/main, running tests, pushing to origin main, bumping the fork's version tag, or running servertest after a sync.
---

# Pulling from upstream

This fork (`gabriel-vasile/headscale`, remote `origin`) periodically syncs with
`juanfont/headscale` (remote `upstream`). This is the personal workflow for
that sync — not the official Headscale release process (see
`.agents/skills/release/SKILL.md` for that).

## 1. Pull and merge

```bash
git fetch upstream
git checkout main
git merge upstream/main
```

- Resolve any conflicts. Our fork carries a few permanent differences from
  upstream (e.g. the `gormsqlite` driver replacing gorm's built-in sqlite
  driver), so a conflict or a build break after a clean merge can come from
  upstream code referencing something our fork renamed or removed — check
  `hscontrol/db/` first.
- After resolving conflicts, confirm it builds before running tests:
  ```bash
  nix develop --command go build ./...
  ```

## 2. Run the regular tests (nix)

```bash
nix develop --command make test
```

This runs `go test -p=2 ./...` excluding `hscontrol/servertest`, which is slow,
and without the race detector, which needs too much memory (see the comment on
the `test` target in `Makefile`).

Do not proceed until this passes cleanly.

## 3. Push to origin main

```bash
git push origin main
```

## 4. Bump the version (fork tag)

This fork tags each pushed sync point as `v<X.Y.Z>-<N>`, where `X.Y.Z` is
upstream's current version (from `extra.headscale.version` in `mkdocs.yml`,
just merged in) and `N` is a counter:

- If a tag `v<X.Y.Z>-*` already exists, `N` is the highest existing suffix
  plus one.
- If upstream's `X.Y.Z` changed with this merge (no `v<X.Y.Z>-*` tag exists
  yet), `N` starts at 1.

```bash
# Read the version mkdocs.yml now has after the merge:
grep -A1 "headscale:" mkdocs.yml | grep version

# Find the highest existing suffix for that version, e.g. for 0.30.0:
git tag -l "v0.30.0-*" --sort=-v:refname | head -1

# Tag the pushed commit (lightweight tag, matching existing tags in this repo)
# and push it:
git tag v0.30.0-2
git push origin v0.30.0-2
```

## 5. Run servertest too

`hscontrol/servertest` is excluded from `make test` (step 2), so run it
separately once the sync is pushed and tagged:

```bash
nix develop --command go test ./hscontrol/servertest/...
```

This includes the slower convergence/race/stress/HA property tests and the
Terraform (OpenTofu) provider tests, and can take several minutes.
