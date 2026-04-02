#!/bin/bash
# Pryon Agentic Coding CLI installer
# Usage: curl -fsSL https://raw.githubusercontent.com/pryon/agentic-coding/main/install.sh | bash
#
# Environment variables:
#   AGENTIC_CODING_VERSION  — pin a specific version (default: latest)
#   AGENTIC_CODING_INSTALL_DIR — install directory (default: ~/.local/bin or /usr/local/bin)

set -euo pipefail

REPO="pryon/agentic-coding"
BINARY_NAME="agentic-coding"
VERSION="${AGENTIC_CODING_VERSION:-}"

# ---- OS detection ----
OS="$(uname -s | tr '[:upper:]' '[:lower:]')"
case "$OS" in
    linux)   OS="linux" ;;
    darwin)  OS="darwin" ;;
    mingw*|msys*|cygwin*) OS="windows" ;;
    *)
        echo "Unsupported OS: $OS" >&2
        exit 1
        ;;
esac

# ---- Architecture detection ----
ARCH="$(uname -m)"
case "$ARCH" in
    x86_64|amd64)   ARCH="amd64" ;;
    aarch64|arm64)  ARCH="arm64" ;;
    *)
        echo "Unsupported architecture: $ARCH" >&2
        exit 1
        ;;
esac

# ---- Resolve latest version ----
resolve_latest_version() {
    if command -v curl &>/dev/null; then
        curl -fsSL "https://api.github.com/repos/${REPO}/releases/latest" \
            | grep '"tag_name"' \
            | sed -E 's/.*"tag_name": *"([^"]+)".*/\1/'
    elif command -v wget &>/dev/null; then
        wget -qO- "https://api.github.com/repos/${REPO}/releases/latest" \
            | grep '"tag_name"' \
            | sed -E 's/.*"tag_name": *"([^"]+)".*/\1/'
    else
        echo "Error: curl or wget is required" >&2
        exit 1
    fi
}

if [ -z "$VERSION" ]; then
    echo "Resolving latest version..."
    VERSION="$(resolve_latest_version)"
    if [ -z "$VERSION" ]; then
        echo "Error: could not determine latest version" >&2
        exit 1
    fi
fi

echo "Installing ${BINARY_NAME} ${VERSION} (${OS}/${ARCH})"

# ---- Build download URL ----
EXT="tar.gz"
if [ "$OS" = "windows" ]; then
    EXT="zip"
    BINARY_NAME="${BINARY_NAME}.exe"
fi

ARCHIVE_NAME="${BINARY_NAME%.*}_${OS}_${ARCH}.${EXT}"
DOWNLOAD_URL="https://github.com/${REPO}/releases/download/${VERSION}/${ARCHIVE_NAME}"

# ---- Download ----
TMP_DIR="$(mktemp -d)"
trap 'rm -rf "$TMP_DIR"' EXIT

echo "Downloading from ${DOWNLOAD_URL}..."

if command -v curl &>/dev/null; then
    curl -fsSL -o "${TMP_DIR}/${ARCHIVE_NAME}" "$DOWNLOAD_URL"
elif command -v wget &>/dev/null; then
    wget -q -O "${TMP_DIR}/${ARCHIVE_NAME}" "$DOWNLOAD_URL"
else
    echo "Error: curl or wget is required" >&2
    exit 1
fi

# ---- Extract ----
cd "$TMP_DIR"
if [ "$EXT" = "tar.gz" ]; then
    tar -xzf "$ARCHIVE_NAME"
else
    unzip -q "$ARCHIVE_NAME"
fi

EXTRACTED_BINARY="${TMP_DIR}/agentic-coding"
if [ "$OS" = "windows" ]; then
    EXTRACTED_BINARY="${TMP_DIR}/agentic-coding.exe"
fi

if [ ! -f "$EXTRACTED_BINARY" ]; then
    echo "Error: binary not found in archive" >&2
    exit 1
fi

chmod +x "$EXTRACTED_BINARY"

# ---- Choose install directory ----
INSTALL_DIR="${AGENTIC_CODING_INSTALL_DIR:-}"
if [ -z "$INSTALL_DIR" ]; then
    if [ -w "/usr/local/bin" ]; then
        INSTALL_DIR="/usr/local/bin"
    else
        INSTALL_DIR="$HOME/.local/bin"
        mkdir -p "$INSTALL_DIR"
    fi
fi

INSTALL_PATH="${INSTALL_DIR}/${BINARY_NAME}"

# ---- Install ----
cp "$EXTRACTED_BINARY" "$INSTALL_PATH"
chmod +x "$INSTALL_PATH"

echo ""
echo "✓ Installed ${BINARY_NAME} ${VERSION} to ${INSTALL_PATH}"

# ---- PATH check ----
if ! echo "$PATH" | grep -q "$INSTALL_DIR"; then
    echo ""
    echo "Note: ${INSTALL_DIR} is not in your PATH."
    echo "Add this to your shell profile (~/.bashrc, ~/.zshrc, etc.):"
    echo "  export PATH=\"\$PATH:${INSTALL_DIR}\""
fi

echo ""
echo "Get started:"
echo "  cd your-repo"
echo "  agentic-coding init"
echo ""
echo "Documentation: https://github.com/${REPO}"
