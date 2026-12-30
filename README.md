<div align="center">

<img src="icon.png" width="128" alt="TinyASR Desktop icon">

# TinyASR Desktop

**Offline push-to-talk dictation for macOS. Hold a key, speak, release — the text is typed for you.**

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
- **Speech languages** include English, Russian and Ukrainian. [Install additional languages](#speech-languages) on demand.
- **CLI** to transcribe audio files, handy for AI agents.
- **Silent updates** from GitHub releases.

The interface follows the system language: Russian or English.

## Speech languages

Open **Language → Manage** in the menu bar panel.

1. Search by name or code, such as `Arabic`, `ar-EG` or `de`. Installed languages appear first.
2. Choose **Install** to download a pack. The panel shows the download size and progress. You can cancel, or choose **Retry** after a failure. Retries start over.
3. Choose **Use** or pick an installed language from the **Language** menu. The selection applies to the next recording and becomes the CLI default.
4. To free space, switch to a different pack and choose **Remove**. Check the list of affected codes before confirming. For example, French and German share one download. The active pack and the built-in English, Russian and Ukrainian pack cannot be removed.

The app verifies each downloaded archive against a pinned SHA-256 digest before unpacking it. Installed packs work offline and live in the `models/` folder inside the [settings directory](#privacy). If a selected pack goes missing, the app falls back to English on startup. An explicit CLI language request never downloads a pack automatically.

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

Recognition is fully local. Installing a language downloads a model from [Hugging Face](https://huggingface.co/TelegramMessenger/TinyASR/tree/main/models). The app checks GitHub for updates at launch and every 6 hours. A new version applies on the next launch.

Settings are stored in `~/Library/Application Support/tinyasr-desktop/`.

## Limitations

- Only text is restored to the clipboard after pasting.
- A record shortcut can use ⌘ ⇧ ⌥ ⌃ fn and F1–F20 only.
- The CLI reads the whole file into memory, so very long recordings need a lot of it.

## Roadmap

- [ ] Detect the spoken language automatically among installed languages, with manual selection available.
- [ ] Import language packs manually on offline computers.
- [ ] CLI for Windows and Linux
- [ ] Desktop app for Windows
- [ ] Desktop app for Linux (X11 first; Wayland restricts global keys and typing into other apps)

Today the app runs on macOS only.

## Build from source

You need Go 1.27+, Rust (`cargo`), `git` and the Xcode Command Line Tools.

```bash
go install github.com/egoist/mygo/cmd/mygo@v1.0.0-beta.18
./engine/build.sh   # builds the engine and downloads the models
mygo build          # build/darwin-arm64/TinyASR Desktop.app
```

To test an actual Arabic pack download and recognition engine startup in a temporary directory, run `TINYASR_TEST_DOWNLOAD=1 go test -run TestOfficialPack .` after building the engine.

Without `-sign` the app is signed ad hoc, and macOS asks for permissions again after each rebuild.
If you publish a fork, change `updates` in `mygo.json` to your own repository and key.

## License

[GPL-3.0](LICENSE) © 2026 Ruslan

<sub>Built with <a href="https://github.com/egoist/mygo">MyGo</a> ·
speech recognition by <a href="https://github.com/dkaraush/tinyasr">TinyASR</a> ·
voice detection by <a href="https://github.com/snakers4/silero-vad">Silero VAD</a> ·
<a href="THIRD_PARTY_LICENSES">third-party licenses</a></sub>
