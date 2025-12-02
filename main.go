package main

import (
	"flag"
	"fmt"
	"log"
	"math"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"
)

const (
	whisperSampleRate = 16000
	defaultModel      = "models/ggml-base.en.bin"
	defaultLanguage   = "en"
)

// WhisperParams holds command-line parameters
type WhisperParams struct {
	Threads      int
	StepMS       int
	LengthMS     int
	KeepMS       int
	CaptureID    int
	MaxTokens    int
	AudioCtx     int
	BeamSize     int
	VADThold     float64
	FreqThold    float64
	Translate    bool
	NoFallback   bool
	PrintSpecial bool
	NoContext    bool
	NoTimestamps bool
	Tinydiarize  bool
	SaveAudio    bool
	UseGPU       bool
	FlashAttn    bool
	Language     string
	Model        string
	FnameOut     string
}

// AudioAsync handles audio capture
type AudioAsync struct {
	lenMS      int
	sampleRate int
	running    bool
	mutex      sync.Mutex
	audio      []float32
	audioPos   int
	audioLen   int
}

func testCom

// NewAudioAsync creates a new audio capture instance
func NewAudioAsync(lenMS int) *AudioAsync {
	return &AudioAsync{
		lenMS:   lenMS,
		audio:   make([]float32, 0),
		running: false,
	}
}

// Initialize audio capture
func (a *AudioAsync) Init(captureID int, sampleRate int) error {
	a.sampleRate = sampleRate

	// For now, we'll simulate audio capture
	// In a real implementation, you would use a proper audio library
	// like portaudio, pulseaudio, or similar
	a.audio = make([]float32, sampleRate*10) // 10 second buffer

	return nil
}

// Resume starts audio capture
func (a *AudioAsync) Resume() error {
	a.mutex.Lock()
	defer a.mutex.Unlock()

	a.running = true
	return nil
}

// Pause stops audio capture
func (a *AudioAsync) Pause() error {
	a.mutex.Lock()
	defer a.mutex.Unlock()

	a.running = false
	return nil
}

// Clear clears the audio buffer
func (a *AudioAsync) Clear() error {
	a.mutex.Lock()
	defer a.mutex.Unlock()

	a.audio = make([]float32, 0)
	a.audioPos = 0
	a.audioLen = 0
	return nil
}

// Get audio data from buffer
func (a *AudioAsync) Get(ms int, audio []float32) error {
	a.mutex.Lock()
	defer a.mutex.Unlock()

	samplesNeeded := (ms * a.sampleRate) / 1000
	if samplesNeeded > len(audio) {
		return fmt.Errorf("requested audio too large")
	}

	available := a.audioLen
	if available < samplesNeeded {
		// Return what we have
		samplesNeeded = available
	}

	// Copy circular buffer data
	for i := 0; i < samplesNeeded; i++ {
		pos := (a.audioPos - available + i) % len(a.audio)
		audio[i] = a.audio[pos]
	}

	return nil
}

// HighPassFilter applies a high-pass filter to audio data
func HighPassFilter(data []float32, cutoff, sampleRate float32) {
	rc := 1.0 / (2.0 * math.Pi * cutoff)
	dt := 1.0 / sampleRate
	alpha := dt / (rc + dt)

	if len(data) == 0 {
		return
	}

	y := data[0]
	for i := 1; i < len(data); i++ {
		y = alpha * (y + data[i] - data[i-1])
		data[i] = y
	}
}

// VADSimple performs simple voice activity detection
func VADSimple(pcmf32 []float32, sampleRate int, lastMS int, vadThold, freqThold float32, verbose bool) bool {
	nSamples := len(pcmf32)
	nSamplesLast := (sampleRate * lastMS) / 1000

	if nSamplesLast >= nSamples {
		return false
	}

	if freqThold > 0.0 {
		HighPassFilter(pcmf32, freqThold, float32(sampleRate))
	}

	energyAll := 0.0
	energyLast := 0.0

	for i := 0; i < nSamples; i++ {
		energyAll += math.Abs(float64(pcmf32[i]))

		if i >= nSamples-nSamplesLast {
			energyLast += math.Abs(float64(pcmf32[i]))
		}
	}

	energyAll /= float64(nSamples)
	energyLast /= float64(nSamplesLast)

	if verbose {
		fmt.Printf("energy_all: %f, energy_last: %f, vad_thold: %f, freq_thold: %f\n",
			energyAll, energyLast, vadThold, freqThold)
	}

	if energyLast > float64(vadThold)*energyAll {
		return false
	}

	return true
}

// ToTimestamp converts milliseconds to timestamp string
func ToTimestamp(t int64, comma bool) string {
	msec := t * 10
	hr := msec / (1000 * 60 * 60)
	msec = msec - hr*(1000*60*60)
	min := msec / (1000 * 60)
	msec = msec - min*(1000*60)
	sec := msec / 1000
	msec = msec - sec*1000

	separator := "."
	if comma {
		separator = ","
	}

	return fmt.Sprintf("%02d:%02d:%02d%s%03d", hr, min, sec, separator, msec)
}

// Parse command line arguments
func parseArgs() *WhisperParams {
	params := &WhisperParams{
		Threads:      4,
		StepMS:       3000,
		LengthMS:     10000,
		KeepMS:       200,
		CaptureID:    -1,
		MaxTokens:    32,
		AudioCtx:     0,
		BeamSize:     -1,
		VADThold:     0.6,
		FreqThold:    100.0,
		Translate:    false,
		NoFallback:   false,
		PrintSpecial: false,
		NoContext:    true,
		NoTimestamps: false,
		Tinydiarize:  false,
		SaveAudio:    false,
		UseGPU:       true,
		FlashAttn:    true,
		Language:     defaultLanguage,
		Model:        defaultModel,
	}

	flag.IntVar(&params.Threads, "threads", params.Threads, "number of threads to use during computation")
	flag.IntVar(&params.StepMS, "step", params.StepMS, "audio step size in milliseconds")
	flag.IntVar(&params.LengthMS, "length", params.LengthMS, "audio length in milliseconds")
	flag.IntVar(&params.KeepMS, "keep", params.KeepMS, "audio to keep from previous step in ms")
	flag.IntVar(&params.CaptureID, "capture", params.CaptureID, "capture device ID")
	flag.IntVar(&params.MaxTokens, "max-tokens", params.MaxTokens, "maximum number of tokens per audio chunk")
	flag.IntVar(&params.AudioCtx, "audio-ctx", params.AudioCtx, "audio context size (0 - all)")
	flag.IntVar(&params.BeamSize, "beam-size", params.BeamSize, "beam size for beam search")
	flag.Float64Var(&params.VADThold, "vad-thold", params.VADThold, "voice activity detection threshold")
	flag.Float64Var(&params.FreqThold, "freq-thold", params.FreqThold, "high-pass frequency cutoff")
	flag.BoolVar(&params.Translate, "translate", params.Translate, "translate from source language to english")
	flag.BoolVar(&params.NoFallback, "no-fallback", params.NoFallback, "do not use temperature fallback while decoding")
	flag.BoolVar(&params.PrintSpecial, "print-special", params.PrintSpecial, "print special tokens")
	flag.BoolVar(&params.NoContext, "keep-context", !params.NoContext, "keep context between audio chunks")
	flag.StringVar(&params.Language, "language", params.Language, "spoken language")
	flag.StringVar(&params.Model, "model", params.Model, "model path")
	flag.StringVar(&params.FnameOut, "file", params.FnameOut, "text output file name")
	flag.BoolVar(&params.Tinydiarize, "tinydiarize", params.Tinydiarize, "enable tinydiarize (requires a tdrz model)")
	flag.BoolVar(&params.SaveAudio, "save-audio", params.SaveAudio, "save the recorded audio to a file")
	flag.BoolVar(&params.UseGPU, "no-gpu", !params.UseGPU, "disable GPU inference")
	flag.BoolVar(&params.FlashAttn, "flash-attn", params.FlashAttn, "enable flash attention during inference")

	flag.Parse()

	// Fix inverted boolean
	params.NoContext = !params.NoContext
	params.UseGPU = !params.UseGPU

	return params
}

// Print usage information
func printUsage() {
	fmt.Printf("usage: stream [options]\n\n")
	fmt.Printf("options:\n")
	fmt.Printf("  -h, --help          show this help message and exit\n")
	fmt.Printf("  -t N, --threads N   number of threads to use during computation\n")
	fmt.Printf("      --step N        audio step size in milliseconds\n")
	fmt.Printf("      --length N      audio length in milliseconds\n")
	fmt.Printf("      --keep N        audio to keep from previous step in ms\n")
	fmt.Printf("  -c ID, --capture ID capture device ID\n")
	fmt.Printf("      --max-tokens N  maximum number of tokens per audio chunk\n")
	fmt.Printf("      --audio-ctx N   audio context size (0 - all)\n")
	fmt.Printf("      --beam-size N   beam size for beam search\n")
	fmt.Printf("      --vad-thold N   voice activity detection threshold\n")
	fmt.Printf("      --freq-thold N  high-pass frequency cutoff\n")
	fmt.Printf("      --translate     translate from source language to english\n")
	fmt.Printf("      --no-fallback   do not use temperature fallback while decoding\n")
	fmt.Printf("      --print-special print special tokens\n")
	fmt.Printf("      --keep-context  keep context between audio chunks\n")
	fmt.Printf("  -l LANG, --language LANG spoken language\n")
	fmt.Printf("  -m FNAME, --model FNAME model path\n")
	fmt.Printf("  -f FNAME, --file FNAME text output file name\n")
	fmt.Printf("      --tinydiarize   enable tinydiarize (requires a tdrz model)\n")
	fmt.Printf("      --save-audio    save the recorded audio to a file\n")
	fmt.Printf("      --no-gpu        disable GPU inference\n")
	fmt.Printf("      --flash-attn    enable flash attention during inference\n")
	fmt.Printf("\n")
}

func main() {
	params := parseArgs()

	// Validate parameters
	params.KeepMS = int(math.Min(float64(params.KeepMS), float64(params.StepMS)))
	params.LengthMS = int(math.Max(float64(params.LengthMS), float64(params.StepMS)))

	nSamplesStep := (float64(params.StepMS) * 0.001) * whisperSampleRate
	nSamplesLen := (float64(params.LengthMS) * 0.001) * whisperSampleRate

	useVAD := nSamplesStep <= 0 // sliding window mode uses VAD

	// Initialize audio
	audio := NewAudioAsync(params.LengthMS)
	if err := audio.Init(params.CaptureID, whisperSampleRate); err != nil {
		log.Fatalf("Failed to initialize audio: %v", err)
	}

	if err := audio.Resume(); err != nil {
		log.Fatalf("Failed to start audio capture: %v", err)
	}

	// Setup signal handling for graceful shutdown
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	// Output file setup
	var outFile *os.File
	if params.FnameOut != "" {
		var err error
		outFile, err = os.Create(params.FnameOut)
		if err != nil {
			log.Fatalf("Failed to open output file: %v", err)
		}
		defer outFile.Close()
	}

	// WAV file setup for audio saving
	var wavWriter *WAVWriter
	if params.SaveAudio {
		timestamp := time.Now().Format("20060102150405")
		wavFilename := fmt.Sprintf("%s.wav", timestamp)
		var err error
		wavWriter, err = NewWAVWriter(wavFilename, whisperSampleRate)
		if err != nil {
			log.Printf("Warning: failed to create WAV file: %v", err)
		}
		defer wavWriter.Close()
	}

	fmt.Println("[Start speaking]")

	tLast := time.Now()
	tStart := tLast
	nIter := 0

	// Main audio loop
	for {
		select {
		case <-sigChan:
			fmt.Println("\nReceived interrupt signal, shutting down...")
			audio.Pause()
			return
		default:
			// Continue processing
		}

		if !useVAD {
			// Sliding window mode
			time.Sleep(100 * time.Millisecond)
			continue
		}

		// VAD mode - check every 2 seconds
		tNow := time.Now()
		if tNow.Sub(tLast) < 2*time.Second {
			time.Sleep(100 * time.Millisecond)
			continue
		}

		// Get 2 seconds of audio for VAD
		audio2s := make([]float32, int((2.0*0.001)*whisperSampleRate))
		if err := audio.Get(2000, audio2s); err != nil {
			fmt.Printf("Error getting audio: %v\n", err)
			continue
		}

		// Perform VAD
		if VADSimple(audio2s, whisperSampleRate, 1000, float32(params.VADThold), float32(params.FreqThold), false) {
			// No speech detected, continue
			tLast = tNow
			continue
		}

		// Speech detected - get full audio length
		audioFull := make([]float32, int(nSamplesLen))
		if err := audio.Get(params.LengthMS, audioFull); err != nil {
			fmt.Printf("Error getting full audio: %v\n", err)
			continue
		}

		// Process audio with Whisper (placeholder - would need actual Whisper integration)
		fmt.Printf("\n### Transcription %d START | t0 = %d ms | t1 = %d ms\n",
			nIter, tLast.Sub(tStart).Milliseconds(), tNow.Sub(tStart).Milliseconds())

		// Placeholder for actual Whisper processing
		// In a real implementation, you would call Whisper here
		transcription := "[Speech detected - transcription would appear here]"

		fmt.Printf("%s\n", transcription)
		fmt.Printf("### Transcription %d END\n", nIter)

		if outFile != nil {
			outFile.WriteString(fmt.Sprintf("%s\n", transcription))
		}

		tLast = tNow
		nIter++
	}
}
