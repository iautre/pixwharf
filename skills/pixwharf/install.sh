#!/usr/bin/env bash
# Install the pixwharf skill into the local WorkBuddy skill directory.
#
# From a clone:
#   bash skills/pixwharf/install.sh
#
# Straight from the internet (one command):
#   curl -fsSL https://raw.githubusercontent.com/iautre/pixwharf/main/skills/pixwharf/install.sh | bash
#
# Override the destination with PIXWHARF_SKILL_DIR, or the download base with
# PIXWHARF_SKILL_RAW (useful for forks or the cnb.cool mirror).

set -euo pipefail

SKILL_NAME="pixwharf"
TARGET="${PIXWHARF_SKILL_DIR:-$HOME/.workbuddy/skills/$SKILL_NAME}"
RAW_BASE="${PIXWHARF_SKILL_RAW:-https://raw.githubusercontent.com/iautre/pixwharf/main/skills/pixwharf}"
FILES=("SKILL.md" "references/mcp-tools.md" "references/api-and-config.md")

say() { printf '%s\n' "$*"; }
fail() { printf 'error: %s\n' "$*" >&2; exit 1; }

# Locate the directory this script lives in. When the script is piped into bash
# there is no real file, so this stays empty and we fall back to downloading.
SRC_DIR=""
if [[ -n "${BASH_SOURCE[0]:-}" && -f "${BASH_SOURCE[0]}" ]]; then
  SRC_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
fi

downloader=""
if [[ -z "$SRC_DIR" || ! -f "$SRC_DIR/SKILL.md" ]]; then
  if command -v curl >/dev/null 2>&1; then
    downloader="curl"
  elif command -v wget >/dev/null 2>&1; then
    downloader="wget"
  else
    fail "need curl or wget to install remotely; alternatively clone the repo and run bash skills/pixwharf/install.sh"
  fi
fi

# Back up an existing install instead of silently overwriting it.
if [[ -d "$TARGET" ]]; then
  backup="$TARGET.bak.$(date +%Y%m%d%H%M%S)"
  mv "$TARGET" "$backup"
  say "existing skill moved to $backup"
fi

mkdir -p "$TARGET/references"

if [[ -n "$downloader" ]]; then
  say "downloading from $RAW_BASE"
  for file in "${FILES[@]}"; do
    url="$RAW_BASE/$file"
    dest="$TARGET/$file"
    mkdir -p "$(dirname "$dest")"
    if [[ "$downloader" == "curl" ]]; then
      curl -fsSL "$url" -o "$dest" || fail "failed to download $url"
    else
      wget -qO "$dest" "$url" || fail "failed to download $url"
    fi
  done
else
  say "installing from $SRC_DIR"
  for file in "${FILES[@]}"; do
    [[ -f "$SRC_DIR/$file" ]] || fail "missing source file $SRC_DIR/$file"
    mkdir -p "$(dirname "$TARGET/$file")"
    cp "$SRC_DIR/$file" "$TARGET/$file"
  done
fi

# Sanity check: the skill is useless without these.
[[ -f "$TARGET/SKILL.md" ]] || fail "SKILL.md missing after install"
grep -q '^name: pixwharf' "$TARGET/SKILL.md" || fail "SKILL.md frontmatter looks wrong"
for file in "${FILES[@]}"; do
  [[ -s "$TARGET/$file" ]] || fail "$file is empty after install"
done

say ""
say "pixwharf skill installed:"
say "  $TARGET"
say ""
say "Next: restart WorkBuddy so the skill list reloads, then check Settings > Skills > Installed."
