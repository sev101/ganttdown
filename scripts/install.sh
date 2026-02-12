#!/bin/bash
# Ganttdown installer script
# Usage: curl -sSL \
#   https://raw.githubusercontent.com/sev101/ganttdown/main/scripts/install.sh | bash

set -e

# Must match the GitHub repository (owner/repo) so the script can download from Releases.
REPO="sev101/ganttdown"
INSTALL_DIR="/usr/local/bin"
BINARY_NAME="ganttdown"

# Detect OS and architecture
OS=$(uname -s | tr '[:upper:]' '[:lower:]')
ARCH=$(uname -m)

case "$ARCH" in
    x86_64) ARCH="amd64" ;;
    aarch64|arm64) ARCH="arm64" ;;
    *) echo "Unsupported architecture: $ARCH"; exit 1 ;;
esac

case "$OS" in
    darwin|linux) ;;
    *) echo "Unsupported OS: $OS"; exit 1 ;;
esac

ASSET_NAME="${BINARY_NAME}-${OS}-${ARCH}"

echo "Detecting system: ${OS}/${ARCH}"
echo "Downloading ${ASSET_NAME}..."

# Get latest release URL
DOWNLOAD_URL="https://github.com/${REPO}/releases/latest/download/${ASSET_NAME}"

# Download to temp location
TMP_FILE=$(mktemp)
curl -sSL "$DOWNLOAD_URL" -o "$TMP_FILE"

# Install
echo "Installing to ${INSTALL_DIR}/${BINARY_NAME}..."
chmod +x "$TMP_FILE"

if [ -w "$INSTALL_DIR" ]; then
    mv "$TMP_FILE" "${INSTALL_DIR}/${BINARY_NAME}"
else
    sudo mv "$TMP_FILE" "${INSTALL_DIR}/${BINARY_NAME}"
fi

echo ""
echo "✓ Ganttdown installed successfully!"
echo ""
echo "Quick start:"
echo "  ganttdown --help"
echo "  ganttdown tasks.md > chart.svg"
echo ""
