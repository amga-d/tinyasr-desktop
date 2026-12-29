# voice-tray

Приложение в строке меню macOS: держишь клавишу (по умолчанию правый ⌘) — идёт запись,
отпустил — текст вставляется в активное поле. Распознавание локальное (TinyASR).

## Сборка

```bash
./engine/build.sh                          # нужны git, cargo, cc
mygo build -sign "Apple Development"       # build/darwin-arm64/Voice Tray.app
```

`mygo`: `go install github.com/egoist/mygo/cmd/mygo@v1.0.0-beta.18`.
Без `-sign` подпись ad hoc, и macOS спрашивает разрешения заново после каждой сборки.

## Разрешения

Микрофон и Accessibility (перехват клавиши и ⌘V).

## Данные

`~/Library/Application Support/voice-tray/`: `config.json`, `tasr-bin`, `models/`.

## Ограничения

- Из буфера обмена восстанавливается только текст.
- Сочетание для записи составляется только из ⌘ ⇧ ⌥ ⌃ fn и F1–F20.
