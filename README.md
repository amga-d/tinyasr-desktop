<div align="center">

<img src="icon.png" width="128" alt="TinyASR Desktop icon">

# TinyASR Desktop

**Offline push-to-talk dictation for macOS and Linux. Hold a key, speak, release — the text is typed for you.**

[![Release](https://img.shields.io/github/v/release/rmay1er/tinyasr-desktop?color=0A84FF)](https://github.com/rmay1er/tinyasr-desktop/releases/latest)
![macOS 13+](https://img.shields.io/badge/macOS-13%2B-000000?logo=apple)
![Apple Silicon](https://img.shields.io/badge/Apple%20Silicon-only-555555)
![Go](https://img.shields.io/badge/Go-1.27-00ADD8?logo=go&logoColor=white)
[![License: GPL v3](https://img.shields.io/badge/License-GPLv3-blue)](LICENSE)

**English** · [Русский](README.ru.md) · [Українська](README.uk.md)

<img src="docs/hero.jpg" width="100%" alt="TinyASR Desktop on a MacBook">

</div>

An unofficial desktop app for [TinyASR](https://github.com/dkaraush/tinyasr).
Speech is recognized on your Mac: audio never leaves it, no account needed.

<p align="center"><img src="docs/demo.gif" width="736" alt="Dictating into TextEdit with TinyASR Desktop"></p>

## Features

- **Push-to-talk** from any app. Default key: right ⌘, any modifier combination can be assigned.
- **Three modes:** insert after release · live preview while you speak · type word by word.
- **Languages:** Russian, English, Ukrainian.
- **CLI** to transcribe audio files, handy for AI agents.
- **Silent updates** from GitHub releases.

The interface follows the system language: Russian or English.

## Quick install

macOS 13 or later on Apple Silicon. One command in Terminal:

```bash
curl -fsSL https://github.com/rmay1er/tinyasr-desktop/releases/latest/download/install.sh | sh
```

Then allow **Microphone** and **Accessibility** when the app asks.

## Manual install

The app is not notarized by Apple, so macOS blocks files downloaded with a browser
("Apple could not verify…"). Remove the quarantine flag before opening them.

1. Download the `.dmg` from [Releases](https://github.com/rmay1er/tinyasr-desktop/releases/latest), then run:

   ```bash
   xattr -d com.apple.quarantine ~/Downloads/tinyasr-desktop-*.dmg
   ```

2. Open the `.dmg` and drag the app into **Applications**.
3. If macOS still blocks the app, run:

   ```bash
   xattr -dr com.apple.quarantine "/Applications/TinyASR Desktop.app"
   ```

4. Open the app and allow **Microphone** and **Accessibility** (used to watch the record key and to paste).

The app lives in the menu bar. Click its icon to choose the mode, language and keys.

<sub>Uninstall (settings are kept): <code>curl -fsSL https://github.com/rmay1er/tinyasr-desktop/releases/latest/download/install.sh &#124; sh -s -- --uninstall</code></sub>

## CLI

On launch the app creates a `tinyasr` command:

```bash
tinyasr transcribe voice.m4a
tinyasr transcribe interview.mp3 --lang en --json
cat note.wav | tinyasr transcribe -
```

It works without the app running and without a network, so agents such as
Claude Code or Codex can call it. See `tinyasr transcribe --help` for formats and exit codes.

The link goes to the first directory writable without a password: `/opt/homebrew/bin`,
`/usr/local/bin`, otherwise `~/.local/bin` (add it to `PATH` if needed).
An existing `tinyasr` of another program is never overwritten.

## Privacy

Recognition is fully local. The only network requests are update checks to GitHub:
at launch and every 6 hours. A new version applies on the next launch.

Settings are stored in `~/Library/Application Support/tinyasr-desktop/`.

## Limitations

- Only text is restored to the clipboard after pasting.
- A record shortcut can use ⌘ ⇧ ⌥ ⌃ fn and F1–F20 only.
- The CLI reads the whole file into memory, so very long recordings need a lot of it.

## Linux

For GNOME 48+ on Wayland. KDE Plasma 6 has the same system interfaces but is not tested yet.
There is no Linux release yet: [build it from source](#build-from-source), then install it without root:

```bash
sh build/linux-amd64/install.sh
```

On the first run the system asks two questions:

1. **Remote Desktop:** turn on "Allow Remote Interaction" and press **Share**. This lets the app press the paste keys.
2. **Keyboard shortcuts:** press **Add**, or choose other keys first. The default is Super+Alt+Space.

GNOME lets only extensions react to one click in the top bar and blur what is behind a window.
To open the panel that way, run this, then log out and back in:

```bash
tinyasr gnome-extension install
```

What differs from macOS:

- In "By word" mode, tap the keys to start and tap them again to stop: Wayland would mix the text with keys you hold.
  A single key without modifiers, such as F9, can be held as on macOS. Do not move the cursor while the text appears.
- The wave shows at the bottom of the screen, as apps cannot see where the text cursor is.
- Terminals get Ctrl+Shift+V, other apps Ctrl+V. If your terminal is not recognized, set **Paste with** in the panel.
- The CLI needs `ffmpeg`. Settings are stored in `~/.config/tinyasr-desktop/`.

## Roadmap

- [ ] CLI for Windows
- [ ] Desktop app for Windows
- [ ] Linux: releases, KDE Plasma, X11

## Build from source

You need Go 1.27+, Rust (`cargo`), `git` and the Xcode Command Line Tools.

```bash
go install github.com/egoist/mygo/cmd/mygo@v1.0.0-beta.18
./engine/build.sh   # builds the engine and downloads the models
mygo build          # build/darwin-arm64/TinyASR Desktop.app
```

On Linux you need Go, Rust, `git` and a C compiler; the result is in `build/linux-amd64/`.
Tests: `go test ./...`, and `./e2e/run.sh` for the whole app in a separate headless GNOME session.

Without `-sign` the app is signed ad hoc, and macOS asks for permissions again after each rebuild.
If you publish a fork, change `updates` in `mygo.json` to your own repository and key.

## License

[GPL-3.0](LICENSE) © 2026 Ruslan

<sub>Built with <a href="https://github.com/egoist/mygo">MyGo</a> ·
speech recognition by <a href="https://github.com/dkaraush/tinyasr">TinyASR</a> ·
voice detection by <a href="https://github.com/snakers4/silero-vad">Silero VAD</a> ·
<a href="THIRD_PARTY_LICENSES">third-party licenses</a></sub>
