#!/bin/sh
# Fetch the binary from the release that published this installer.
(
    set -eu
    tag=v0.1.0-alpha.4
    case $(uname -s) in
        Darwin) platform=darwin ;;
        Linux) platform=linux ;;
        *) echo 'Use install.ps1 on Windows.' >&2; exit 1 ;;
    esac
    case $(uname -m) in
        x86_64|amd64) arch=amd64 ;;
        arm64|aarch64) arch=arm64 ;;
        *) echo "Unsupported architecture: $(uname -m)" >&2; exit 1 ;;
    esac
    archive="dotspec_${tag#v}_${platform}_${arch}.tar.gz"
    base="https://github.com/dotspec-md/dotspec/releases/download/$tag"
    bin="$HOME/.dotspec/bin"
    mkdir -p "$bin"
    stage=$(mktemp -d "$bin/.install.XXXXXXXX")
    trap 'rm -rf "$stage"' EXIT
    trap 'exit 1' HUP INT TERM
    cd "$stage"
    for file in checksums.txt "$archive"; do
        if [ -n "${DOTSPEC_RELEASE_DIR:-}" ]; then
            cp "$DOTSPEC_RELEASE_DIR/$file" "$file"
        else
            curl --fail --silent --show-error --location "$base/$file" -o "$file"
        fi
    done
    expected=$(awk -v file="$archive" '$2 == file {print $1}' checksums.txt)
    sha256() {
        if command -v sha256sum >/dev/null; then
            sha256sum "$1"
        else
            shasum -a 256 "$1"
        fi
    }
    digest=$(sha256 "$archive")
    if [ "$expected" != "${digest%% *}" ]; then
        echo "Checksum mismatch for $archive" >&2
        exit 1
    fi
    tar -xzf "$archive" dotspec
    chmod 755 dotspec
    ./dotspec --version
    digest=$(sha256 dotspec)
    printf '%s\n' "${digest%% *}" > receipt
    mv -f dotspec "$bin/dotspec"
    mv -f receipt "$bin/.dotspec.sha256"

    line='export PATH="$HOME/.dotspec/bin:$PATH"'
    user_shell=${SHELL:-sh}
    case ${user_shell##*/} in
        zsh) profile="${ZDOTDIR:-$HOME}/.zshrc" ;;
        bash) if [ "$platform" = darwin ]; then
                  profile="$HOME/.bash_profile"
                  for candidate in .bash_profile .bash_login .profile; do
                      if [ -f "$HOME/$candidate" ]; then profile="$HOME/$candidate"; break; fi
                  done
              else profile="$HOME/.bashrc"; fi ;;
        fish) profile="${XDG_CONFIG_HOME:-$HOME/.config}/fish/conf.d/dotspec.fish"
              mkdir -p "$(dirname "$profile")"
              line='fish_add_path "$HOME/.dotspec/bin"' ;;
        *) profile="$HOME/.profile" ;;
    esac
    if ! grep -Fqx "$line" "$profile" 2>/dev/null; then
        printf '\n%s\n' "$line" >> "$profile"
    fi
    echo "Installed $bin/dotspec"
)
