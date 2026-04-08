# CLI Distribution — Options & Exploration

**Date:** 2026-04-08
**Status:** Parked — proceeding with hybrid go/gh installer for now
**Context:** The `pryonai/agentic-coding` repo is private (security team requirement), so the
original curl-pipe install against raw GitHub URLs doesn't work. This note captures the
options explored and what would be needed to resume each path.

---

## Current approach (shipped)

`install.sh` tries two methods in order:

1. **`go install`** — sets `GOPRIVATE=github.com/pryonai` automatically, works for any engineer
   with Go ≥ 1.21 and git auth configured for the pryonai org.
2. **`gh release download`** — fallback for engineers without Go; requires GitHub CLI,
   authenticated to the pryonai org.

**Known limitation:** `go install github.com/pryonai/agentic-coding/cli/cmd/agentic-coding@latest` (old path) installed a
binary named `cli` (Go uses the last module path segment). The script renames it to
`agentic-coding` post-install. This is a workaround. The proper fix is to restructure the
module so the install path ends in `agentic-coding`:

```
# Option A — move go.mod to repo root (module = github.com/pryonai/agentic-coding)
go install github.com/pryonai/agentic-coding@latest   # binary: agentic-coding ✓

# Option B — cmd subdirectory convention
go install github.com/pryonai/agentic-coding/cmd/agentic-coding@latest   # binary: agentic-coding ✓
```

Option B is the more conventional Go layout for repos with multiple packages. Either works.
This refactor is low-risk (internal paths only change) but not urgent while the rename
workaround is in place.

---

## Homebrew tap (explore later)

### What exists

Pryon has a Homebrew tap at:
- **URL:** https://bitbucket.org/pryoninc/homebrew-tap/src/main/
- **Current use:** hosts scripts only, no CLI formulae

### How Homebrew taps work with Bitbucket

Homebrew's `brew tap` natively assumes GitHub. For Bitbucket, engineers use `--custom-remote`:

```bash
# One-time tap setup
brew tap pryonai/homebrew-tap https://bitbucket.org/pryoninc/homebrew-tap

# Then install/upgrade normally
brew install agentic-coding
brew upgrade agentic-coding
```

### Binary distribution: GCS approach

The cleanest path for a private repo with pre-built binaries:

1. **GoReleaser** builds platform tarballs as today
2. **GitHub Actions** (using a SA) uploads them to a GCS bucket:
   ```
   gs://pryon-artifacts/agentic-coding/v1.2.0/agentic-coding_darwin_arm64.tar.gz
   gs://pryon-artifacts/agentic-coding/v1.2.0/agentic-coding_darwin_amd64.tar.gz
   gs://pryon-artifacts/agentic-coding/v1.2.0/agentic-coding_linux_amd64.tar.gz
   gs://pryon-artifacts/agentic-coding/v1.2.0/checksums.txt
   ```
3. **Homebrew formula** in the tap repo downloads from GCS URLs
4. Engineers authenticate via their existing GCP credentials (`gcloud auth login`)

### GCP permissions needed

| Principal | Role | Scope |
|-----------|------|-------|
| CI service account | `roles/storage.objectCreator` | bucket |
| Pryon engineers (via Google identity) | `roles/storage.objectViewer` | bucket |

For engineer access, use IAM with `allAuthenticatedUsers` **scoped to the Pryon domain** via
a GCP org policy — not truly public, but transparent to engineers who are already GCP-authed.

### Homebrew formula sketch

```ruby
class AgenticCoding < Formula
  desc "Bootstrap any repo for agentic coding with one command"
  homepage "https://github.com/pryonai/agentic-coding"
  version "1.0.0"
  license "Apache-2.0"

  GCS_BASE = "https://storage.googleapis.com/pryon-artifacts/agentic-coding/v#{version}"

  on_macos do
    on_arm do
      url "#{GCS_BASE}/agentic-coding_darwin_arm64.tar.gz"
      sha256 "FILL_FROM_checksums.txt"
    end
    on_intel do
      url "#{GCS_BASE}/agentic-coding_darwin_amd64.tar.gz"
      sha256 "FILL_FROM_checksums.txt"
    end
  end

  on_linux do
    on_arm do
      url "#{GCS_BASE}/agentic-coding_linux_arm64.tar.gz"
      sha256 "FILL_FROM_checksums.txt"
    end
    on_intel do
      url "#{GCS_BASE}/agentic-coding_linux_amd64.tar.gz"
      sha256 "FILL_FROM_checksums.txt"
    end
  end

  def install
    bin.install "agentic-coding"
  end

  test do
    assert_match version.to_s, shell_output("#{bin}/agentic-coding --version")
  end
end
```

### Release automation

Update `.github/workflows/release.yml` to add a step after GoReleaser:

```yaml
- name: Upload artifacts to GCS
  uses: google-github-actions/upload-cloud-storage@v2
  with:
    path: cli/dist
    destination: pryon-artifacts/agentic-coding/${{ github.ref_name }}
    glob: "*.tar.gz,*.zip,checksums.txt"
  env:
    # SA key stored as repo secret
    GOOGLE_APPLICATION_CREDENTIALS: ${{ secrets.GCP_ARTIFACTS_SA_KEY }}

- name: Update Homebrew formula
  run: |
    # Script to update sha256 values in tap repo and commit
    # Needs BITBUCKET_TOKEN secret + write access to pryoninc/homebrew-tap
    scripts/update-homebrew-formula.sh "${{ github.ref_name }}"
```

The `update-homebrew-formula.sh` script would:
1. Read `checksums.txt` from the GCS upload
2. Clone the homebrew-tap Bitbucket repo
3. Sed in the new version + sha256 values in the formula
4. Commit and push

### Why Homebrew wins over go install long-term

| | `go install` | Homebrew |
|---|---|---|
| Requires Go | ✅ | ❌ |
| Works for non-Go engineers | ❌ | ✅ |
| `upgrade` command | manual re-run | `brew upgrade` |
| Binary naming issue | needs rename workaround | no issue |
| Setup complexity | GOPRIVATE + git auth | `brew tap` once |

---

## Resuming this work

To implement Homebrew distribution:

1. Confirm GCS bucket name with infra team
2. Create SA with `objectCreator` role, store key as `GCP_ARTIFACTS_SA_KEY` repo secret
3. Configure org IAM policy restricting GCS read to `@pryon.com` accounts
4. Fix the Go module naming (Option B above) so binary name is correct everywhere
5. Write `scripts/update-homebrew-formula.sh`
6. Update `release.yml` with GCS upload + formula update steps
7. Add formula to `pryoninc/homebrew-tap` repo
8. Update `install.sh` to prefer Homebrew when tap is detected, fall back to go/gh
9. Update `README.md` quickstart to show `brew install` as the primary path
