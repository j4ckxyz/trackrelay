<p align="center">
  <img src="docs/logo.svg" width="96" height="96" alt="TrackRelay logo">
</p>

<h1 align="center">TrackRelay</h1>

<p align="center">
  <b>Share a song from any music app, and everyone can play it in theirs.</b><br>
  A tiny Discord bot that answers every music link with a clean card and links for every platform.
</p>

<p align="center">
  <a href="https://github.com/j4ckxyz/trackrelay/stargazers"><img alt="GitHub stars" src="https://img.shields.io/github/stars/j4ckxyz/trackrelay?style=flat&logo=github&color=f5c542"></a>
  <a href="https://github.com/j4ckxyz/trackrelay/releases/latest"><img alt="Latest release" src="https://img.shields.io/github/v/release/j4ckxyz/trackrelay?color=1db954"></a>
  <a href="https://github.com/j4ckxyz/trackrelay/actions/workflows/build.yml"><img alt="Build" src="https://img.shields.io/github/actions/workflow/status/j4ckxyz/trackrelay/build.yml?branch=main"></a>
  <a href="https://github.com/j4ckxyz/trackrelay/releases/latest"><img alt="Downloads" src="https://img.shields.io/github/downloads/j4ckxyz/trackrelay/total?color=5865f2"></a>
  <img alt="Go" src="https://img.shields.io/github/go-mod/go-version/j4ckxyz/trackrelay?logo=go&logoColor=white">
  <img alt="Runs on Raspberry Pi" src="https://img.shields.io/badge/runs%20on-Raspberry%20Pi-c51a4a?logo=raspberrypi&logoColor=white">
</p>

<p align="center">
  <img src="docs/screenshots/card-spotify.png" width="640" alt="TrackRelay replying to a Spotify link with a card showing Blinding Lights by The Weeknd, cover art, and buttons for All platforms, Spotify, Apple Music and Deezer">
</p>

## Features

- **Works with whatever people use.** Spotify, Apple Music, YouTube Music, TIDAL, Deezer, SoundCloud and Amazon Music links are detected automatically. Nobody has to type a command.
- **A card that looks the part.** Cover art, title, artist, length or track count, and release year. The accent colour matches the service the link came from.
- **One tap to your own app.** **All platforms** opens [song.link](https://song.link), and the other buttons go straight to each service.
- **Backup lookups.** If song.link has nothing, TrackRelay searches Apple Music, Deezer and ListenBrainz itself, matching on title, artist and duration. It never needs an API key.
- **Links-only mode** if you'd rather skip the card (`CARD_MODE=false`).
- **Built to stay on.** It's a single ~7 MB binary with no database and no open ports, and it uses about 15 MB of RAM. Replies usually land within a few seconds, and links it has already seen come back instantly.

## Quick start

### 1. Create the bot in Discord (about 2 minutes)

1. Open the [Discord Developer Portal](https://discord.com/developers/applications) and click **New Application**. Give it a name. You can upload [`docs/avatar.png`](docs/avatar.png) as its icon if you like.
2. Go to **Bot** and turn on **Message Content Intent**. Leave the other privileged intents off, then click **Save Changes**.
3. While you're on **Bot**, click **Reset Token** and copy the token. Keep it secret, because anyone with it can control your bot.
4. Copy the **Application ID** from **General Information**. Put it in this link to invite the bot to your server:

   ```text
   https://discord.com/oauth2/authorize?client_id=YOUR_APPLICATION_ID&scope=bot&permissions=274877991936
   ```

   That asks for only *View Channels*, *Send Messages*, *Send Messages in Threads*, *Embed Links* and *Read Message History*. Use Discord's channel permissions to limit where the bot can reply.

### 2. Install it (Raspberry Pi or any Linux machine)

```sh
curl -fsSL https://raw.githubusercontent.com/j4ckxyz/trackrelay/main/install.sh | sh
```

The installer:

- picks the right build for your CPU (64-bit Pi, 32-bit Pi or x86-64)
- checks the download's checksum
- installs it to `~/trackrelay`
- asks for your bot token, without showing it
- offers to start the bot now and on every boot

You don't need Go, Docker or root. To update, run the same command again.

### 3. Share a song

Paste any track or album link into a channel the bot can see. The card arrives as a reply that doesn't ping you.

## Screenshots

These cards were rendered from the bot's real output for each link.

| Album from Apple Music | Light theme |
| :---: | :---: |
| <img src="docs/screenshots/card-album.png" alt="Album card for Random Access Memories by Daft Punk with buttons for All platforms, Apple Music, Deezer and TIDAL"> | <img src="docs/screenshots/card-light.png" alt="Light-theme card for Harder, Better, Faster, Stronger by Daft Punk from a Deezer link"> |

**Links-only mode** (`CARD_MODE=false`) sends just the universal link, with Discord's preview turned off:

<img src="docs/screenshots/links-only.png" width="640" alt="TrackRelay replying with a single song.link URL and no card">

## Configuration

Settings live in `~/trackrelay/.env`, and environment variables override them.

| Variable | Default | What it does |
| --- | --- | --- |
| `DISCORD_TOKEN` | *(required)* | Your bot token from the Developer Portal, without a `Bot ` prefix. |
| `CARD_MODE` | `true` | `true` sends the card with buttons. `false` sends plain links only. |

Restart the bot after editing: `systemctl --user restart trackrelay`.

## Running and managing it

If you let the installer set up auto-start, TrackRelay runs as a systemd user service:

| Task | Command |
| --- | --- |
| Follow the logs | `journalctl --user -u trackrelay -f` |
| Restart (after changing `.env`) | `systemctl --user restart trackrelay` |
| Stop / start | `systemctl --user stop trackrelay` / `systemctl --user start trackrelay` |
| Turn off auto-start | `systemctl --user disable --now trackrelay` |
| Update | Re-run the install command |
| Uninstall | `systemctl --user disable --now trackrelay; rm -rf ~/trackrelay ~/.config/systemd/user/trackrelay.service` |

`Ready as TrackRelay` in the log means it's connected.

### Other ways to run it

<details>
<summary><b>Docker Compose</b></summary>

```sh
git clone https://github.com/j4ckxyz/trackrelay.git && cd trackrelay
cp .env.example .env && chmod 600 .env
nano .env                      # paste your token
docker compose up -d --build
docker compose logs -f
```

The container is built `FROM scratch` and runs as a non-root user with a read-only filesystem, no capabilities, automatic restarts and rotated logs. Run only one copy per token.

</details>

<details>
<summary><b>Manual download</b></summary>

Download the archive for your machine from the [latest release](https://github.com/j4ckxyz/trackrelay/releases/latest). Run `uname -m` to check which one you need:

| `uname -m` | Archive |
| --- | --- |
| `aarch64` (Pi 3/4/5 with 64-bit OS) | `trackrelay-linux-arm64.tar.gz` |
| `armv7l` (32-bit Raspberry Pi OS) | `trackrelay-linux-armv7.tar.gz` |
| `x86_64` | `trackrelay-linux-amd64.tar.gz` |

```sh
mkdir -p ~/trackrelay && tar -xzf trackrelay-linux-*.tar.gz -C ~/trackrelay
cd ~/trackrelay && cp .env.example .env && chmod 600 .env && nano .env
./trackrelay
```

To start it on boot, set up the systemd service:

```sh
mkdir -p ~/.config/systemd/user && cp trackrelay.service ~/.config/systemd/user/
systemctl --user daemon-reload && systemctl --user enable --now trackrelay
sudo loginctl enable-linger "$USER"   # keep running after you log out
```

</details>

<details>
<summary><b>Build from source</b></summary>

You need Go 1.26 or newer. Go fetches the pinned toolchain automatically.

```sh
git clone https://github.com/j4ckxyz/trackrelay.git && cd trackrelay
CGO_ENABLED=0 go build -trimpath -ldflags='-s -w' -o trackrelay .
# Cross-compile for a 64-bit Pi:
CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -trimpath -ldflags='-s -w' -o trackrelay .
```

</details>

## Try it without Discord

`-preview` looks up a link and prints the exact message the bot would send. It doesn't need a token and never connects to Discord.

```sh
./trackrelay -preview 'https://open.spotify.com/track/0VjIjW4GlUZAMYd2vXMi3b'
CARD_MODE=false ./trackrelay -preview 'https://music.apple.com/us/album/blinding-lights/1499378108?i=1499378607'
```

## Supported links

| Service | Tracks | Albums | Notes |
| --- | :---: | :---: | --- |
| Spotify | ✅ | ✅ | Includes `spotify.link` short links |
| Apple Music | ✅ | ✅ | Includes `?i=` song links inside albums |
| YouTube Music | ✅ | | Regular YouTube links work when they're music |
| Deezer | ✅ | ✅ | Includes `link.deezer.com` short links |
| TIDAL | ✅ | ✅ | |
| SoundCloud | ✅ | | Public tracks only |
| Amazon Music | ✅ | ✅ | Selected track and album URLs |

Playlists, artist pages, private tracks and pages that need a sign-in are skipped. If a link can't be identified, the bot stays quiet instead of posting an error.

## How it works

1. A message arrives over Discord's Gateway websocket. The bot doesn't poll, so replies are immediate. Messages from bots and webhooks are ignored, and the bot handles up to 3 links per message.
2. The link is resolved through song.link's public share page.
3. If song.link has no matches, the bot reads the source's own metadata and searches Apple Music, Deezer and ListenBrainz/Spotify itself. It compares title, artist and duration (when known) before accepting a match. When it can't find a direct link, it adds clearly labeled **Search** links instead of guessing.
4. Results are cached in memory for 6 hours, and identical lookups that happen at the same time share one request. A bounded worker pool (4 workers, 32-job queue, 8-second budget) keeps a small Pi responsive even if a link gets spammed.

TrackRelay keeps no message history and sends only the music URL and track metadata to the music services.

## Troubleshooting

<details>
<summary><b>Disconnected with code <code>4014</code></b></summary>

**Message Content Intent** is off. Turn it on under **Bot** in the Developer Portal, then restart.

</details>

<details>
<summary><b><code>Missing Permissions</code> or no reply in one channel</b></summary>

Check that channel's (or thread's) permission overrides. The bot needs View Channel, Send Messages, Embed Links and Read Message History there.

</details>

<details>
<summary><b>The bot doesn't reply to a particular link</b></summary>

Run `./trackrelay -preview '<link>'` with the full share URL to see what happens. Catalogs differ by region, and some services change their public pages from time to time.

</details>

<details>
<summary><b>Buttons open the browser instead of the app</b></summary>

The buttons are normal HTTPS links. Whether they open the app depends on Discord, the device and the app's link settings. On Android, for example, check **Open by default** in the music app's settings.

</details>

## Star history

<a href="https://star-history.com/#j4ckxyz/trackrelay&Date">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="https://api.star-history.com/svg?repos=j4ckxyz/trackrelay&type=Date&theme=dark">
    <img alt="Star history chart" src="https://api.star-history.com/svg?repos=j4ckxyz/trackrelay&type=Date">
  </picture>
</a>

If TrackRelay is useful in your server, a ⭐ helps other people find it.
