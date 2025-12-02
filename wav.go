package main

import (
	"encoding/binary"
	"fmt"
	"os"
)

// WAVHeader represents a WAV file header
type WAVHeader struct {
	ChunkID       [4]byte
	ChunkSize     uint32
	Format        [4]byte
	Subchunk1ID   [4]byte
	Subchunk1Size uint32
	AudioFormat   uint16
	NumChannels   uint16
	SampleRate    uint32
	ByteRate      uint32
	BlockAlign    uint16
	BitsPerSample uint16
	Subchunk2ID   [4]byte
	Subchunk2Size uint32
}

// WAVWriter handles writing audio data to WAV files
type WAVWriter struct {
	file       *os.File
	sampleRate uint32
	dataSize   uint32
}

// NewWAVWriter creates a new WAV writer
func NewWAVWriter(filename string, sampleRate uint32) (*WAVWriter, error) {
	file, err := os.Create(filename)
	if err != nil {
		return nil, fmt.Errorf("failed to create WAV file: %v", err)
	}

	writer := &WAVWriter{
		file:       file,
		sampleRate: sampleRate,
	}

	// Write header (will be updated later)
	if err := writer.writeHeader(); err != nil {
		file.Close()
		return nil, err
	}

	return writer, nil
}

// writeHeader writes the WAV file header
func (w *WAVWriter) writeHeader() error {
	header := WAVHeader{
		ChunkID:       [4]byte{'R', 'I', 'F', 'F'},
		ChunkSize:     36, // Will be updated
		Format:        [4]byte{'W', 'A', 'V', 'E'},
		Subchunk1ID:   [4]byte{'f', 'm', 't', ' '},
		Subchunk1Size: 16,
		AudioFormat:   1, // PCM
		NumChannels:   1, // Mono
		SampleRate:    w.sampleRate,
		ByteRate:      w.sampleRate * 2, // 16-bit samples
		BlockAlign:    2,                // 16-bit mono
		BitsPerSample: 16,
		Subchunk2ID:   [4]byte{'d', 'a', 't', 'a'},
		Subchunk2Size: 0, // Will be updated
	}

	return binary.Write(w.file, binary.LittleEndian, &header)
}

// Write writes audio data to the WAV file
func (w *WAVWriter) Write(data []float32) error {
	// Convert float32 samples to int16
	int16Data := make([]int16, len(data))
	for i, sample := range data {
		// Clamp to [-1.0, 1.0] range
		if sample > 1.0 {
			sample = 1.0
		} else if sample < -1.0 {
			sample = -1.0
		}
		int16Data[i] = int16(sample * 32767)
	}

	// Write samples
	if err := binary.Write(w.file, binary.LittleEndian, int16Data); err != nil {
		return err
	}

	w.dataSize += uint32(len(int16Data) * 2) // 2 bytes per int16 sample
	return nil
}

// Close finalizes the WAV file and closes it
func (w *WAVWriter) Close() error {
	// Update header with actual sizes
	totalSize := 36 + w.dataSize

	// Seek to beginning and update ChunkSize
	if _, err := w.file.Seek(4, 0); err != nil {
		return err
	}
	if err := binary.Write(w.file, binary.LittleEndian, totalSize); err != nil {
		return err
	}

	// Update Subchunk2Size
	if _, err := w.file.Seek(40, 0); err != nil {
		return err
	}
	if err := binary.Write(w.file, binary.LittleEndian, w.dataSize); err != nil {
		return err
	}

	return w.file.Close()
}
