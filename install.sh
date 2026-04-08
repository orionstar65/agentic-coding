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
GO_MODULE="github.com/pryonai/agentic-coding/cli"
VERSION="${AGENTIC_CODING_VERSION:-latest}"

# ── Method 1: go install ─────────────────────────────────────────────────────
install_via_go() {
  echo "→ Installing via go install..."

  GOPRIVATE="${GOPRIVATE:-github.com/pryonai}" \
  GONOSUMCHECK="${GONOSUMCHECK:-github.com/pryonai/*}" \
  GONOSUMDB="${GONOSUMDB:-github.com/pryonai/*}" \
    go install "${GO_MODULE}@${VERSION}"

  # The module lives under cli/, so go install names the binary 'cli'.
  # Rename it to 'agentic-coding'.
  GOBIN="${GOPATH:-$HOME/go}/bin"
  if [ -f "${GOBIN}/cli" ]; then
    mv "${GOBIN}/cli" "${GOBIN}/${BINARY_NAME}"
  fi

  if [ ! -f "${GOBIN}/${BINARY_NAME}" ]; then
    echo "error: binary not found after go install (expected ${GOBIN}/${BINARY_NAME})" >&2
    return 1
  fi

  echo "✓ Installed ${BINARY_NAME} → ${GOBIN}/${BINARY_NAME}"

  if ! echo "$PATH" | tr ':' '\n' | grep -qx "$GOBIN"; then
    echo ""
    echo "Note: ${GOBIN} is not in your PATH. Add to your shell profile:"
    echo "  export PATH=\"\$PATH:${GOBIN}\""
  fi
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

  INSTALL_DIR="${AGENTIC_CODING_INSTALL_DIR:-}"
  if [ -z "$INSTALL_DIR" ]; then
    if [ -w "/usr/local/bin" ]; then
      INSTALL_DIR="/usr/local/bin"
    else
      INSTALL_DIR="$HOME/.local/bin"
      mkdir -p "$INSTALL_DIR"
    fi
  fi

  cp "${TMP_DIR}/${BINARY_NAME}" "${INSTALL_DIR}/${BINARY_NAME}"
  chmod +x "${INSTALL_DIR}/${BINARY_NAME}"
  echo "✓ Installed ${BINARY_NAME} → ${INSTALL_DIR}/${BINARY_NAME}"

  if ! echo "$PATH" | tr ':' '\n' | grep -qx "$INSTALL_DIR"; then
    echo ""
    echo "Note: ${INSTALL_DIR} is not in your PATH. Add to your shell profile:"
    echo "  export PATH=\"\$PATH:${INSTALL_DIR}\""
  fi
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
