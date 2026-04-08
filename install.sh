#!/bin/bash
# Pryon Agentic Coding CLI installer
#
# This repo is private. Tries two methods in order:
#   1. go install  — requires Go ≥ 1.21 and git auth for github.com/pryonai
#   2. gh release download — requires GitHub CLI, authenticated to pryonai org
#
# Environment variables:
#   AGENTIC_CODING_VERSION    — pin a specific version tag (default: latest)
#   AGENTIC_CODING_INSTALL_DIR — override binary install directory
#   GOPRIVATE                 — defaults to github.com/pryonai if unset

set -euo pipefail

REPO="pryonai/agentic-coding"
BINARY_NAME="agentic-coding"
GO_MODULE="github.com/pryonai/agentic-coding/cli/cmd/agentic-coding"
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
  GOPRIVATE="${GOPRIVATE:-github.com/pryonai}" \
  GONOSUMCHECK="${GONOSUMCHECK:-github.com/pryonai/*}" \
  GONOSUMDB="${GONOSUMDB:-github.com/pryonai/*}" \
    go install "${GO_MODULE}@${VERSION}"

  if [ ! -f "${install_dir}/${BINARY_NAME}" ]; then
    echo "error: binary not found after go install (expected ${install_dir}/${BINARY_NAME})" >&2
    return 1
  fi

  echo "✓ Installed ${BINARY_NAME} → ${install_dir}/${BINARY_NAME}"
  check_path "$install_dir"
}

# ── Method 2: gh release download ────────────────────────────────────────────
install_via_gh() {
  echo "→ Installing via gh release download..."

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

  PATTERN="${BINARY_NAME}_${OS}_${ARCH}.tar.gz"
  TMP_DIR="$(mktemp -d)"
  trap 'rm -rf "$TMP_DIR"' RETURN

  if [ "$VERSION" = "latest" ]; then
    gh release download --repo "$REPO" --pattern "$PATTERN" --dir "$TMP_DIR"
  else
    gh release download "$VERSION" --repo "$REPO" --pattern "$PATTERN" --dir "$TMP_DIR"
  fi

  tar -xzf "${TMP_DIR}/${PATTERN}" -C "$TMP_DIR"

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
    echo "go install failed, falling back to gh..." >&2
    if command -v gh &>/dev/null; then
      install_via_gh
    else
      echo ""
      echo "error: go install failed and 'gh' is not installed." >&2
      echo "Install GitHub CLI (https://cli.github.com/) and re-run." >&2
      exit 1
    fi
  fi
elif command -v gh &>/dev/null; then
  install_via_gh
else
  echo ""
  echo "error: neither 'go' nor 'gh' is installed." >&2
  echo ""
  echo "Install one of:"
  echo "  Go (recommended):  https://go.dev/dl/"
  echo "  GitHub CLI:        https://cli.github.com/"
  echo ""
  echo "Then re-run this script."
  exit 1
fi

echo ""
echo "Get started:"
echo "  cd your-repo"
echo "  agentic-coding init"
echo ""
echo "Docs: https://github.com/${REPO}"
