package ffmpeg

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
)

type Client struct {
	ffmpegPath string
}

func New(ffmpegPath string) *Client {
	return &Client{ffmpegPath: ffmpegPath}
}

func (c *Client) Available() error {
	cmd := exec.Command(c.ffmpegPath, "-version")
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("未找到 FFmpeg（%s），请安装并加入 PATH", c.ffmpegPath)
	}
	return nil
}

// NormalizeAudio converts any audio to 16kHz mono PCM wav to reduce file size for Whisper.
func (c *Client) NormalizeAudio(inputPath, outputDir string) (string, error) {
	if err := os.MkdirAll(outputDir, 0755); err != nil {
		return "", err
	}

	baseName := strings.TrimSuffix(filepath.Base(inputPath), filepath.Ext(inputPath))
	outputPath := filepath.Join(outputDir, baseName+"_normalized.wav")

	cmd := exec.Command(c.ffmpegPath,
		"-i", inputPath,
		"-acodec", "pcm_s16le",
		"-ar", "16000",
		"-ac", "1",
		"-y",
		outputPath,
	)
	output, err := cmd.CombinedOutput()
	if err != nil {
		return "", fmt.Errorf("ffmpeg normalize: %w, output: %s", err, string(output))
	}
	return outputPath, nil
}

func (c *Client) ExtractAudio(inputPath, outputDir string) (string, error) {
	if err := os.MkdirAll(outputDir, 0755); err != nil {
		return "", err
	}

	baseName := strings.TrimSuffix(filepath.Base(inputPath), filepath.Ext(inputPath))
	outputPath := filepath.Join(outputDir, baseName+".wav")

	cmd := exec.Command(c.ffmpegPath,
		"-i", inputPath,
		"-vn",
		"-acodec", "pcm_s16le",
		"-ar", "16000",
		"-ac", "1",
		"-y",
		outputPath,
	)
	output, err := cmd.CombinedOutput()
	if err != nil {
		return "", fmt.Errorf("ffmpeg extract audio: %w, output: %s", err, string(output))
	}
	return outputPath, nil
}

func (c *Client) GetDuration(filePath string) (float64, error) {
	cmd := exec.Command(c.ffmpegPath,
		"-i", filePath,
		"-f", "null", "-",
	)
	output, _ := cmd.CombinedOutput()
	text := string(output)

	// Parse "Duration: 00:01:23.45"
	for _, line := range strings.Split(text, "\n") {
		if strings.Contains(line, "Duration:") {
			parts := strings.Split(line, "Duration:")
			if len(parts) < 2 {
				continue
			}
			durStr := strings.TrimSpace(strings.Split(parts[1], ",")[0])
			return parseDuration(durStr)
		}
	}
	return 0, fmt.Errorf("could not parse duration from ffmpeg output")
}

func parseDuration(s string) (float64, error) {
	parts := strings.Split(s, ":")
	if len(parts) != 3 {
		return 0, fmt.Errorf("invalid duration format: %s", s)
	}
	h, _ := strconv.Atoi(parts[0])
	m, _ := strconv.Atoi(parts[1])
	sec, err := strconv.ParseFloat(parts[2], 64)
	if err != nil {
		return 0, err
	}
	return float64(h*3600+m*60) + sec, nil
}

// SplitAudio splits audio into chunks of maxDurationSec seconds.
func (c *Client) SplitAudio(inputPath, outputDir string, maxDurationSec int) ([]string, error) {
	if err := os.MkdirAll(outputDir, 0755); err != nil {
		return nil, err
	}

	pattern := filepath.Join(outputDir, "chunk_%03d.wav")
	cmd := exec.Command(c.ffmpegPath,
		"-i", inputPath,
		"-f", "segment",
		"-segment_time", strconv.Itoa(maxDurationSec),
		"-acodec", "pcm_s16le",
		"-ar", "16000",
		"-ac", "1",
		"-y",
		pattern,
	)
	output, err := cmd.CombinedOutput()
	if err != nil {
		return nil, fmt.Errorf("ffmpeg split: %w, output: %s", err, string(output))
	}

	entries, err := os.ReadDir(outputDir)
	if err != nil {
		return nil, err
	}

	var chunks []string
	for _, e := range entries {
		if strings.HasPrefix(e.Name(), "chunk_") && strings.HasSuffix(e.Name(), ".wav") {
			chunks = append(chunks, filepath.Join(outputDir, e.Name()))
		}
	}
	sort.Strings(chunks)
	return chunks, nil
}

// SplitAudioForWhisper splits audio into chunks each under maxBytes (Whisper limit is 25MB).
func (c *Client) SplitAudioForWhisper(inputPath, outputDir string, maxBytes int64) ([]string, error) {
	if err := os.MkdirAll(outputDir, 0755); err != nil {
		return nil, err
	}

	// 16kHz mono PCM16 = 32000 bytes/sec; use 20MB target per chunk for safety margin
	const bytesPerSec = 32000
	segmentSec := int(maxBytes / bytesPerSec)
	if segmentSec < 60 {
		segmentSec = 60
	}
	if segmentSec > 600 {
		segmentSec = 600
	}

	pattern := filepath.Join(outputDir, "chunk_%03d.wav")
	cmd := exec.Command(c.ffmpegPath,
		"-i", inputPath,
		"-f", "segment",
		"-segment_time", strconv.Itoa(segmentSec),
		"-acodec", "pcm_s16le",
		"-ar", "16000",
		"-ac", "1",
		"-y",
		pattern,
	)
	output, err := cmd.CombinedOutput()
	if err != nil {
		return nil, fmt.Errorf("ffmpeg split: %w, output: %s", err, string(output))
	}

	entries, err := os.ReadDir(outputDir)
	if err != nil {
		return nil, err
	}

	var chunks []string
	for _, e := range entries {
		if strings.HasPrefix(e.Name(), "chunk_") && strings.HasSuffix(e.Name(), ".wav") {
			chunks = append(chunks, filepath.Join(outputDir, e.Name()))
		}
	}
	sort.Strings(chunks)

	if len(chunks) == 0 {
		return nil, fmt.Errorf("ffmpeg split produced no chunks")
	}

	for _, chunk := range chunks {
		info, err := os.Stat(chunk)
		if err != nil {
			return nil, err
		}
		if info.Size() > 25*1024*1024 {
			return nil, fmt.Errorf("chunk %s exceeds Whisper 25MB limit (%d bytes)", filepath.Base(chunk), info.Size())
		}
	}

	return chunks, nil
}

func (c *Client) IsVideo(mimeType string) bool {
	return strings.HasPrefix(mimeType, "video/")
}

func (c *Client) IsAudio(mimeType string) bool {
	return strings.HasPrefix(mimeType, "audio/")
}
