#!/bin/bash

set -e

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
BINARY_PATH="$SCRIPT_DIR/sgdu"
INSTALL_DIR="/usr/local/bin"
SYMLINK_PATH="$INSTALL_DIR/sgdu"

RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m'

echo -e "${BLUE}Installing sgdu...${NC}"

detect_distro() {
    if [ -f /etc/os-release ]; then
        . /etc/os-release
        echo "$ID"
    elif [ -f /etc/redhat-release ]; then
        echo "rhel"
    elif [ -f /etc/debian_version ]; then
        echo "debian"
    else
        echo "unknown"
    fi
}

install_go() {
    local distro=$(detect_distro)
    
    if command -v go >/dev/null 2>&1; then
        echo -e "${GREEN}Go is already installed ($(go version))${NC}"
        return 0
    fi
    
    echo -e "${YELLOW}Go not found. Installing Go...${NC}"
    
    case "$distro" in
        "ubuntu"|"debian"|"pop"|"mint")
            echo "Detected Debian/Ubuntu-based system"
            sudo apt update
            sudo apt install -y golang-go
            ;;
        "fedora")
            echo "Detected Fedora"
            sudo dnf install -y golang
            ;;
        "centos"|"rhel"|"rocky"|"alma")
            echo "Detected RHEL/CentOS-based system"
            sudo yum install -y golang || sudo dnf install -y golang
            ;;
        "arch"|"manjaro")
            echo "Detected Arch-based system"
            sudo pacman -S --noconfirm go
            ;;
        "opensuse"|"suse")
            echo "Detected openSUSE"
            sudo zypper install -y go
            ;;
        *)
            echo -e "${RED}Unknown distribution: $distro${NC}"
            echo -e "${YELLOW}Please install Go manually:${NC}"
            echo "  - Download from: https://golang.org/dl/"
            echo "  - Or use your package manager"
            exit 1
            ;;
    esac
    
    # Verify Go installation
    if command -v go >/dev/null 2>&1; then
        echo -e "${GREEN}Go installed successfully ($(go version))${NC}"
    else
        echo -e "${RED}Failed to install Go${NC}"
        exit 1
    fi
}

# Install Go dependencies
install_dependencies() {
    echo -e "${YELLOW}Installing Go dependencies...${NC}"
    cd "$SCRIPT_DIR"
    go mod download
    echo -e "${GREEN}Dependencies installed${NC}"
}

# Build the binary
build_binary() {
    echo -e "${YELLOW}Building sgdu...${NC}"
    cd "$SCRIPT_DIR"
    go build -o sgdu cmd/sgdu/*.go
    echo -e "${GREEN}Build completed${NC}"
}

# Install Go if needed
install_go

# Install dependencies
install_dependencies

# Check if binary exists or build it
if [ ! -f "$BINARY_PATH" ]; then
    build_binary
else
    echo -e "${GREEN}Binary already exists${NC}"
fi

# Check if we need sudo for installation
if [ ! -w "$INSTALL_DIR" ]; then
    echo -e "${YELLOW}Installing to $INSTALL_DIR requires root privileges${NC}"
    
    # Remove existing symlink if it exists
    if [ -L "$SYMLINK_PATH" ]; then
        echo "Removing existing symlink..."
        sudo rm -f "$SYMLINK_PATH"
    fi
    
    # Create new symlink
    echo "Creating symlink: $SYMLINK_PATH -> $BINARY_PATH"
    sudo ln -sf "$BINARY_PATH" "$SYMLINK_PATH"
else
    # Remove existing symlink if it exists
    if [ -L "$SYMLINK_PATH" ]; then
        echo "Removing existing symlink..."
        rm -f "$SYMLINK_PATH"
    fi
    
    # Create new symlink
    echo "Creating symlink: $SYMLINK_PATH -> $BINARY_PATH"
    ln -sf "$BINARY_PATH" "$SYMLINK_PATH"
fi

echo -e "${GREEN}sgdu installed successfully!${NC}"
echo -e "${BLUE}You can now run 'sgdu' from anywhere.${NC}"
echo ""
echo -e "${YELLOW}Try it: sgdu --help${NC}"