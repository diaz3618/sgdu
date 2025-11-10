#!/bin/bash

INSTALL_DIR="/usr/local/bin"
SYMLINK_PATH="$INSTALL_DIR/sgdu"

echo "Uninstalling sgdu..."

# Check if symlink exists and remove it
if [ -L "$SYMLINK_PATH" ]; then
    if [ ! -w "$INSTALL_DIR" ]; then
        echo "Removing symlink requires root privileges"
        sudo rm -f "$SYMLINK_PATH"
    else
        rm -f "$SYMLINK_PATH"
    fi
    echo "sgdu uninstalled successfully!"
else
    echo "sgdu symlink not found at $SYMLINK_PATH"
fi