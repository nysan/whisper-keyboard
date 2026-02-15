# Keyboard Layout Support

## Overview

The virtual keyboard automatically detects your system's keyboard layout and maps characters correctly. This ensures apostrophes, quotes, and special characters appear correctly regardless of your layout.

## Supported Layouts

- **US** (`us`) - US English (QWERTY)
- **German** (`de`, `at`, `ch`) - German, Austrian, Swiss
- **Nordic** (`se`, `no`, `dk`, `fi`) - Swedish, Norwegian, Danish, Finnish
- **French** (`fr`) - French (AZERTY)
- **UK** (`gb`, `uk`) - British English

## Auto-Detection

The app tries multiple methods to detect your layout:

1. **Environment variable**: `$XKB_DEFAULT_LAYOUT`
2. **setxkbmap** (X11): `setxkbmap -query`
3. **localectl** (systemd): `localectl status`
4. **Fallback**: US layout

Detection happens at startup and is displayed:
```
Keyboard layout: se
```

## Manual Override

If auto-detection fails or you want to use a different layout:

```bash
./whisper-keyboard --keyboard-layout de --language en
```

## Character Mapping

Each layout has different physical key positions for special characters:

### Apostrophe (')
- **US**: Right of semicolon
- **DE/SE**: Backslash key
- **FR**: Number 4 key
- **GB**: Right of semicolon

### Quote (")
- **US**: Shift + apostrophe
- **DE/SE**: Shift + 2
- **FR**: Number 3 key
- **GB**: Shift + 2

### Question Mark (?)
- **US**: Shift + slash
- **DE/SE**: Shift + minus
- **FR**: Shift + comma

## How It Works

1. **Detect layout** at startup
2. **Build character map** for that layout
3. **Map each character** to correct key + shift combination
4. **Send scancodes** (physical key positions) to kernel
5. **System interprets** based on active layout

## Example

Typing "I'm" on Swedish keyboard:

```
Character: '
Layout: se
Mapping: KeyBackslash (no shift)
Result: ' (correct)
```

Without layout detection, it would send US apostrophe key, which produces `ä` on Swedish layout.

## Limitations

- **Accented characters**: Not yet supported (é, ñ, ü, etc.)
- **Compose sequences**: Not implemented
- **Dead keys**: Not handled
- **Layout variants**: Only base layouts supported

For unsupported characters, they are silently skipped.

## Adding New Layouts

To add support for a new layout, edit `getCharMap()` in `main.go`:

```go
case "es":
    // Spanish layout
    charMap['\''] = KeyMap{uinput.KeyMinus, false}
    charMap['?'] = KeyMap{uinput.KeyMinus, true}
    // ... more mappings
```

## Debugging

Check detected layout:
```bash
./whisper-keyboard --dry-run --language en
# Output shows: Keyboard layout: us
```

Test character mapping:
```bash
# Speak: "I'm testing this"
# Should output: Im testing this (or I'm if layout correct)
```

Force specific layout:
```bash
./whisper-keyboard --keyboard-layout us --language en
```
