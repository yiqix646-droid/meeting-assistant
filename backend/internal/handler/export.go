package handler

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"meeting-assistant/internal/model"

	"github.com/gin-gonic/gin"
)

func (h *Handler) ExportMinutes(c *gin.Context) {
	id, err := parseID(c)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}

	format := c.DefaultQuery("format", "markdown")
	meeting, err := h.svc.GetMeeting(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "meeting not found"})
		return
	}

	if meeting.Minutes == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "minutes not found"})
		return
	}

	var content string
	filename := fmt.Sprintf("meeting_%d", id)

	switch format {
	case "text":
		content = buildTextExport(meeting.Title, meeting.Minutes, meeting.ActionItems)
		filename += ".txt"
		c.Header("Content-Type", "text/plain; charset=utf-8")
	default:
		content = buildMarkdownExport(meeting.Title, meeting.Minutes, meeting.ActionItems)
		filename += ".md"
		c.Header("Content-Type", "text/markdown; charset=utf-8")
	}

	c.Header("Content-Disposition", fmt.Sprintf("attachment; filename=%s", filename))
	c.String(http.StatusOK, content)
}

func buildMarkdownExport(title string, minutes *model.Minutes, actionItems []model.ActionItem) string {
	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("# %s\n\n", title))
	sb.WriteString(fmt.Sprintf("> 导出时间：%s\n\n", time.Now().Format("2006-01-02 15:04:05")))
	sb.WriteString("## 摘要\n\n")
	sb.WriteString(minutes.Summary + "\n\n")

	sb.WriteString("## 议题\n\n")
	var topics []map[string]string
	_ = json.Unmarshal([]byte(minutes.TopicsJSON), &topics)
	for _, t := range topics {
		sb.WriteString(fmt.Sprintf("### %s\n\n%s\n\n", t["title"], t["content"]))
	}

	sb.WriteString("## 决议\n\n")
	var decisions []string
	_ = json.Unmarshal([]byte(minutes.DecisionsJSON), &decisions)
	for i, d := range decisions {
		sb.WriteString(fmt.Sprintf("%d. %s\n", i+1, d))
	}

	sb.WriteString("\n## 行动项\n\n")
	for i, item := range actionItems {
		sb.WriteString(fmt.Sprintf("%d. **%s**", i+1, item.Title))
		if item.Assignee != "" {
			sb.WriteString(fmt.Sprintf(" — 负责人：%s", item.Assignee))
		}
		if item.DueDate != nil {
			sb.WriteString(fmt.Sprintf(" — 截止：%s", item.DueDate.Format("2006-01-02")))
		}
		sb.WriteString(fmt.Sprintf(" [%s]\n", item.Status))
		if item.Description != "" {
			sb.WriteString(fmt.Sprintf("   %s\n", item.Description))
		}
	}

	return sb.String()
}

func buildTextExport(title string, minutes *model.Minutes, actionItems []model.ActionItem) string {
	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("会议：%s\n", title))
	sb.WriteString(strings.Repeat("=", 40) + "\n\n")
	sb.WriteString("【摘要】\n")
	sb.WriteString(minutes.Summary + "\n\n")
	sb.WriteString("【议题】\n")
	sb.WriteString(minutes.TopicsJSON + "\n\n")
	sb.WriteString("【决议】\n")
	sb.WriteString(minutes.DecisionsJSON + "\n\n")
	sb.WriteString("【行动项】\n")
	for i, item := range actionItems {
		sb.WriteString(fmt.Sprintf("%d. %s - %s [%s]\n", i+1, item.Title, item.Assignee, item.Status))
	}
	return sb.String()
}
