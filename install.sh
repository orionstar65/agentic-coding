#!/bin/bash
# Pryon Agentic Coding CLI installer
#
# This repo is private. Tries two methods in order:
#   1. go install  — requires Go ≥ 1.21 and git auth for bitbucket.org/pryoninc
#   2. curl download — fetches pre-built binary from Bitbucket Downloads
#
# Environment variables:
#   AGENTIC_CODING_VERSION    — pin a specific version tag (default: latest)
#   AGENTIC_CODING_INSTALL_DIR — override binary install directory
#   GOPRIVATE                 — defaults to bitbucket.org/pryoninc if unset

set -euo pipefail

REPO_WORKSPACE="pryoninc"
REPO_SLUG="agentic-coding"
BINARY_NAME="agentic-coding"
GO_MODULE="bitbucket.org/pryoninc/agentic-coding/cli/cmd/agentic-coding"
BB_API="https://api.bitbucket.org/2.0/repositories/${REPO_WORKSPACE}/${REPO_SLUG}"
VERSION="${AGENTIC_CODING_VERSION:-latest}"

# Resolve the install directory used by both methods.
resolve_install_dir() {
  if [ -n "${AGENTIC_CODING_INSTALL_DIR:-}" ]; then
    echo "$AGENTIC_CODING_INSTALL_DIR"
  elif [ -w "/usr/local/bin" ]; then
    echo "/usr/local/bin"
  else
    mkdir -p "$HOME/.local/bin"
    echo "$HOME/.local/bin"
  fi
}

# Warn if the install directory is not in PATH, and offer to fix it.
check_path() {
  local install_dir="$1"
  if echo "$PATH" | tr ':' '\n' | grep -qx "$install_dir"; then
    return 0
  fi

  echo ""
  echo "Note: ${install_dir} is not in your PATH."

  # Detect shell and config file
  local shell_rc=""
  case "${SHELL:-}" in
    */zsh)  shell_rc="$HOME/.zshrc" ;;
    */bash) shell_rc="$HOME/.bashrc" ;;
  esac

  if [ -n "$shell_rc" ]; then
    echo "  Adding it to ${shell_rc} automatically..."
    echo "" >> "$shell_rc"
    echo "# Added by agentic-coding installer" >> "$shell_rc"
    echo "export PATH=\"\$PATH:${install_dir}\"" >> "$shell_rc"
    echo "  Done. Run: source ${shell_rc}"
  else
    echo "  Add this to your shell profile:"
    echo "  export PATH=\"\$PATH:${install_dir}\""
  fi
}

# ── Method 1: go install ─────────────────────────────────────────────────────
install_via_go() {
  local install_dir
  install_dir="$(resolve_install_dir)"

  echo "→ Installing via go install (GOBIN=${install_dir})..."

  # Set GOBIN so the binary lands directly in the right place — not $GOPATH/bin.
  GOBIN="$install_dir" \
  GOPRIVATE="${GOPRIVATE:-bitbucket.org/pryoninc}" \
  GONOSUMCHECK="${GONOSUMCHECK:-bitbucket.org/pryoninc/*}" \
  GONOSUMDB="${GONOSUMDB:-bitbucket.org/pryoninc/*}" \
    go install "${GO_MODULE}@${VERSION}"

  if [ ! -f "${install_dir}/${BINARY_NAME}" ]; then
    echo "error: binary not found after go install (expected ${install_dir}/${BINARY_NAME})" >&2
    return 1
  fi

  echo "✓ Installed ${BINARY_NAME} → ${install_dir}/${BINARY_NAME}"
  check_path "$install_dir"
}

# ── Method 2: curl from Bitbucket Downloads ──────────────────────────────────
install_via_bb_downloads() {
  echo "→ Installing via Bitbucket Downloads..."

  ARCH="$(uname -m)"
  case "$ARCH" in
    x86_64|amd64)   ARCH="amd64" ;;
    aarch64|arm64)  ARCH="arm64" ;;
    *) echo "error: unsupported architecture: $ARCH" >&2; return 1 ;;
  esac

  OS="$(uname -s | tr '[:upper:]' '[:lower:]')"
  case "$OS" in
    linux)  ;;
    darwin) ;;
    *) echo "error: unsupported OS: $OS" >&2; return 1 ;;
  esac

  # Resolve the version tag if "latest"
  local tag="$VERSION"
  if [ "$tag" = "latest" ]; then
    tag="$(curl -fsSL "${BB_API}/refs/tags?sort=-name&pagelen=1" \
      | grep -o '"name":"v[^"]*"' | head -1 | sed 's/"name":"//;s/"//')"
    if [ -z "$tag" ]; then
      echo "error: could not determine latest version from Bitbucket API" >&2
      return 1
    fi
  fi

  local archive="${BINARY_NAME}_${OS}_${ARCH}.tar.gz"
  local download_url="${BB_API}/downloads/${archive}"
  local TMP_DIR
  TMP_DIR="$(mktemp -d)"
  trap 'rm -rf "$TMP_DIR"' RETURN

  echo "  Downloading ${archive} (${tag})..."
  if ! curl -fsSL -o "${TMP_DIR}/${archive}" "${download_url}"; then
    echo "error: download failed from ${download_url}" >&2
    echo "  You may need Bitbucket authentication. Set BITBUCKET_TOKEN or use 'go install' instead." >&2
    return 1
  fi

  tar -xzf "${TMP_DIR}/${archive}" -C "$TMP_DIR"

  local install_dir
  install_dir="$(resolve_install_dir)"

  cp "${TMP_DIR}/${BINARY_NAME}" "${install_dir}/${BINARY_NAME}"
  chmod +x "${install_dir}/${BINARY_NAME}"
  echo "✓ Installed ${BINARY_NAME} → ${install_dir}/${BINARY_NAME}"
  check_path "$install_dir"
}

# ── Try methods in order ──────────────────────────────────────────────────────
if command -v go &>/dev/null; then
  if ! install_via_go; then
    echo "go install failed, falling back to Bitbucket Downloads..." >&2
    install_via_bb_downloads
  fi
else
  echo "→ Go not found, trying Bitbucket Downloads..."
  install_via_bb_downloads
fi

echo ""
echo "Get started:"
echo "  cd your-repo"
echo "  agentic-coding init"
echo ""
echo "Docs: https://bitbucket.org/${REPO_WORKSPACE}/${REPO_SLUG}"
