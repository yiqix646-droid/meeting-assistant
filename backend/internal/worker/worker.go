package worker

import (
	"context"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"
	"time"

	"meeting-assistant/internal/config"
	"meeting-assistant/internal/model"
	"meeting-assistant/internal/pkg/ffmpeg"
	"meeting-assistant/internal/pkg/qwen"
	"meeting-assistant/internal/pkg/funasr"
	"meeting-assistant/internal/repository"
)

const (
	splitTargetBytes = 20 * 1024 * 1024
	splitMaxBytes    = 25 * 1024 * 1024
)

type Worker struct {
	repo    *repository.Repository
	cfg     *config.Config
	ffmpeg  *ffmpeg.Client
	funasr *funasr.Client
	qwen    *qwen.Client
	stopCh  chan struct{}
}

func New(repo *repository.Repository, cfg *config.Config) *Worker {
	w := &Worker{
		repo:   repo,
		cfg:    cfg,
		ffmpeg: ffmpeg.New(cfg.FFmpegPath),
		stopCh: make(chan struct{}),
	}
	w.funasr = funasr.New(funasr.Config{
		APIURL:     cfg.FunASRAPIURL,
		BatchSizeS: cfg.FunASRBatchSizeS,
	})
	if cfg.DashScopeAPIKey != "" {
		w.qwen = qwen.New(cfg.DashScopeAPIKey, cfg.QwenBaseURL, cfg.QwenModel)
	}
	return w
}

func (w *Worker) Start() {
	go w.loop()
	log.Println("worker started")
}

func (w *Worker) Stop() {
	close(w.stopCh)
}

func (w *Worker) loop() {
	ticker := time.NewTicker(2 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-w.stopCh:
			return
		case <-ticker.C:
			w.processNext()
		}
	}
}

func (w *Worker) processNext() {
	jobs, err := w.repo.GetPendingJobs(1)
	if err != nil || len(jobs) == 0 {
		return
	}

	job := jobs[0]
	now := time.Now()
	job.Status = model.JobStatusRunning
	job.StartedAt = &now
	if err := w.repo.UpdateJob(&job); err != nil {
		log.Printf("update job status: %v", err)
		return
	}

	var processErr error
	switch job.JobType {
	case model.JobTypeExtractAudio:
		processErr = w.handleExtractAudio(&job)
	case model.JobTypeTranscribe:
		processErr = w.handleTranscribe(&job)
	case model.JobTypeExtractActions:
		processErr = w.handleExtractActions(&job)
	default:
		processErr = fmt.Errorf("unknown job type: %s", job.JobType)
	}

	finished := time.Now()
	job.FinishedAt = &finished

	if processErr != nil {
		log.Printf("job %d (%s) failed: %v", job.ID, job.JobType, processErr)
		job.Status = model.JobStatusFailed
		job.ErrorMessage = processErr.Error()
		job.RetryCount++
		_ = w.repo.UpdateJob(&job)
		w.failMeeting(job.MeetingID, processErr.Error())
		return
	}

	job.Status = model.JobStatusDone
	job.ErrorMessage = ""
	if err := w.repo.UpdateJob(&job); err != nil {
		log.Printf("update job done: %v", err)
		return
	}

	w.checkMeetingComplete(job.MeetingID)
}

func (w *Worker) handleExtractAudio(job *model.ProcessingJob) error {
	meeting, err := w.repo.GetMeeting(job.MeetingID)
	if err != nil {
		return err
	}

	var originalFile *model.MediaFile
	for i := range meeting.MediaFiles {
		if meeting.MediaFiles[i].FileType == model.FileTypeOriginal {
			originalFile = &meeting.MediaFiles[i]
			break
		}
	}
	if originalFile == nil {
		return fmt.Errorf("original file not found")
	}

	if meeting.SourceType == model.SourceTypeAudio {
		// Audio files: mark as done, transcribe will use original
		return nil
	}

	audioDir := filepath.Join(w.cfg.StoragePath, "audio", fmt.Sprintf("%d", meeting.ID))
	audioPath, err := w.ffmpeg.ExtractAudio(originalFile.FilePath, audioDir)
	if err != nil {
		return err
	}

	info, err := os.Stat(audioPath)
	if err != nil {
		return err
	}

	mediaFile := &model.MediaFile{
		MeetingID: meeting.ID,
		FileType:  model.FileTypeAudio,
		FilePath:  audioPath,
		FileSize:  info.Size(),
		MimeType:  "audio/wav",
	}
	return w.repo.CreateMediaFile(mediaFile)
}

func (w *Worker) handleTranscribe(job *model.ProcessingJob) error {
	if w.funasr == nil {
		return fmt.Errorf("FunASR 未配置，请在 .env 中设置 FUNASR_API_URL")
	}
	if err := w.ffmpeg.Available(); err != nil {
		return err
	}

	meeting, err := w.repo.GetMeeting(job.MeetingID)
	if err != nil {
		return err
	}

	audioPath, err := w.resolveAudioPath(meeting)
	if err != nil {
		return err
	}

	ctx := context.Background()
	workDir := filepath.Join(w.cfg.StoragePath, "audio", fmt.Sprintf("%d", meeting.ID))

	normalizedPath, err := w.ffmpeg.NormalizeAudio(audioPath, workDir)
	if err != nil {
		return err
	}

	info, err := os.Stat(normalizedPath)
	if err != nil {
		return err
	}

	var result *funasr.TranscriptionResult
	if info.Size() > splitMaxBytes {
		chunkDir := filepath.Join(workDir, "chunks")
		_ = os.RemoveAll(chunkDir)
		chunks, err := w.ffmpeg.SplitAudioForWhisper(normalizedPath, chunkDir, splitTargetBytes)
		if err != nil {
			return err
		}
		result, err = w.funasr.TranscribeChunks(ctx, chunks, meeting.Language)
		if err != nil {
			return err
		}
	} else {
		result, err = w.funasr.Transcribe(ctx, normalizedPath, meeting.Language)
		if err != nil {
			return err
		}
	}

	segmentsJSON, err := result.SegmentsJSON()
	if err != nil {
		return err
	}

	transcript := &model.Transcript{
		MeetingID:    meeting.ID,
		FullText:     result.Text,
		SegmentsJSON: segmentsJSON,
		Provider:     "funasr",
	}
	return w.repo.UpsertTranscript(transcript)
}

func (w *Worker) handleExtractActions(job *model.ProcessingJob) error {
	if w.qwen == nil {
		return fmt.Errorf("DASHSCOPE_API_KEY not configured")
	}

	meeting, err := w.repo.GetMeeting(job.MeetingID)
	if err != nil {
		return err
	}
	if meeting.Transcript == nil || meeting.Transcript.FullText == "" {
		return fmt.Errorf("transcript not available")
	}

	ctx := context.Background()
	extraction, raw, err := w.qwen.Extract(ctx, meeting.Transcript.FullText, meeting.Title)
	if err != nil {
		return err
	}

	topicsJSON, err := extraction.TopicsJSON()
	if err != nil {
		return err
	}
	decisionsJSON, err := extraction.DecisionsJSON()
	if err != nil {
		return err
	}

	minutes := &model.Minutes{
		MeetingID:      meeting.ID,
		Summary:        extraction.Summary,
		TopicsJSON:     topicsJSON,
		DecisionsJSON:  decisionsJSON,
		RawLLMResponse: raw,
		Version:        1,
		IsFinal:        false,
	}
	if err := w.repo.UpsertMinutes(minutes); err != nil {
		return err
	}

	if err := w.repo.DeleteActionItemsByMeeting(meeting.ID); err != nil {
		return err
	}

	var actionItems []model.ActionItem
	for _, ai := range extraction.ActionItems {
		item := model.ActionItem{
			MeetingID:   meeting.ID,
			Title:       ai.Title,
			Description: ai.Description,
			Assignee:    ai.Assignee,
			Priority:    parsePriority(ai.Priority),
			Status:      model.ActionItemStatusOpen,
			SourceQuote: ai.SourceQuote,
		}
		if ai.DueDate != "" && !strings.EqualFold(ai.DueDate, "null") {
			if t, err := time.Parse("2006-01-02", ai.DueDate); err == nil {
				item.DueDate = &t
			}
		}
		actionItems = append(actionItems, item)
	}

	return w.repo.CreateActionItems(actionItems)
}

func (w *Worker) resolveAudioPath(meeting *model.Meeting) (string, error) {
	for _, f := range meeting.MediaFiles {
		if f.FileType == model.FileTypeAudio {
			return f.FilePath, nil
		}
	}
	for _, f := range meeting.MediaFiles {
		if f.FileType == model.FileTypeOriginal {
			return f.FilePath, nil
		}
	}
	return "", fmt.Errorf("no audio file found for meeting %d", meeting.ID)
}

func parsePriority(p string) model.Priority {
	switch strings.ToLower(p) {
	case "high":
		return model.PriorityHigh
	case "low":
		return model.PriorityLow
	default:
		return model.PriorityMedium
	}
}

func (w *Worker) failMeeting(meetingID int64, errMsg string) {
	meeting, err := w.repo.GetMeeting(meetingID)
	if err != nil {
		return
	}
	meeting.Status = model.MeetingStatusFailed
	_ = w.repo.UpdateMeeting(meeting)
}

func (w *Worker) checkMeetingComplete(meetingID int64) {
	jobs, err := w.repo.GetJobsByMeeting(meetingID)
	if err != nil {
		return
	}

	// Only check the original 3-job pipeline jobs (not reprocess extras)
	requiredTypes := map[model.JobType]bool{
		model.JobTypeExtractAudio:   false,
		model.JobTypeTranscribe:     false,
		model.JobTypeExtractActions: false,
	}

	for _, job := range jobs {
		if _, ok := requiredTypes[job.JobType]; ok {
			if job.Status == model.JobStatusDone {
				requiredTypes[job.JobType] = true
			} else if job.Status == model.JobStatusFailed {
				return
			}
		}
	}

	allDone := true
	for _, done := range requiredTypes {
		if !done {
			allDone = false
			break
		}
	}

	if !allDone {
		return
	}

	meeting, err := w.repo.GetMeeting(meetingID)
	if err != nil {
		return
	}
	meeting.Status = model.MeetingStatusDone
	_ = w.repo.UpdateMeeting(meeting)
}
