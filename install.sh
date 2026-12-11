#!/bin/sh
# TrackRelay installer / updater for Linux (Raspberry Pi OS, Debian, Ubuntu, ...).
#   curl -fsSL https://raw.githubusercontent.com/j4ckxyz/trackrelay/main/install.sh | sh
# Re-run the same command to update. Set TRACKRELAY_DIR to install somewhere other than ~/trackrelay.
set -eu

REPO="j4ckxyz/trackrelay"
DIR="${TRACKRELAY_DIR:-$HOME/trackrelay}"
BASE="https://github.com/$REPO/releases/latest/download"

has_tty() { (: </dev/tty) 2>/dev/null; }
say() { printf '\033[1;36m==>\033[0m %s\n' "$*"; }
die() { printf '\033[1;31merror:\033[0m %s\n' "$*" >&2; exit 1; }
ask() { # ask "question" default -> answer (reads from the terminal, even when piped into sh)
	if has_tty; then printf '%s ' "$1" >/dev/tty; read -r reply </dev/tty || reply=""; else reply=""; fi
	[ -n "$reply" ] && printf '%s' "$reply" || printf '%s' "$2"
}

[ "$(uname -s)" = Linux ] || die "This installer is for Linux. See the README for Docker or building from source."
case "$(uname -m)" in
	aarch64 | arm64) arch=arm64 ;;
	armv7l | armv7*) arch=armv7 ;;
	x86_64 | amd64) arch=amd64 ;;
	*) die "No prebuilt binary for $(uname -m). See the README to build from source." ;;
esac

if command -v curl >/dev/null 2>&1; then fetch() { curl -fsSL "$1" -o "$2"; }
elif command -v wget >/dev/null 2>&1; then fetch() { wget -qO "$2" "$1"; }
else die "Install curl or wget first."; fi

tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT INT TERM
archive="trackrelay-linux-$arch.tar.gz"

say "Downloading $archive"
fetch "$BASE/$archive" "$tmp/$archive" || die "Download failed. Check your connection, or that a release exists."
if fetch "$BASE/SHA256SUMS" "$tmp/SHA256SUMS" && command -v sha256sum >/dev/null 2>&1; then
	(cd "$tmp" && grep " $archive\$" SHA256SUMS | sha256sum -c - >/dev/null) || die "Checksum mismatch; not installing."
	say "Checksum verified"
fi

mkdir -p "$DIR"
tar -xzf "$tmp/$archive" -C "$tmp"
install -m 755 "$tmp/trackrelay" "$DIR/trackrelay"
for file in .env.example README.md trackrelay.service; do cp "$tmp/$file" "$DIR/$file"; done
say "Installed to $DIR"

if [ ! -f "$DIR/.env" ]; then
	(umask 077 && cp "$DIR/.env.example" "$DIR/.env")
	if has_tty; then
		stty -echo </dev/tty 2>/dev/null || true
		printf 'Paste your Discord bot token (input hidden, Enter to skip): ' >/dev/tty
		read -r token </dev/tty || token=""
		stty echo </dev/tty 2>/dev/null || true
		printf '\n' >/dev/tty
		token=$(printf '%s' "$token" | sed 's/^Bot //; s/[[:space:]]//g')
		if [ -n "$token" ]; then
			printf 'DISCORD_TOKEN=%s\nCARD_MODE=true\n' "$token" >"$DIR/.env"
			say "Saved token to $DIR/.env"
		fi
	fi
fi
has_token=no
grep -Eq '^DISCORD_TOKEN=.+' "$DIR/.env" && has_token=yes

if command -v systemctl >/dev/null 2>&1 && systemctl --user show-environment >/dev/null 2>&1; then
	unit="$HOME/.config/systemd/user/trackrelay.service"
	if [ -f "$unit" ]; then
		sed "s|%h/trackrelay|$DIR|g" "$DIR/trackrelay.service" >"$unit"
		systemctl --user daemon-reload
		systemctl --user restart trackrelay
		say "Updated and restarted the trackrelay service"
	elif [ "$has_token" = no ]; then
		say "Re-run this installer after adding your token to set up auto-start."
	else
		case $(ask "Start TrackRelay now and on every boot? [Y/n]" y) in
		[Nn]*) ;;
		*)
			mkdir -p "$(dirname "$unit")"
			sed "s|%h/trackrelay|$DIR|g" "$DIR/trackrelay.service" >"$unit"
			systemctl --user daemon-reload
			systemctl --user enable --now trackrelay
			loginctl enable-linger "$(id -un)" 2>/dev/null || sudo loginctl enable-linger "$(id -un)" ||
				say "Could not enable lingering; the bot will stop when you log out."
			say "Running! Follow the logs with: journalctl --user -u trackrelay -f"
			;;
		esac
	fi
fi

[ "$has_token" = yes ] || say "Next: put your bot token in $DIR/.env (nano $DIR/.env)"
say "Done. Run 'cd $DIR && ./trackrelay' to start it in the foreground."
