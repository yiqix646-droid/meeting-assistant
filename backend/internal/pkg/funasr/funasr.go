package funasr

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"path/filepath"
	"strings"
	"time"
)

type Segment struct {
	ID    int     `json:"id"`
	Start float64 `json:"start"`
	End   float64 `json:"end"`
	Text  string  `json:"text"`
}

type TranscriptionResult struct {
	Text     string    `json:"text"`
	Segments []Segment `json:"segments"`
	Language string    `json:"language"`
}

type Config struct {
	APIURL      string
	BatchSizeS  int
	HTTPTimeout time.Duration
}

type Client struct {
	cfg    Config
	client *http.Client
}

func New(cfg Config) *Client {
	if cfg.APIURL == "" {
		cfg.APIURL = "http://127.0.0.1:8001"
	}
	cfg.APIURL = strings.TrimRight(cfg.APIURL, "/")
	if cfg.BatchSizeS <= 0 {
		cfg.BatchSizeS = 300
	}
	if cfg.HTTPTimeout <= 0 {
		cfg.HTTPTimeout = 30 * time.Minute
	}
	return &Client{
		cfg: cfg,
		client: &http.Client{
			Timeout: cfg.HTTPTimeout,
		},
	}
}

type transcribeRequest struct {
	AudioPath   string `json:"audio_path"`
	BatchSizeS  int    `json:"batch_size_s"`
}

func (c *Client) Transcribe(ctx context.Context, audioPath, language string) (*TranscriptionResult, error) {
	absPath, err := filepath.Abs(audioPath)
	if err != nil {
		return nil, fmt.Errorf("resolve audio path: %w", err)
	}

	body, err := json.Marshal(transcribeRequest{
		AudioPath:  absPath,
		BatchSizeS: c.cfg.BatchSizeS,
	})
	if err != nil {
		return nil, err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.cfg.APIURL+"/transcribe", bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("funasr http request: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	if resp.StatusCode != http.StatusOK {
		var errResp struct {
			Detail string `json:"detail"`
		}
		_ = json.Unmarshal(respBody, &errResp)
		if errResp.Detail != "" {
			return nil, fmt.Errorf("funasr api error (%d): %s", resp.StatusCode, errResp.Detail)
		}
		return nil, fmt.Errorf("funasr api error (%d): %s", resp.StatusCode, string(respBody))
	}

	var result TranscriptionResult
	if err := json.Unmarshal(respBody, &result); err != nil {
		return nil, fmt.Errorf("parse funasr response: %w", err)
	}
	if result.Text == "" {
		return nil, fmt.Errorf("funasr returned empty text")
	}
	if language != "" {
		result.Language = language
	}
	if len(result.Segments) == 0 {
		result.Segments = []Segment{{ID: 0, Start: 0, End: 0, Text: result.Text}}
	}
	return &result, nil
}

func (c *Client) TranscribeChunks(ctx context.Context, chunkPaths []string, language string) (*TranscriptionResult, error) {
	merged := &TranscriptionResult{Segments: []Segment{}}
	timeOffset := 0.0
	segID := 0

	for _, chunkPath := range chunkPaths {
		part, err := c.Transcribe(ctx, chunkPath, language)
		if err != nil {
			return nil, fmt.Errorf("transcribe chunk %s: %w", filepath.Base(chunkPath), err)
		}

		merged.Text += part.Text
		if merged.Language == "" {
			merged.Language = part.Language
		}

		for _, seg := range part.Segments {
			merged.Segments = append(merged.Segments, Segment{
				ID:    segID,
				Start: seg.Start + timeOffset,
				End:   seg.End + timeOffset,
				Text:  seg.Text,
			})
			segID++
		}

		if len(part.Segments) > 0 {
			last := part.Segments[len(part.Segments)-1]
			timeOffset += last.End
		}
	}

	return merged, nil
}

func (r *TranscriptionResult) SegmentsJSON() (string, error) {
	data, err := json.Marshal(r.Segments)
	if err != nil {
		return "", err
	}
	return string(data), nil
}
