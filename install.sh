#!/usr/bin/env bash

# QUAD Installer
ACTION=$1
BIN_DIR="$HOME/.local/bin"
CONF_DIR="$HOME/.config/quad"
REPO_DIR=$(pwd)
BASHRC="$HOME/.bashrc"

# Unique tag to identify QUAD's block in .bashrc
START_TAG="# >>> QUAD INSURANCE LTD >>>"
END_TAG="# <<< QUAD INSURANCE LTD <<<"

check_requirements() {
    if ! command -v podman &> /dev/null; then
        echo -e "${Q_WARN}Warning: 'podman' was not found on this system.${Q_TEXT}"
        echo "You can still install QUAD, but it won't be able to manage containers."
    fi
}

install_deps() {
    if command -v apt >/dev/null 2>&1; then
        echo "Installing runtime dependencies via apt..."
        sudo apt update
        sudo apt install -y podman systemd jq gettext-base util-linux iproute2 git coreutils
    else
        echo "Note: apt not found — ensure podman, jq, gettext-base (envsubst), util-linux (flock/column), git are installed."
    fi
}

install() {

    check_requirements
    install_deps

    # 1. Create directories and link files
    mkdir -p "$BIN_DIR"
    mkdir -p "$CONF_DIR"
    ln -sfn "$REPO_DIR/quad" "$BIN_DIR/quad"
    ln -sfn "$REPO_DIR/quad.conf" "$CONF_DIR/quad.conf"
    chmod +x "$REPO_DIR/quad"
    # quad resolves its own symlink to find $REPO_DIR/lib — no separate lib link needed.

    # 2. Check if ~/.local/bin is already being handled in .bashrc
    # We search for the string "~/.local/bin" or "$HOME/.local/bin" 
    if grep -q "\.local/bin" "$BASHRC"; then
        echo -e "${Q_LINE}You already have ~/.local/bin in your PATH. Good job.${Q_TEXT}"
    else
        {
            echo -e "\n$START_TAG"
            echo 'if [[ ":$PATH:" != *":$HOME/.local/bin:"* ]]; then'
            echo '    if [ -d "$HOME/.local/bin" ]; then'
            echo '        export PATH="$HOME/.local/bin:$PATH"'
            echo '    fi'
            echo 'fi'
            echo "$END_TAG"
        } >> "$BASHRC"
        echo "Added ~/.local/bin to PATH in .bashrc . Don't freakout if u see it there."
    fi

    echo -e "${Q_GOOD}--QUAD LINKed--${Q_TEXT}"
    source $HOME/.bashrc
    quad
}

uninstall() {
    echo "Uninstalling QUAD. Goodbye, cruel world!"
    
    # 1. Remove links
    rm -f "$BIN_DIR/quad"
    rm -f "$CONF_DIR/quad.conf"
    rmdir "$CONF_DIR" 2>/dev/null || true
    
    # 2. Remove from .bashrc
    if grep -q "$START_TAG" "$BASHRC"; then
        echo "Removing PATH binding from .bashrc"
        # delete between tags
        sed -i "/$START_TAG/,/$END_TAG/d" "$BASHRC"
        echo "Note: ~/.local/bin remains in your current session's PATH until you restart the terminal."
    fi

}

case "$ACTION" in
    install) install ;;
    uninstall|remove) uninstall ;;
    *) echo "Usage: ./install.sh [ install | uninstall ]"; exit 1 ;;
esac