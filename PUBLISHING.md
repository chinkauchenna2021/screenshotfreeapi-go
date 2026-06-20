# Publishing the Go SDK

This guide explains how to publish `screenshotfreeapi-go` to the Go module proxy so
developers can install it with `go get github.com/chinkauchenna2021/screenshotfreeapi-go`.

---

## Prerequisites

1. **GitHub repository** — create `github.com/chinkauchenna2021/screenshotfreeapi-go` and
   push the contents of this directory to the `main` branch.
2. **Go 1.21+** installed locally.
3. The `go.mod` module path must match the repository URL:
   ```
   module github.com/chinkauchenna2021/screenshotfreeapi-go
   ```

---

## Step 1 — Verify the code compiles

Run these commands from the `sdks/go` directory before tagging:

```bash
# Type-check and vet
go vet ./...

# Run tests (if any are present)
go test ./...
```

Fix any errors before continuing.

---

## Step 2 — Tag the release

Go modules use semantic version tags. Create and push a tag:

```bash
git tag v1.0.0
git push origin v1.0.0
```

Tag conventions:
- `v1.0.0` — first stable release
- `v1.0.1` — patch (bug fixes only, no new API)
- `v1.1.0` — minor (backward-compatible new features)
- `v2.0.0` — major (breaking changes — see the v2 note below)

---

## Step 3 — How Go module publishing works

Unlike npm or PyPI, Go has **no upload step**. The module proxy
(`proxy.golang.org`) fetches the code directly from GitHub when a developer
first runs `go get`.

The flow is:
```
Developer: go get github.com/chinkauchenna2021/screenshotfreeapi-go@v1.0.0
               ↓
proxy.golang.org fetches the tag from GitHub
               ↓
Module is cached in the proxy; pkg.go.dev auto-indexes it
```

You do not need to run any upload command.

---

## Step 4 — Verify on pkg.go.dev

After pushing the tag, the documentation page is available at:

```
https://pkg.go.dev/github.com/chinkauchenna2021/screenshotfreeapi-go@v1.0.0
```

It may take a few minutes to appear. pkg.go.dev renders GoDoc comments from
the source automatically.

---

## Step 5 — Force proxy indexing (if the page is slow to appear)

If `pkg.go.dev` has not indexed the new version within 10 minutes, trigger it
manually:

```bash
GOPROXY=https://proxy.golang.org go get github.com/chinkauchenna2021/screenshotfreeapi-go@v1.0.0
```

Or use the `pkg.go.dev` fetch endpoint directly:

```bash
curl "https://pkg.go.dev/github.com/chinkauchenna2021/screenshotfreeapi-go@v1.0.0"
```

---

## Step 6 — Module proxy caching notes

- The proxy caches module zips **permanently** — a published version cannot
  be unpublished (this is intentional for supply-chain stability).
- If a tag is deleted from GitHub and re-pushed with different content,
  the proxy will serve the original cached version to existing users.
- To retract a version (signal it should not be used), add a `retract`
  directive to `go.mod`:
  ```go
  retract v1.0.1 // critical bug — use v1.0.2
  ```

---

## Version compatibility rules

### v1.x — single module path

All `v1.x.y` releases use the same module path:
```
module github.com/chinkauchenna2021/screenshotfreeapi-go
```

Developers pin with: `go get github.com/chinkauchenna2021/screenshotfreeapi-go@v1.2.3`

### v2+ — module path change required

Go's import compatibility rule requires that breaking changes (major version
≥ v2) use a new module path. For v2:

1. Update `go.mod`:
   ```
   module github.com/chinkauchenna2021/screenshotfreeapi-go/v2
   ```
2. Update all internal imports to `github.com/chinkauchenna2021/screenshotfreeapi-go/v2/screenshotfreeapi`.
3. Tag as `v2.0.0`.

Consumers update with:
```bash
go get github.com/chinkauchenna2021/screenshotfreeapi-go/v2@v2.0.0
```

Both v1 and v2 can coexist in the same Go project if needed.

---

## Step 7 — GitHub Actions workflow for auto-tagging

Create `.github/workflows/release.yml` in the repository root to
automatically tag a release when a semver-format branch is merged to `main`:

```yaml
name: Release

on:
  push:
    branches: [main]

jobs:
  tag:
    runs-on: ubuntu-latest
    permissions:
      contents: write
    steps:
      - uses: actions/checkout@v4
        with:
          fetch-depth: 0

      - name: Set up Go
        uses: actions/setup-go@v5
        with:
          go-version: "1.21"

      - name: Vet
        run: go vet ./...
        working-directory: sdks/go

      - name: Test
        run: go test ./...
        working-directory: sdks/go

      - name: Create release tag
        uses: mathieudutour/github-tag-action@v6.1
        with:
          github_token: ${{ secrets.GITHUB_TOKEN }}
          default_bump: patch
          tag_prefix: "v"
```

This workflow:
1. Vets and tests the module on every push to `main`.
2. Creates a new semver tag automatically (bumps the patch version by default).
3. The new tag is pushed to GitHub, which triggers proxy indexing.

To bump a minor or major version, include `#minor` or `#major` in the commit
message body.

---

## Troubleshooting

### `go get` returns "not found"

- Confirm the GitHub repository is **public**.
- Confirm the tag exists: `git ls-remote --tags origin | grep v1.0.0`
- Check that `go.mod` is in the **root** of the repository (not a subdirectory).

### pkg.go.dev shows an old version

The page may be cached. Append `?tab=versions` to the URL to list all indexed
versions, then click the new one.

### `invalid module path` error

The `module` directive in `go.mod` must exactly match the GitHub repository
URL. Casing matters on case-sensitive file systems.

### `sum database lookup failed`

The Go checksum database (`sum.golang.org`) verifies module integrity. If the
tag was recreated after the first `go get`, the hash will not match. Do not
delete and recreate tags — always create a new version tag instead.

### Building in a private/air-gapped environment

Set `GONOSUMCHECK` and `GOFLAGS` as appropriate:

```bash
export GONOSUMCHECK=github.com/chinkauchenna2021/screenshotfreeapi-go
export GOPROXY=direct  # bypass proxy, fetch directly from GitHub
go get github.com/chinkauchenna2021/screenshotfreeapi-go@v1.0.0
```
