package qwen

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/sashabaranov/go-openai"
)

type Topic struct {
	Title   string `json:"title"`
	Content string `json:"content"`
}

type ExtractedActionItem struct {
	Title       string `json:"title"`
	Description string `json:"description"`
	Assignee    string `json:"assignee"`
	DueDate     string `json:"due_date"`
	Priority    string `json:"priority"`
	SourceQuote string `json:"source_quote"`
}

type ExtractionResult struct {
	Summary     string                `json:"summary"`
	Topics      []Topic               `json:"topics"`
	Decisions   []string              `json:"decisions"`
	ActionItems []ExtractedActionItem `json:"action_items"`
}

type Client struct {
	client *openai.Client
	model  string
}

func New(apiKey, baseURL, model string) *Client {
	cfg := openai.DefaultConfig(apiKey)
	cfg.BaseURL = baseURL
	return &Client{
		client: openai.NewClientWithConfig(cfg),
		model:  model,
	}
}

const systemPrompt = `你是一位专业的会议纪要助手。根据会议转写文本，提取结构化会议纪要。
请严格以 JSON 格式输出，不要包含任何其他文字或 markdown 代码块标记。
JSON 结构如下：
{
  "summary": "会议整体摘要（200字以内）",
  "topics": [{"title": "议题标题", "content": "讨论内容"}],
  "decisions": ["决议1", "决议2"],
  "action_items": [
    {
      "title": "行动项标题",
      "description": "具体说明",
      "assignee": "负责人姓名，无法确定则写待定",
      "due_date": "YYYY-MM-DD 或 null",
      "priority": "high 或 medium 或 low",
      "source_quote": "支持该行动项的原文引用"
    }
  ]
}`

func (c *Client) Extract(ctx context.Context, transcript string, meetingTitle string) (*ExtractionResult, string, error) {
	userPrompt := fmt.Sprintf("会议标题：%s\n\n以下是会议转写全文：\n\n%s", meetingTitle, transcript)

	resp, err := c.client.CreateChatCompletion(ctx, openai.ChatCompletionRequest{
		Model: c.model,
		Messages: []openai.ChatCompletionMessage{
			{Role: openai.ChatMessageRoleSystem, Content: systemPrompt},
			{Role: openai.ChatMessageRoleUser, Content: userPrompt},
		},
		Temperature: 0.3,
	})
	if err != nil {
		return nil, "", fmt.Errorf("qwen chat completion: %w", err)
	}

	if len(resp.Choices) == 0 {
		return nil, "", fmt.Errorf("empty response from qwen")
	}

	raw := resp.Choices[0].Message.Content
	raw = strings.TrimSpace(raw)
	raw = strings.TrimPrefix(raw, "```json")
	raw = strings.TrimPrefix(raw, "```")
	raw = strings.TrimSuffix(raw, "```")
	raw = strings.TrimSpace(raw)

	var result ExtractionResult
	if err := json.Unmarshal([]byte(raw), &result); err != nil {
		// retry once with explicit instruction
		retryResp, retryErr := c.client.CreateChatCompletion(ctx, openai.ChatCompletionRequest{
			Model: c.model,
			Messages: []openai.ChatCompletionMessage{
				{Role: openai.ChatMessageRoleSystem, Content: systemPrompt},
				{Role: openai.ChatMessageRoleUser, Content: userPrompt},
				{Role: openai.ChatMessageRoleAssistant, Content: raw},
				{Role: openai.ChatMessageRoleUser, Content: "请只输出合法的 JSON，不要包含其他内容。"},
			},
			Temperature: 0.1,
		})
		if retryErr != nil {
			return nil, raw, fmt.Errorf("parse json: %w, raw: %s", err, raw)
		}
		if len(retryResp.Choices) == 0 {
			return nil, raw, fmt.Errorf("parse json: %w", err)
		}
		raw = strings.TrimSpace(retryResp.Choices[0].Message.Content)
		raw = strings.TrimPrefix(raw, "```json")
		raw = strings.TrimPrefix(raw, "```")
		raw = strings.TrimSuffix(raw, "```")
		raw = strings.TrimSpace(raw)
		if err := json.Unmarshal([]byte(raw), &result); err != nil {
			return nil, raw, fmt.Errorf("parse json after retry: %w", err)
		}
	}

	return &result, raw, nil
}

func (r *ExtractionResult) TopicsJSON() (string, error) {
	data, err := json.Marshal(r.Topics)
	if err != nil {
		return "", err
	}
	return string(data), nil
}

func (r *ExtractionResult) DecisionsJSON() (string, error) {
	data, err := json.Marshal(r.Decisions)
	if err != nil {
		return "", err
	}
	return string(data), nil
}
