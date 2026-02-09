#!/usr/bin/env bash
# VibeVault installer -- downloads the latest release from GitHub.
# Usage: curl -sSf https://raw.githubusercontent.com/Mercury0226/vibevault/main/install.sh | bash
set -euo pipefail

REPO="Mercury0226/vibevault"
INSTALL_DIR="${INSTALL_DIR:-/usr/local/bin}"

# Detect OS and arch
OS="$(uname -s | tr '[:upper:]' '[:lower:]')"
ARCH="$(uname -m)"

case "$ARCH" in
  x86_64|amd64) ARCH="amd64" ;;
  aarch64|arm64) ARCH="arm64" ;;
  *) echo "Unsupported architecture: $ARCH" >&2; exit 1 ;;
esac

case "$OS" in
  linux|darwin) ;;
  *) echo "Unsupported OS: $OS (use install.ps1 for Windows)" >&2; exit 1 ;;
esac

# Fetch latest release tag
echo "Fetching latest release..."
TAG=$(curl -sS "https://api.github.com/repos/${REPO}/releases/latest" | grep '"tag_name"' | head -1 | cut -d'"' -f4)
if [ -z "$TAG" ]; then
  echo "Could not determine latest release. Check https://github.com/${REPO}/releases" >&2
  exit 1
fi
VERSION="${TAG#v}"

FILENAME="vibevault_${VERSION}_${OS}_${ARCH}.tar.gz"
URL="https://github.com/${REPO}/releases/download/${TAG}/${FILENAME}"
CHECKSUM_URL="https://github.com/${REPO}/releases/download/${TAG}/checksums.txt"

echo "Downloading vibevault ${VERSION} for ${OS}/${ARCH}..."
TMP=$(mktemp -d)
trap 'rm -rf "$TMP"' EXIT

curl -sSfL "$URL" -o "${TMP}/${FILENAME}"
curl -sSfL "$CHECKSUM_URL" -o "${TMP}/checksums.txt"

EXPECTED_SHA=$(grep " ${FILENAME}$" "${TMP}/checksums.txt" | awk '{print $1}')
if [ -z "$EXPECTED_SHA" ]; then
  echo "Checksum not found for ${FILENAME}" >&2
  exit 1
fi

if command -v sha256sum >/dev/null 2>&1; then
  echo "${EXPECTED_SHA}  ${TMP}/${FILENAME}" | sha256sum -c - >/dev/null
elif command -v shasum >/dev/null 2>&1; then
  echo "${EXPECTED_SHA}  ${TMP}/${FILENAME}" | shasum -a 256 -c - >/dev/null
else
  echo "No SHA-256 tool found (sha256sum/shasum). Aborting." >&2
  exit 1
fi

tar -xzf "${TMP}/${FILENAME}" -C "$TMP"

# Install
if [ -w "$INSTALL_DIR" ]; then
  mv "${TMP}/vibevault" "${INSTALL_DIR}/vibevault"
else
  echo "Installing to ${INSTALL_DIR} (requires sudo)..."
  sudo mv "${TMP}/vibevault" "${INSTALL_DIR}/vibevault"
fi

chmod +x "${INSTALL_DIR}/vibevault"

# Create backward-compat symlink: vibekey → vibevault
ln -sf "${INSTALL_DIR}/vibevault" "${INSTALL_DIR}/vibekey"

echo ""
echo "vibevault ${VERSION} installed to ${INSTALL_DIR}/vibevault"
echo ""
echo "Get started:"
echo "  vibevault add openai.api_key      # Add a key (auto-init, auto-profile, auto-link)"
echo "  vibevault install cursor           # Set up MCP in your AI tool"
echo "  vibevault run -- npm run dev       # Run with secrets injected"
