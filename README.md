# Whisper Keyboard (Go)

Voice-activated speech-to-text keyboard written in Go with GPU support.

## Features

- VOX activation with auto-calibration
- GPU acceleration via CUDA
- Direct kernel input injection via uinput
- **Automatic keyboard layout detection** (US, DE, SE, FR, GB, etc.)
- Single binary distribution
- Low memory footprint

## Requirements

- Go 1.21+
- CUDA toolkit (for GPU support)
- PortAudio development package
- GTK3 and AppIndicator (for system tray)
- Write access to `/dev/uinput`

## Building

```bash
# Install system dependencies
sudo apt install portaudio19-dev libgtk-3-dev libayatana-appindicator3-dev

# Set up uinput permissions
sudo usermod -aG input $USER
echo 'KERNEL=="uinput", MODE="0660", GROUP="input"' | sudo tee /etc/udev/rules.d/99-uinput.rules
sudo udevadm control --reload-rules && sudo udevadm trigger
echo "uinput" | sudo tee /etc/modules-load.d/uinput.conf

# Log out and back in for group membership to take effect

# For GPU support, install CUDA toolkit
# https://developer.nvidia.com/cuda-downloads

# Build whisper.cpp and the Go app
chmod +x build.sh
./build.sh
```

## Usage

```bash
# Basic usage (CPU)
./whisper-keyboard --language en

# With GPU acceleration
./whisper-keyboard --language en --gpu

# Use a different model
./whisper-keyboard --model whisper.cpp/models/ggml-small.bin --gpu

# Test without typing
./whisper-keyboard --language en --dry-run
```

## CLI Options

| Flag | Default | Description |
|------|---------|-------------|
| `--model` | `whisper.cpp/models/ggml-medium.bin` | Path to Whisper model file |
| `--gpu` | off | Use GPU acceleration (requires CUDA) |
| `--threshold` | auto | RMS energy threshold (0 = auto-calibrate) |
| `--silence` | `0.7` | Seconds of silence before transcribing |
| `--min-speech` | `0.3` | Ignore speech shorter than this |
| `--language` | auto-detect | Language code, e.g. `en`, `de`, `fr` |
| `--keyboard-layout` | auto-detect | Keyboard layout: `us`, `de`, `se`, `fr`, `gb` |
| `--no-tray` | off | Disable the system tray icon |
| `--dry-run` | off | Print transcriptions instead of typing |

## Model Files

Download models from whisper.cpp:

```bash
cd whisper.cpp
bash ./models/download-ggml-model.sh medium  # Default
bash ./models/download-ggml-model.sh small   # Faster
bash ./models/download-ggml-model.sh base    # Fastest
```

The `medium` model is the default and provides the best balance of speed and accuracy.

## GPU Support

The `--gpu` flag enables CUDA acceleration. Requires:
- NVIDIA GPU with CUDA support
- CUDA toolkit installed
- whisper.cpp built with `WHISPER_CUDA=1`

The build script handles this automatically.

## Advantages over Python Version

- **Single binary** — no Python/pip dependencies
- **Lower memory** — ~50% less RAM usage
- **Faster startup** — instant vs 2-3s for Python
- **Easy deployment** — just copy the binary

## Performance

| Model | CPU (i7) | GPU (RTX 3060) |
|-------|----------|----------------|
| base  | ~200ms   | ~50ms          |
| small | ~500ms   | ~100ms         |
| medium| ~1.5s    | ~250ms         |

GPU provides 3-4x speedup for real-time transcription.

## System Tray

The tray icon shows the current state:

- Green — listening for speech
- Orange — transcribing
- Red — paused

Click the tray menu to pause/resume listening or quit the application.

Disable with `--no-tray`.

## Non-Speech Filtering

Whisper sometimes transcribes non-speech audio as markers. The app automatically filters these out.

### What Gets Filtered
- Bracketed markers (entire text): `[BLANK_AUDIO]`, `[LAUGHTER]`, `[MUSIC]`
- Parenthesized markers (entire text): `(laughs)`, `(coughs)`, `(music)`
- Very short text (< 3 characters)

### What Doesn't Get Filtered
- Speech containing markers: "I said blank audio" ✓
- Partial brackets/parens: "The value is (5)" ✓
- Normal punctuation: "Really?" ✓

When filtered, you'll see: `[filtered blank audio]`

### Threshold Tuning
If you're getting too many non-speech detections:

```bash
# Increase threshold (less sensitive)
./whisper-keyboard --threshold 0.02 --language en --keyboard-layout se

# For noisy environments
./whisper-keyboard --threshold 0.03 --language en --keyboard-layout se
```

The app auto-calibrates with a 4x multiplier and minimum floor of 0.01.

## Troubleshooting

**Non-speech markers being typed (e.g., [LAUGHTER], (laughs))**
- These should be filtered automatically
- If still appearing, the filtering may need adjustment
- Report as an issue with the specific marker

**Threshold too sensitive / not sensitive enough**
- Let it auto-calibrate in a quiet room (uses 4x multiplier)
- Or set manually: `--threshold 0.02`
- Increase if detecting too much noise: `--threshold 0.03`

**Cannot connect to server socket (JACK/PulseAudio warnings)**
- These are harmless audio system warnings
- The app works fine with ALSA directly
- To suppress: use the provided `run.sh` script

**Permission denied on /dev/uinput**
- Add your user to input group: `sudo usermod -aG input $USER`
- Log out and back in
- Check udev rules are loaded: `ls -l /dev/uinput`

**Wrong characters appearing (e.g., 'ä' instead of apostrophe)**
- Keyboard layout auto-detection failed
- Manually specify: `--keyboard-layout de` (or `se`, `fr`, `gb`, etc.)
- Check current layout: `setxkbmap -query` or `localectl status`
