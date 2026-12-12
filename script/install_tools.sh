#!/usr/bin/env bash
#
# Install commonly used CLI tools:
#   - arduino-cli
#   - gemini-cli (@google/gemini-cli)
#   - neon-cli (neonctl)
#   - GitHub CLI (gh)
#
# Usage:
#   chmod +x install_tools.sh
#   ./install_tools.sh

set -euo pipefail

# ---------- helpers ----------
if [ "$(id -u)" -eq 0 ]; then
    SUDO=""
else
    if command -v sudo >/dev/null 2>&1; then
        SUDO="sudo"
    else
        echo "Error: this script needs root privileges, but 'sudo' is not available."
        exit 1
    fi
fi

log() { printf '\n\033[1;34m==> %s\033[0m\n' "$*"; }
ok()  { printf '\033[1;32m✔ %s\033[0m\n' "$*"; }
warn(){ printf '\033[1;33m! %s\033[0m\n' "$*"; }

# ---------- arduino-cli ----------
install_arduino_cli() {
    log "Installing arduino-cli"
    if command -v arduino-cli >/dev/null 2>&1; then
        warn "arduino-cli already installed: $(arduino-cli version 2>/dev/null | head -1)"
        return 0
    fi
    mkdir -p "$HOME/.local/bin"
    BINDIR="$HOME/.local/bin" curl -fsSL https://raw.githubusercontent.com/arduino/arduino-cli/master/install.sh | sh
    # Make sure ~/.local/bin is on PATH for the current session
    export PATH="$HOME/.local/bin:$PATH"
    if command -v arduino-cli >/dev/null 2>&1; then
        ok "arduino-cli installed: $(arduino-cli version | head -1)"
    else
        warn "arduino-cli installed, but not on PATH. Add ~/.local/bin to your PATH."
    fi
}

# ---------- gemini-cli ----------
install_gemini_cli() {
    log "Installing gemini-cli (@google/gemini-cli)"
    if command -v gemini >/dev/null 2>&1; then
        warn "gemini already installed: $(gemini --version 2>/dev/null || true)"
        return 0
    fi
    $SUDO npm install -g @google/gemini-cli
    ok "gemini-cli installed"
}

# ---------- neon-cli ----------
install_neon_cli() {
    log "Installing neon-cli (neonctl)"
    if command -v neon >/dev/null 2>&1; then
        warn "neon already installed: $(neon --version 2>/dev/null || true)"
        return 0
    fi
    $SUDO npm install -g neonctl
    ok "neon-cli installed"
}

# ---------- GitHub CLI ----------
install_github_cli() {
    log "Installing GitHub CLI (gh)"
    if command -v gh >/dev/null 2>&1; then
        warn "gh already installed: $(gh --version | head -1)"
        return 0
    fi

    # Debian/Ubuntu official repository
    $SUDO apt-get update
    $SUDO apt-get install -y wget

    $SUDO mkdir -p -m 755 /etc/apt/keyrings
    wget -qO- https://cli.github.com/packages/githubcli-archive-keyring.gpg \
        | $SUDO tee /etc/apt/keyrings/githubcli-archive-keyring.gpg >/dev/null
    $SUDO chmod go+r /etc/apt/keyrings/githubcli-archive-keyring.gpg

    echo "deb [arch=$(dpkg --print-architecture) signed-by=/etc/apt/keyrings/githubcli-archive-keyring.gpg] https://cli.github.com/packages stable main" \
        | $SUDO tee /etc/apt/sources.list.d/github-cli.list >/dev/null

    $SUDO apt-get update
    $SUDO apt-get install -y gh
    ok "GitHub CLI installed: $(gh --version | head -1)"
}

# ---------- main ----------
log "Starting installation of CLI tools"
install_arduino_cli
install_gemini_cli
install_neon_cli
install_github_cli

log "Done. Verify with:"
echo "  arduino-cli version"
echo "  gemini --version"
echo "  neon --version"
echo "  gh --version"
