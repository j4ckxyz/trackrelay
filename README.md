# TrackRelay

Drop a music link into a Discord channel or DM. TrackRelay replies without pinging you. The card shows cover art, title, artist, and available release details. **All platforms** opens song.link (album.link for albums). The other buttons are direct links to the services; any **Search** links are explicitly labeled, not guesses at a recording.

## 1. Set up Discord

1. Create an application at [Discord Developer Portal](https://discord.com/developers/applications). Name it and choose its icon.
2. Under **Bot → Privileged Gateway Intents**, enable **Message Content Intent** and save. Leave the other privileged intents off.
3. On **Installation**, set up **Guild Install** with the `bot` scope. Grant **View Channels**, **Send Messages**, **Embed Links**, and **Read Message History** (for replies). Add **Send Messages in Threads** if wanted. No administrator, manage-messages or slash-command permissions are needed.
4. Open the install link and add the bot to your server. Restrict channel access with Discord permissions to limit where it runs.
5. Under **Bot**, generate or reset the **bot token**. This is not the application ID, public key, or client secret. Keep it private. Put it only in your local `.env` file or environment.

## 2. Choose one way to run

### Raspberry Pi or Linux binary

Run `uname -m`. Use the `arm64` archive on `aarch64`, `armv7` on `armv7l`, or `amd64` on `x86_64`. Extract the matching archive into `~/trackrelay`. The binary needs system CA certificates, but no Go installation, database, or open ports.

```sh
cd ~/trackrelay
cp .env.example .env
chmod 600 .env
nano .env
./trackrelay
```

Paste the token after `DISCORD_TOKEN=` with no `Bot ` prefix. Set `CARD_MODE=false` for links only. A successful connection prints `Ready as …`. Share a track in a visible channel. Stop with Ctrl+C before enabling automatic startup.

**Keep running after logout and reboot** (systemd, from `~/trackrelay`):

```sh
mkdir -p ~/.config/systemd/user
cp trackrelay.service ~/.config/systemd/user/
systemctl --user daemon-reload
systemctl --user enable --now trackrelay
sudo loginctl enable-linger "$USER"
journalctl --user -u trackrelay -f
```

After editing `.env`, run `systemctl --user restart trackrelay`. To stop automatic startup, run `systemctl --user disable --now trackrelay`.

### Docker Compose (from source)

```sh
cp .env.example .env
chmod 600 .env
nano .env
docker compose up -d --build
docker compose logs -f
```

Use `docker compose up -d` to apply configuration changes, or `docker compose down` to stop. The container runs as a non-root user with automatic restart and rotated logs. Do not run multiple instances for the same token.

### Go (from source)

Use Go 1.27.5 or a compatible toolchain with automatic download enabled. Build with `CGO_ENABLED=0 go build -trimpath -ldflags='-s -w' -o trackrelay .`, then follow the binary instructions. For a 64-bit Pi cross-build, prefix the build command with `GOOS=linux GOARCH=arm64`.

## Try it without Discord

These commands fetch real public music data and print Discord message JSON. They don't log into Discord or send a message. From source, use `go run .` instead of `./trackrelay`.

```sh
./trackrelay -preview 'https://open.spotify.com/track/0VjIjW4GlUZAMYd2vXMi3b'
CARD_MODE=false ./trackrelay -preview 'https://music.apple.com/us/album/blinding-lights/1499378108?i=1499378607'
```

## Behavior and limits

- Handles public Spotify, Apple Music, Deezer, TIDAL and selected Amazon Music track/album URLs, YouTube Music videos and public SoundCloud tracks. Regular YouTube links need a cross-service match or a Music category. Some short links work when they redirect directly to supported URLs. Playlists, artist pages, private tracks and links requiring JavaScript or sign-in are not supported.
- Listens for new messages through Discord's Gateway, not polling. Ignores bots and webhooks. Processes up to three distinct URLs per message. Four workers, a 32-job queue, an eight-second resolution budget and a 512-entry memory cache keep work bounded. New jobs can be dropped during sustained overload. Repeat lookups share in-flight work and successful universal results are cached for six hours.
- The old public song.link JSON endpoint rejected unauthenticated access in testing. TrackRelay reads the public share page instead. If the page has no usable matches, it tries the source's metadata and independent Apple, Deezer or ListenBrainz/Spotify lookups as applicable. Candidate tracks are compared by title, artist and duration when available. Versions and availability can differ by region. If the track can't be identified at all, the bot stays quiet. No additional music API keys are required.
- `CARD_MODE=false` returns only the universal URL when available, otherwise alternative direct and search URLs. It suppresses previews **on the bot's reply only**. It never edits or deletes the user's original post. Restart after changing the setting. Environment variables take precedence over `.env`.
- Buttons use normal HTTPS app links. Whether they launch a native app or a web browser is controlled by Discord, the device, and the installed app's link settings. The bot cannot force a specific app to open.
- Only supported URLs, public track identifiers and music metadata go to the relevant music services. The bot doesn't store message history on disk. Public pages and catalog availability can change. For a failed lookup, try `-preview` with a full share URL. If Discord disconnects with code `4014`, check Message Content Intent. If you see `Missing Permissions`, check channel and thread overrides.
