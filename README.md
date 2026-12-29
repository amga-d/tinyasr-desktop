# TinyASR Desktop

Приложение в строке меню macOS: держишь клавишу (по умолчанию правый ⌘) — идёт запись,
отпустил — текст вставляется в активное поле. Есть и CLI: расшифровка аудиофайлов из
терминала, в том числе для AI-агентов. Распознавание локальное (TinyASR).

## Сборка

```bash
./engine/build.sh                          # движок и модели в resources/; нужны git, cargo, cc
mygo build -sign "Apple Development"       # build/darwin-arm64/TinyASR Desktop.app
```

`mygo`: `go install github.com/egoist/mygo/cmd/mygo@v1.0.0-beta.18`.
Без `-sign` подпись ad hoc, и macOS спрашивает разрешения заново после каждой сборки.

## CLI

Тот же бинарник приложения с аргументами расшифровывает аудиофайлы. Запущенный трей
и сеть не нужны, поэтому команду может вызывать AI-агент (Claude Code, Codex и другие).

При запуске приложение само создаёт команду `tinyasr` — ссылку на свой бинарник:

```bash
tinyasr --help
tinyasr transcribe --help
tinyasr transcribe voice.m4a --lang ru --json
```

Все параметры, форматы и коды выхода — в `--help`.

Ссылка кладётся в первую папку, куда можно писать без пароля: `/opt/homebrew/bin`,
`/usr/local/bin`, иначе `~/.local/bin` (её может не быть в `PATH` — тогда добавь).
Чужой `tinyasr` не перезаписывается. После удаления приложения ссылку можно удалить.

## Разрешения

Микрофон и Accessibility (перехват клавиши и ⌘V).

## Данные

`~/Library/Application Support/tinyasr-desktop/`: `config.json` и звуки.
Движок и модели лежат внутри приложения.

## Ограничения

- Из буфера обмена восстанавливается только текст.
- Сочетание для записи составляется только из ⌘ ⇧ ⌥ ⌃ fn и F1–F20.

## Лицензия

© 2026 Ruslan. [GNU GPL версии 3](LICENSE): свой вариант можно делать и распространять,
но только с открытыми исходниками под той же лицензией.

Использует [TinyASR](https://github.com/dkaraush/tinyasr) (Apache 2.0),
[Silero VAD](https://github.com/snakers4/silero-vad) (MIT) и
[MyGo](https://github.com/egoist/mygo) (MIT). Все тексты — в
[THIRD_PARTY_LICENSES](THIRD_PARTY_LICENSES).
