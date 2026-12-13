#!/bin/bash
# Terraform Provider for Sylve - Installation Script

set -e

VERSION="0.1.0"
PROVIDER_NAME="terraform-provider-sylve"
PROVIDER_NAMESPACE="alchemilla.io/sylve/sylve"

echo "=== Terraform Provider for Sylve - Installation ==="
echo ""

# Detect OS and Architecture
OS=$(uname -s | tr '[:upper:]' '[:lower:]')
ARCH=$(uname -m)

case $ARCH in
    x86_64)
        ARCH="amd64"
        ;;
    aarch64)
        ARCH="arm64"
        ;;
    arm64)
        ARCH="arm64"
        ;;
esac

case $OS in
    linux)
        OS="linux"
        ;;
    darwin)
        OS="darwin"
        ;;
    freebsd)
        OS="freebsd"
        ;;
    *)
        echo "Unsupported OS: $OS"
        exit 1
        ;;
esac

PLATFORM="${OS}_${ARCH}"
echo "Detected platform: $PLATFORM"
echo ""

# Step 1: Build the provider
echo "Step 1: Building provider..."
if ! go build -o $PROVIDER_NAME; then
    echo "Error: Failed to build provider"
    exit 1
fi
echo "✓ Provider built successfully"
echo ""

# Step 2: Create installation directory
echo "Step 2: Creating installation directory..."
INSTALL_DIR="$HOME/.terraform.d/plugins/$PROVIDER_NAMESPACE/$VERSION/$PLATFORM"
mkdir -p "$INSTALL_DIR"
echo "✓ Created: $INSTALL_DIR"
echo ""

# Step 3: Install provider binary
echo "Step 3: Installing provider binary..."
mv "$PROVIDER_NAME" "$INSTALL_DIR/"
chmod +x "$INSTALL_DIR/$PROVIDER_NAME"
echo "✓ Installed: $INSTALL_DIR/$PROVIDER_NAME"
echo ""

# Step 4: Verify installation
echo "Step 4: Verifying installation..."
if [ -f "$INSTALL_DIR/$PROVIDER_NAME" ]; then
    echo "✓ Installation verified successfully"
else
    echo "✗ Installation verification failed"
    exit 1
fi
echo ""

# Step 5: Display configuration instructions
echo "=== Installation Complete ==="
echo ""
echo "Provider details:"
echo "  Name:      Sylve"
echo "  Namespace: $PROVIDER_NAMESPACE"
echo "  Version:   $VERSION"
echo "  Platform:  $PLATFORM"
echo ""
echo "To use the provider in your Terraform configuration, add:"
echo ""
echo "terraform {"
echo "  required_providers {"
echo "    sylve = {"
echo "      source = \"$PROVIDER_NAMESPACE\""
echo "      version = \"~> $VERSION\""
echo "    }"
echo "  }"
echo "}"
echo ""
echo "provider \"sylve\" {"
echo "  host  = \"https://sylve.example.com\""
echo "  token = var.sylve_api_token"
echo "}"
echo ""
echo "Environment variables can also be used:"
echo "  export SYLVE_HOST=\"https://sylve.example.com\""
echo "  export SYLVE_TOKEN=\"your-api-token\""
echo ""
