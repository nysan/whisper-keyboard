# Contributing

Thank you for your interest in contributing to whisper-keyboard!

## How to Contribute

### Reporting Issues

- Check if the issue already exists
- Provide clear steps to reproduce
- Include system information (OS, Go version, GPU/CPU)
- Attach relevant logs or error messages

### Pull Requests

1. **Fork the repository**
   ```bash
   # Click "Fork" on GitHub
   git clone https://github.com/YOUR_USERNAME/whisper-keyboard_go.git
   cd whisper-keyboard_go
   ```

2. **Create a branch**
   ```bash
   git checkout -b feature/your-feature-name
   # or
   git checkout -b fix/issue-description
   ```

3. **Make your changes**
   - Write clean, minimal code
   - Follow existing code style
   - Test your changes thoroughly

4. **Commit your changes**
   ```bash
   git add .
   git commit -m "Brief description of changes"
   ```

5. **Push to your fork**
   ```bash
   git push origin feature/your-feature-name
   ```

6. **Open a Pull Request**
   - Go to the original repository on GitHub
   - Click "New Pull Request"
   - Select your fork and branch
   - Describe your changes clearly
   - Reference any related issues

## Development Setup

```bash
# Install dependencies
sudo apt install portaudio19-dev libgtk-3-dev libayatana-appindicator3-dev

# Set up uinput permissions
sudo usermod -aG input $USER
echo 'KERNEL=="uinput", MODE="0660", GROUP="input"' | sudo tee /etc/udev/rules.d/99-uinput.rules
sudo udevadm control --reload-rules && sudo udevadm trigger

# Build
./build.sh

# Test
./whisper-keyboard --dry-run --language en
```

## Areas for Contribution

- Additional keyboard layout support
- Improved non-speech filtering
- Performance optimizations
- Bug fixes
- Documentation improvements
- Testing on different distributions

## Questions?

Open an issue for discussion before starting major changes.
