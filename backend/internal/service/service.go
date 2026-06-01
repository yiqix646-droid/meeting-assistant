package service

import (
	"fmt"
	"io"
	"mime/multipart"
	"os"
	"path/filepath"
	"strings"
	"time"

	"meeting-assistant/internal/config"
	"meeting-assistant/internal/model"
	"meeting-assistant/internal/pkg/ffmpeg"
	"meeting-assistant/internal/repository"
)

type Service struct {
	repo   *repository.Repository
	cfg    *config.Config
	ffmpeg *ffmpeg.Client
}

func New(repo *repository.Repository, cfg *config.Config) *Service {
	return &Service{
		repo:   repo,
		cfg:    cfg,
		ffmpeg: ffmpeg.New(cfg.FFmpegPath),
	}
}

type CreateMeetingInput struct {
	Title       string
	Description string
	Language    string
	File        *multipart.FileHeader
}

func (s *Service) CreateMeeting(input CreateMeetingInput) (*model.Meeting, error) {
	if input.File == nil {
		return nil, fmt.Errorf("file is required")
	}

	mimeType := input.File.Header.Get("Content-Type")
	sourceType := model.SourceTypeAudio
	if s.ffmpeg.IsVideo(mimeType) {
		sourceType = model.SourceTypeVideo
	} else if !s.ffmpeg.IsAudio(mimeType) {
		ext := strings.ToLower(filepath.Ext(input.File.Filename))
		switch ext {
		case ".mp4", ".mov", ".avi", ".mkv", ".webm":
			sourceType = model.SourceTypeVideo
		case ".mp3", ".wav", ".m4a", ".aac", ".ogg", ".flac":
			sourceType = model.SourceTypeAudio
		default:
			return nil, fmt.Errorf("unsupported file type: %s", ext)
		}
	}

	lang := input.Language
	if lang == "" {
		lang = "zh"
	}

	meeting := &model.Meeting{
		Title:       input.Title,
		Description: input.Description,
		Status:      model.MeetingStatusProcessing,
		SourceType:  sourceType,
		Language:    lang,
	}

	if err := s.repo.CreateMeeting(meeting); err != nil {
		return nil, err
	}

	uploadDir := filepath.Join(s.cfg.StoragePath, "uploads", fmt.Sprintf("%d", meeting.ID))
	if err := os.MkdirAll(uploadDir, 0755); err != nil {
		return nil, err
	}

	destPath := filepath.Join(uploadDir, input.File.Filename)
	if err := saveUploadedFile(input.File, destPath); err != nil {
		return nil, err
	}

	mediaFile := &model.MediaFile{
		MeetingID: meeting.ID,
		FileType:  model.FileTypeOriginal,
		FilePath:  destPath,
		FileSize:  input.File.Size,
		MimeType:  mimeType,
	}
	if err := s.repo.CreateMediaFile(mediaFile); err != nil {
		return nil, err
	}

	jobs := []model.ProcessingJob{
		{MeetingID: meeting.ID, JobType: model.JobTypeExtractAudio, Status: model.JobStatusPending},
		{MeetingID: meeting.ID, JobType: model.JobTypeTranscribe, Status: model.JobStatusPending},
		{MeetingID: meeting.ID, JobType: model.JobTypeExtractActions, Status: model.JobStatusPending},
	}
	for i := range jobs {
		if err := s.repo.CreateJob(&jobs[i]); err != nil {
			return nil, err
		}
	}

	return meeting, nil
}

func saveUploadedFile(file *multipart.FileHeader, dest string) error {
	src, err := file.Open()
	if err != nil {
		return err
	}
	defer src.Close()

	dst, err := os.Create(dest)
	if err != nil {
		return err
	}
	defer dst.Close()

	_, err = io.Copy(dst, src)
	return err
}

func (s *Service) ListMeetings(page, pageSize int, status, keyword string) ([]model.Meeting, int64, error) {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}
	return s.repo.ListMeetings(repository.MeetingListParams{
		Page: page, PageSize: pageSize, Status: status, Keyword: keyword,
	})
}

func (s *Service) GetMeeting(id int64) (*model.Meeting, error) {
	return s.repo.GetMeeting(id)
}

func (s *Service) DeleteMeeting(id int64) error {
	meeting, err := s.repo.GetMeeting(id)
	if err != nil {
		return err
	}

	for _, f := range meeting.MediaFiles {
		_ = os.Remove(f.FilePath)
	}
	uploadDir := filepath.Join(s.cfg.StoragePath, "uploads", fmt.Sprintf("%d", id))
	audioDir := filepath.Join(s.cfg.StoragePath, "audio", fmt.Sprintf("%d", id))
	_ = os.RemoveAll(uploadDir)
	_ = os.RemoveAll(audioDir)

	return s.repo.DeleteMeeting(id)
}

type MeetingStatusResponse struct {
	MeetingID    int64              `json:"meeting_id"`
	Status       model.MeetingStatus `json:"status"`
	CurrentStep  string             `json:"current_step"`
	Progress     int                `json:"progress"`
	Jobs         []model.ProcessingJob `json:"jobs"`
	ErrorMessage string             `json:"error_message,omitempty"`
}

func (s *Service) GetMeetingStatus(id int64) (*MeetingStatusResponse, error) {
	meeting, err := s.repo.GetMeeting(id)
	if err != nil {
		return nil, err
	}

	jobs, err := s.repo.GetJobsByMeeting(id)
	if err != nil {
		return nil, err
	}

	resp := &MeetingStatusResponse{
		MeetingID: meeting.ID,
		Status:    meeting.Status,
		Jobs:      jobs,
	}

	doneCount := 0
	currentStep := "等待处理"
	var errMsg string

	stepNames := map[model.JobType]string{
		model.JobTypeExtractAudio:   "抽取音频",
		model.JobTypeTranscribe:     "语音转写",
		model.JobTypeExtractActions: "生成纪要",
	}

	for _, job := range jobs {
		switch job.Status {
		case model.JobStatusDone:
			doneCount++
		case model.JobStatusRunning:
			currentStep = stepNames[job.JobType]
		case model.JobStatusFailed:
			errMsg = job.ErrorMessage
		}
	}

	resp.CurrentStep = currentStep
	resp.Progress = doneCount * 100 / len(jobs)
	if meeting.Status == model.MeetingStatusDone {
		resp.Progress = 100
		resp.CurrentStep = "完成"
	}
	resp.ErrorMessage = errMsg

	return resp, nil
}

type UpdateMinutesInput struct {
	Summary       string `json:"summary"`
	TopicsJSON    string `json:"topics_json"`
	DecisionsJSON string `json:"decisions_json"`
	IsFinal       bool   `json:"is_final"`
}

func (s *Service) UpdateMinutes(meetingID int64, input UpdateMinutesInput) (*model.Minutes, error) {
	minutes, err := s.repo.GetMinutesByMeeting(meetingID)
	if err != nil {
		return nil, fmt.Errorf("minutes not found")
	}

	minutes.Summary = input.Summary
	if input.TopicsJSON != "" {
		minutes.TopicsJSON = input.TopicsJSON
	}
	if input.DecisionsJSON != "" {
		minutes.DecisionsJSON = input.DecisionsJSON
	}
	minutes.IsFinal = input.IsFinal
	minutes.UpdatedAt = time.Now()

	if err := s.repo.UpdateMinutes(minutes); err != nil {
		return nil, err
	}
	return minutes, nil
}

type UpdateActionItemInput struct {
	Title       *string                `json:"title"`
	Description *string                `json:"description"`
	Assignee    *string                `json:"assignee"`
	DueDate     *string                `json:"due_date"`
	Priority    *model.Priority        `json:"priority"`
	Status      *model.ActionItemStatus `json:"status"`
}

func (s *Service) ListActionItems(status string, page, pageSize int) ([]model.ActionItem, int64, error) {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}
	return s.repo.ListActionItems(status, page, pageSize)
}

func (s *Service) UpdateActionItem(id int64, input UpdateActionItemInput) (*model.ActionItem, error) {
	item, err := s.repo.GetActionItem(id)
	if err != nil {
		return nil, err
	}

	if input.Title != nil {
		item.Title = *input.Title
	}
	if input.Description != nil {
		item.Description = *input.Description
	}
	if input.Assignee != nil {
		item.Assignee = *input.Assignee
	}
	if input.DueDate != nil && *input.DueDate != "" {
		t, err := time.Parse("2006-01-02", *input.DueDate)
		if err == nil {
			item.DueDate = &t
		}
	}
	if input.Priority != nil {
		item.Priority = *input.Priority
	}
	if input.Status != nil {
		item.Status = *input.Status
	}
	item.UpdatedAt = time.Now()

	if err := s.repo.UpdateActionItem(item); err != nil {
		return nil, err
	}
	return item, nil
}

func (s *Service) Reprocess(meetingID int64) error {
	meeting, err := s.repo.GetMeeting(meetingID)
	if err != nil {
		return err
	}
	if meeting.Transcript == nil || meeting.Transcript.FullText == "" {
		return fmt.Errorf("no transcript available for reprocessing")
	}

	meeting.Status = model.MeetingStatusProcessing
	if err := s.repo.UpdateMeeting(meeting); err != nil {
		return err
	}

	job := &model.ProcessingJob{
		MeetingID: meetingID,
		JobType:   model.JobTypeExtractActions,
		Status:    model.JobStatusPending,
	}
	return s.repo.CreateJob(job)
}

func (s *Service) Repo() *repository.Repository {
	return s.repo
}

func (s *Service) Config() *config.Config {
	return s.cfg
}
