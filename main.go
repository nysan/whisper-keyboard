package main

import (
	"flag"
	"fmt"
	"log"
	"math"
	"os"
	"os/exec"
	"os/signal"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/bendahl/uinput"
	whisper "github.com/ggerganov/whisper.cpp/bindings/go/pkg/whisper"
	"github.com/getlantern/systray"
	"github.com/gordonklaus/portaudio"
)

const (
	sampleRate    = 16000
	blockDuration = 0.05
	blockSize     = int(sampleRate * blockDuration)
)

type Config struct {
	modelPath  string
	threshold  float64
	silence    float64
	minSpeech  float64
	language   string
	dryRun     bool
	useGPU     bool
	noTray     bool
	kbdLayout  string
}

type AppState struct {
	paused       bool
	transcribing bool
	mu           sync.Mutex
}

var (
	appState = &AppState{}
	config   *Config
)

type WhisperContext struct {
	model   whisper.Model
	context whisper.Context
}

func initTray() {
	systray.SetTitle("🎤")
	systray.SetTooltip("Whisper Keyboard - Listening")

	mStatus := systray.AddMenuItem("🟢 Listening", "Current status")
	mStatus.Disable()
	systray.AddSeparator()

	mPause := systray.AddMenuItem("Pause", "Pause/Resume listening")
	systray.AddSeparator()
	mQuit := systray.AddMenuItem("Quit", "Quit the application")

	go func() {
		for {
			select {
			case <-mPause.ClickedCh:
				appState.mu.Lock()
				appState.paused = !appState.paused
				if appState.paused {
					mPause.SetTitle("Resume")
					mStatus.SetTitle("🔴 Paused")
					systray.SetTitle("🔴")
					systray.SetTooltip("Whisper Keyboard - Paused")
					fmt.Println("[paused]")
				} else {
					mPause.SetTitle("Pause")
					mStatus.SetTitle("🟢 Listening")
					systray.SetTitle("🟢")
					systray.SetTooltip("Whisper Keyboard - Listening")
					fmt.Println("[resumed]")
				}
				appState.mu.Unlock()
			case <-mQuit.ClickedCh:
				systray.Quit()
				os.Exit(0)
			}
		}
	}()

	go func() {
		ticker := time.NewTicker(100 * time.Millisecond)
		defer ticker.Stop()
		for range ticker.C {
			appState.mu.Lock()
			transcribing := appState.transcribing
			paused := appState.paused
			appState.mu.Unlock()

			if !paused && transcribing {
				systray.SetTitle("🟠")
				systray.SetTooltip("Whisper Keyboard - Transcribing")
			} else if !paused {
				systray.SetTitle("🟢")
				systray.SetTooltip("Whisper Keyboard - Listening")
			}
		}
	}()
}

func getLanguageDisplay() string {
	return "auto"
}

func detectKeyboardLayout() string {
	// Try X11 first
	if layout := os.Getenv("XKB_DEFAULT_LAYOUT"); layout != "" {
		return layout
	}
	
	// Try setxkbmap (X11)
	if output, err := exec.Command("setxkbmap", "-query").Output(); err == nil {
		for _, line := range strings.Split(string(output), "\n") {
			if strings.HasPrefix(line, "layout:") {
				parts := strings.Fields(line)
				if len(parts) >= 2 {
					return parts[1]
				}
			}
		}
	}
	
	// Try localectl (systemd)
	if output, err := exec.Command("localectl", "status").Output(); err == nil {
		for _, line := range strings.Split(string(output), "\n") {
			line = strings.TrimSpace(line)
			if strings.HasPrefix(line, "X11 Layout:") {
				parts := strings.SplitN(line, ":", 2)
				if len(parts) == 2 {
					return strings.TrimSpace(parts[1])
				}
			}
		}
	}
	
	// Default to US
	return "us"
}

type KeyMap struct {
	key   int
	shift bool
}

func getCharMap(layout string) map[rune]KeyMap {
	baseLetters := map[rune]int{
		'a': uinput.KeyA, 'b': uinput.KeyB, 'c': uinput.KeyC, 'd': uinput.KeyD,
		'e': uinput.KeyE, 'f': uinput.KeyF, 'g': uinput.KeyG, 'h': uinput.KeyH,
		'i': uinput.KeyI, 'j': uinput.KeyJ, 'k': uinput.KeyK, 'l': uinput.KeyL,
		'm': uinput.KeyM, 'n': uinput.KeyN, 'o': uinput.KeyO, 'p': uinput.KeyP,
		'q': uinput.KeyQ, 'r': uinput.KeyR, 's': uinput.KeyS, 't': uinput.KeyT,
		'u': uinput.KeyU, 'v': uinput.KeyV, 'w': uinput.KeyW, 'x': uinput.KeyX,
		'y': uinput.KeyY, 'z': uinput.KeyZ,
	}
	
	charMap := make(map[rune]KeyMap)
	
	// Add letters (lowercase and uppercase)
	for ch, key := range baseLetters {
		charMap[ch] = KeyMap{key, false}
		charMap[rune(ch-32)] = KeyMap{key, true} // uppercase
	}
	
	// Add numbers
	numKeys := []int{uinput.Key0, uinput.Key1, uinput.Key2, uinput.Key3, uinput.Key4,
		uinput.Key5, uinput.Key6, uinput.Key7, uinput.Key8, uinput.Key9}
	for i, key := range numKeys {
		charMap[rune('0'+i)] = KeyMap{key, false}
	}
	
	// Common punctuation (same across most layouts)
	charMap[' '] = KeyMap{uinput.KeySpace, false}
	charMap['.'] = KeyMap{uinput.KeyDot, false}
	charMap[','] = KeyMap{uinput.KeyComma, false}
	charMap[';'] = KeyMap{uinput.KeySemicolon, false}
	charMap[':'] = KeyMap{uinput.KeySemicolon, true}
	charMap['\\'] = KeyMap{uinput.KeyBackslash, false}
	charMap['['] = KeyMap{uinput.KeyLeftbrace, false}
	charMap[']'] = KeyMap{uinput.KeyRightbrace, false}
	charMap['{'] = KeyMap{uinput.KeyLeftbrace, true}
	charMap['}'] = KeyMap{uinput.KeyRightbrace, true}
	
	// Layout-specific mappings
	switch layout {
	case "us":
		charMap['\''] = KeyMap{uinput.KeyApostrophe, false}
		charMap['"'] = KeyMap{uinput.KeyApostrophe, true}
		charMap['`'] = KeyMap{uinput.KeyGrave, false}
		charMap['~'] = KeyMap{uinput.KeyGrave, true}
		charMap['!'] = KeyMap{uinput.Key1, true}
		charMap['@'] = KeyMap{uinput.Key2, true}
		charMap['#'] = KeyMap{uinput.Key3, true}
		charMap['$'] = KeyMap{uinput.Key4, true}
		charMap['%'] = KeyMap{uinput.Key5, true}
		charMap['^'] = KeyMap{uinput.Key6, true}
		charMap['&'] = KeyMap{uinput.Key7, true}
		charMap['*'] = KeyMap{uinput.Key8, true}
		charMap['('] = KeyMap{uinput.Key9, true}
		charMap[')'] = KeyMap{uinput.Key0, true}
		charMap['?'] = KeyMap{uinput.KeySlash, true}
		charMap['/'] = KeyMap{uinput.KeySlash, false}
		charMap['-'] = KeyMap{uinput.KeyMinus, false}
		charMap['_'] = KeyMap{uinput.KeyMinus, true}
		charMap['='] = KeyMap{uinput.KeyEqual, false}
		charMap['+'] = KeyMap{uinput.KeyEqual, true}
		
	case "de", "at", "ch":
		// German/Austrian/Swiss layouts
		charMap['\''] = KeyMap{uinput.KeyBackslash, false}
		charMap['"'] = KeyMap{uinput.Key2, true}
		charMap['!'] = KeyMap{uinput.Key1, true}
		charMap['?'] = KeyMap{uinput.KeyMinus, true}
		charMap['&'] = KeyMap{uinput.Key6, true}
		charMap['/'] = KeyMap{uinput.Key7, true}
		charMap['('] = KeyMap{uinput.Key8, true}
		charMap[')'] = KeyMap{uinput.Key9, true}
		charMap['='] = KeyMap{uinput.Key0, true}
		charMap['+'] = KeyMap{uinput.KeyRightbrace, false}  // Plus is on the ] key (no shift)
		charMap['-'] = KeyMap{uinput.KeySlash, false}       // Hyphen is on the / key (no shift)
		
	case "se", "no", "dk", "fi":
		// Nordic layouts
		charMap['\''] = KeyMap{uinput.KeyBackslash, false}
		charMap['"'] = KeyMap{uinput.Key2, true}
		charMap['!'] = KeyMap{uinput.Key1, true}
		charMap['?'] = KeyMap{uinput.KeyMinus, true}
		charMap['&'] = KeyMap{uinput.Key6, true}
		charMap['/'] = KeyMap{uinput.Key7, true}
		charMap['('] = KeyMap{uinput.Key8, true}
		charMap[')'] = KeyMap{uinput.Key9, true}
		charMap['='] = KeyMap{uinput.Key0, true}
		charMap['+'] = KeyMap{uinput.KeyMinus, false}  // Plus is on the minus key (no shift)
		charMap['-'] = KeyMap{uinput.KeySlash, false}  // Hyphen is on the slash key (no shift)
		
	case "fr":
		// French layout (AZERTY)
		charMap['\''] = KeyMap{uinput.Key4, false}
		charMap['"'] = KeyMap{uinput.Key3, false}
		charMap['!'] = KeyMap{uinput.KeySlash, false}
		charMap['?'] = KeyMap{uinput.KeyComma, true}
		
	case "gb", "uk":
		// UK layout
		charMap['\''] = KeyMap{uinput.KeyApostrophe, false}
		charMap['"'] = KeyMap{uinput.Key2, true}
		charMap['@'] = KeyMap{uinput.KeyApostrophe, true}
		charMap['!'] = KeyMap{uinput.Key1, true}
		charMap['?'] = KeyMap{uinput.KeySlash, true}
		charMap['#'] = KeyMap{uinput.KeyBackslash, false}
		charMap['/'] = KeyMap{uinput.KeySlash, false}
		charMap['-'] = KeyMap{uinput.KeyMinus, false}
		charMap['_'] = KeyMap{uinput.KeyMinus, true}
		charMap['='] = KeyMap{uinput.KeyEqual, false}
		charMap['+'] = KeyMap{uinput.KeyEqual, true}
		
	default:
		// Fallback to US layout
		charMap['\''] = KeyMap{uinput.KeyApostrophe, false}
		charMap['"'] = KeyMap{uinput.KeyApostrophe, true}
		charMap['!'] = KeyMap{uinput.Key1, true}
		charMap['?'] = KeyMap{uinput.KeySlash, true}
		charMap['/'] = KeyMap{uinput.KeySlash, false}
		charMap['-'] = KeyMap{uinput.KeyMinus, false}
		charMap['_'] = KeyMap{uinput.KeyMinus, true}
		charMap['='] = KeyMap{uinput.KeyEqual, false}
		charMap['+'] = KeyMap{uinput.KeyEqual, true}
	}
	
	return charMap
}

func onExit() {
	// Cleanup
}

func typeText(text string, kbd uinput.Keyboard, charMap map[rune]KeyMap) error {
	for _, ch := range text {
		if km, ok := charMap[ch]; ok {
			if km.shift {
				kbd.KeyDown(uinput.KeyLeftshift)
				kbd.KeyPress(km.key)
				kbd.KeyUp(uinput.KeyLeftshift)
			} else {
				kbd.KeyPress(km.key)
			}
			time.Sleep(5 * time.Millisecond)
		}
		// Skip unmapped characters silently
	}
	return nil
}

func rms(samples []float32) float64 {
	var sum float64
	for _, s := range samples {
		sum += float64(s * s)
	}
	return math.Sqrt(sum / float64(len(samples)))
}

func calibrateThreshold(duration float64, multiplier float64) (float64, error) {
	fmt.Printf("Calibrating... be quiet for %.1fs\n", duration)

	if err := portaudio.Initialize(); err != nil {
		return 0, err
	}
	defer portaudio.Terminate()

	samples := int(sampleRate * duration)
	buffer := make([]float32, samples)

	stream, err := portaudio.OpenDefaultStream(1, 0, sampleRate, len(buffer), buffer)
	if err != nil {
		return 0, err
	}
	defer stream.Close()

	if err := stream.Start(); err != nil {
		return 0, err
	}
	if err := stream.Read(); err != nil {
		return 0, err
	}
	if err := stream.Stop(); err != nil {
		return 0, err
	}

	noiseRMS := rms(buffer)
	threshold := noiseRMS * multiplier
	if threshold < 0.01 {
		threshold = 0.01
	}
	fmt.Printf("Ambient RMS: %.6f, threshold set to: %.6f\n", noiseRMS, threshold)
	return threshold, nil
}

func initWhisper(modelPath string, useGPU bool) (*WhisperContext, error) {
	model, err := whisper.New(modelPath)
	if err != nil {
		return nil, fmt.Errorf("failed to load model: %w", err)
	}

	ctx, err := model.NewContext()
	if err != nil {
		model.Close()
		return nil, fmt.Errorf("failed to create context: %w", err)
	}

	if useGPU {
		// Enable GPU processing
		ctx.SetThreads(1) // Use 1 thread when GPU is enabled
	} else {
		ctx.SetThreads(4) // Use multiple CPU threads
	}

	return &WhisperContext{
		model:   model,
		context: ctx,
	}, nil
}

func (wc *WhisperContext) transcribe(audioData []float32, language string) (string, error) {
	if language != "" {
		wc.context.SetLanguage(language)
	}

	if err := wc.context.Process(audioData, nil, nil, nil); err != nil {
		return "", fmt.Errorf("transcription failed: %w", err)
	}

	var result strings.Builder
	for {
		segment, err := wc.context.NextSegment()
		if err != nil {
			break
		}
		text := strings.TrimSpace(segment.Text)
		if text != "" && !isBlankAudio(text) {
			// Replace periods with spaces for continuous dictation
			text = strings.ReplaceAll(text, ".", " ")
			text = strings.TrimSpace(text)
			result.WriteString(text)
			result.WriteString(" ")
		}
	}

	// Return with trailing space for continuous typing
	return result.String(), nil
}

func isBlankAudio(text string) bool {
	text = strings.TrimSpace(text)
	lower := strings.ToLower(text)
	
	// Filter out bracketed markers like [BLANK_AUDIO], [LAUGHTER], [MUSIC], etc.
	// Only if the ENTIRE text is wrapped in brackets
	if strings.HasPrefix(lower, "[") && strings.HasSuffix(lower, "]") && !strings.Contains(lower[1:len(lower)-1], "[") {
		return true
	}
	
	// Filter out parenthesized markers like (laughs), (coughs), (music), etc.
	// Only if the ENTIRE text is wrapped in parentheses
	if strings.HasPrefix(lower, "(") && strings.HasSuffix(lower, ")") && !strings.Contains(lower[1:len(lower)-1], "(") {
		return true
	}
	
	// Filter very short text
	if len(text) < 3 {
		return true
	}
	
	return false
}

func (wc *WhisperContext) Close() {
	if wc.model != nil {
		wc.model.Close()
	}
}

func main() {
	cfg := Config{}

	flag.StringVar(&cfg.modelPath, "model", "whisper.cpp/models/ggml-medium.bin", "Path to Whisper model file")
	flag.Float64Var(&cfg.threshold, "threshold", 0, "RMS threshold (0 = auto-calibrate)")
	flag.Float64Var(&cfg.silence, "silence", 0.7, "Seconds of silence before transcribing")
	flag.Float64Var(&cfg.minSpeech, "min-speech", 0.3, "Min speech duration in seconds")
	flag.StringVar(&cfg.language, "language", "", "Language code (e.g. 'en')")
	flag.StringVar(&cfg.kbdLayout, "keyboard-layout", "", "Keyboard layout (auto-detect if empty)")
	flag.BoolVar(&cfg.dryRun, "dry-run", false, "Print text instead of typing")
	flag.BoolVar(&cfg.useGPU, "gpu", false, "Use GPU acceleration")
	flag.BoolVar(&cfg.noTray, "no-tray", false, "Disable system tray")
	flag.Parse()

	config = &cfg

	config = &cfg

	if !cfg.noTray {
		go systray.Run(initTray, onExit)
	}

	runApp(cfg)
}

func runApp(cfg Config) {

	fmt.Printf("Loading Whisper model from %s...\n", cfg.modelPath)
	if cfg.useGPU {
		fmt.Println("Using GPU acceleration")
	}

	wc, err := initWhisper(cfg.modelPath, cfg.useGPU)
	if err != nil {
		log.Fatalf("Failed to initialize Whisper: %v", err)
	}
	defer wc.Close()

	var threshold float64
	if cfg.threshold > 0 {
		threshold = cfg.threshold
		fmt.Printf("Using manual threshold: %.6f\n", threshold)
	} else {
		threshold, err = calibrateThreshold(2.0, 4.0)
		if err != nil {
			log.Fatalf("Calibration failed: %v", err)
		}
	}
	cfg.threshold = threshold

	// Detect keyboard layout
	if cfg.kbdLayout == "" {
		cfg.kbdLayout = detectKeyboardLayout()
	}
	fmt.Printf("Keyboard layout detected: %s\n", cfg.kbdLayout)
	charMap := getCharMap(cfg.kbdLayout)
	fmt.Printf("Character map loaded for layout: %s\n", cfg.kbdLayout)

	var kbd uinput.Keyboard
	if !cfg.dryRun {
		kbd, err = uinput.CreateKeyboard("/dev/uinput", []byte("whisper-keyboard"))
		if err != nil {
			log.Fatalf("Failed to create virtual keyboard: %v\nEnsure you have write access to /dev/uinput", err)
		}
		defer kbd.Close()
		fmt.Println("Virtual keyboard created")
		fmt.Printf("Note: Virtual keyboard uses layout: %s\n", cfg.kbdLayout)
		fmt.Println("If characters appear wrong, override with --keyboard-layout flag")
	}

	fmt.Println("Listening... (Ctrl+C to stop)")

	if err := portaudio.Initialize(); err != nil {
		log.Fatalf("PortAudio init failed: %v", err)
	}
	defer portaudio.Terminate()

	buffer := make([]float32, blockSize)
	stream, err := portaudio.OpenDefaultStream(1, 0, sampleRate, len(buffer), buffer)
	if err != nil {
		log.Fatalf("Failed to open stream: %v", err)
	}
	defer stream.Close()

	if err := stream.Start(); err != nil {
		log.Fatalf("Failed to start stream: %v", err)
	}
	defer stream.Stop()

	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)

	var speechBuffer []float32
	silentCount := 0
	speaking := false
	silenceBlocks := int(cfg.silence / blockDuration)
	minSpeechBlocks := int(cfg.minSpeech / blockDuration)

	go func() {
		<-sigChan
		fmt.Println("\nStopped.")
		os.Exit(0)
	}()

	for {
		if err := stream.Read(); err != nil {
			log.Printf("Read error: %v", err)
			continue
		}

		appState.mu.Lock()
		paused := appState.paused
		appState.mu.Unlock()

		if paused {
			time.Sleep(time.Duration(blockDuration*500) * time.Millisecond)
			continue
		}

		level := rms(buffer)

		if level >= threshold {
			speaking = true
			silentCount = 0
			speechBuffer = append(speechBuffer, buffer...)
		} else if speaking {
			silentCount++
			speechBuffer = append(speechBuffer, buffer...)

			if silentCount >= silenceBlocks {
				if len(speechBuffer) >= minSpeechBlocks*blockSize {
					appState.mu.Lock()
					appState.transcribing = true
					appState.mu.Unlock()

					text, err := wc.transcribe(speechBuffer, cfg.language)

					appState.mu.Lock()
					appState.transcribing = false
					appState.mu.Unlock()

					if err != nil {
						log.Printf("Transcription error: %v", err)
					} else if text != "" {
						if cfg.dryRun {
							fmt.Printf("[transcribed] %s\n", text)
						} else {
							if err := typeText(text, kbd, charMap); err != nil {
								log.Printf("Type error: %v", err)
							} else {
								fmt.Printf("-> %s\n", text)
							}
						}
					} else {
						fmt.Println("[filtered blank audio]")
					}
				}
				speechBuffer = speechBuffer[:0]
				speaking = false
				silentCount = 0
			}
		}

		time.Sleep(time.Duration(blockDuration*500) * time.Millisecond)
	}
}
