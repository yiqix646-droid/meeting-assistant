package model

import (
	"time"
)

type MeetingStatus string

const (
	MeetingStatusDraft      MeetingStatus = "draft"
	MeetingStatusProcessing MeetingStatus = "processing"
	MeetingStatusDone       MeetingStatus = "done"
	MeetingStatusFailed     MeetingStatus = "failed"
)

type SourceType string

const (
	SourceTypeAudio SourceType = "audio"
	SourceTypeVideo SourceType = "video"
)

type FileType string

const (
	FileTypeOriginal FileType = "original"
	FileTypeAudio    FileType = "audio"
)

type JobType string

const (
	JobTypeExtractAudio  JobType = "extract_audio"
	JobTypeTranscribe    JobType = "transcribe"
	JobTypeExtractActions JobType = "extract_actions"
)

type JobStatus string

const (
	JobStatusPending JobStatus = "pending"
	JobStatusRunning JobStatus = "running"
	JobStatusDone    JobStatus = "done"
	JobStatusFailed  JobStatus = "failed"
)

type ActionItemStatus string

const (
	ActionItemStatusOpen       ActionItemStatus = "open"
	ActionItemStatusInProgress ActionItemStatus = "in_progress"
	ActionItemStatusDone       ActionItemStatus = "done"
	ActionItemStatusCancelled  ActionItemStatus = "cancelled"
)

type Priority string

const (
	PriorityLow    Priority = "low"
	PriorityMedium Priority = "medium"
	PriorityHigh   Priority = "high"
)

type Meeting struct {
	ID          int64         `gorm:"primaryKey;autoIncrement" json:"id"`
	Title       string        `gorm:"size:500;not null" json:"title"`
	Description string        `gorm:"type:nvarchar(max)" json:"description"`
	Status      MeetingStatus `gorm:"size:50;not null;default:draft;index" json:"status"`
	SourceType  SourceType    `gorm:"size:50;not null" json:"source_type"`
	DurationSec *int          `json:"duration_sec"`
	Language    string        `gorm:"size:20;default:zh" json:"language"`
	CreatedAt   time.Time     `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt   time.Time     `gorm:"autoUpdateTime" json:"updated_at"`

	MediaFiles  []MediaFile   `gorm:"foreignKey:MeetingID" json:"media_files,omitempty"`
	Transcript  *Transcript   `gorm:"foreignKey:MeetingID" json:"transcript,omitempty"`
	Minutes     *Minutes      `gorm:"foreignKey:MeetingID" json:"minutes,omitempty"`
	ActionItems []ActionItem  `gorm:"foreignKey:MeetingID" json:"action_items,omitempty"`
	Jobs        []ProcessingJob `gorm:"foreignKey:MeetingID" json:"jobs,omitempty"`
}

func (Meeting) TableName() string { return "meetings" }

type MediaFile struct {
	ID        int64      `gorm:"primaryKey;autoIncrement" json:"id"`
	MeetingID int64      `gorm:"not null;index" json:"meeting_id"`
	FileType  FileType   `gorm:"size:50;not null" json:"file_type"`
	FilePath  string     `gorm:"size:1000;not null" json:"file_path"`
	FileSize  int64      `json:"file_size"`
	MimeType  string     `gorm:"size:200" json:"mime_type"`
	CreatedAt time.Time  `gorm:"autoCreateTime" json:"created_at"`
}

func (MediaFile) TableName() string { return "media_files" }

type Transcript struct {
	ID           int64     `gorm:"primaryKey;autoIncrement" json:"id"`
	MeetingID    int64     `gorm:"not null;uniqueIndex" json:"meeting_id"`
	FullText     string    `gorm:"type:nvarchar(max)" json:"full_text"`
	SegmentsJSON string    `gorm:"type:nvarchar(max)" json:"segments_json"`
	Provider     string    `gorm:"size:100;default:whisper" json:"provider"`
	CreatedAt    time.Time `gorm:"autoCreateTime" json:"created_at"`
}

func (Transcript) TableName() string { return "transcripts" }

type Minutes struct {
	ID             int64     `gorm:"primaryKey;autoIncrement" json:"id"`
	MeetingID      int64     `gorm:"not null;uniqueIndex" json:"meeting_id"`
	Summary        string    `gorm:"type:nvarchar(max)" json:"summary"`
	TopicsJSON     string    `gorm:"type:nvarchar(max)" json:"topics_json"`
	DecisionsJSON  string    `gorm:"type:nvarchar(max)" json:"decisions_json"`
	RawLLMResponse string    `gorm:"type:nvarchar(max)" json:"raw_llm_response"`
	Version        int       `gorm:"default:1" json:"version"`
	IsFinal        bool      `gorm:"default:false" json:"is_final"`
	CreatedAt      time.Time `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt      time.Time `gorm:"autoUpdateTime" json:"updated_at"`
}

func (Minutes) TableName() string { return "minutes" }

type ActionItem struct {
	ID          int64            `gorm:"primaryKey;autoIncrement" json:"id"`
	MeetingID   int64            `gorm:"not null;index" json:"meeting_id"`
	Title       string           `gorm:"size:500;not null" json:"title"`
	Description string           `gorm:"type:nvarchar(max)" json:"description"`
	Assignee    string           `gorm:"size:200" json:"assignee"`
	DueDate     *time.Time       `json:"due_date"`
	Priority    Priority         `gorm:"size:20;default:medium" json:"priority"`
	Status      ActionItemStatus `gorm:"size:50;default:open;index" json:"status"`
	SourceQuote string           `gorm:"type:nvarchar(max)" json:"source_quote"`
	CreatedAt   time.Time        `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt   time.Time        `gorm:"autoUpdateTime" json:"updated_at"`

	Meeting *Meeting `gorm:"foreignKey:MeetingID" json:"meeting,omitempty"`
}

func (ActionItem) TableName() string { return "action_items" }

type ProcessingJob struct {
	ID           int64      `gorm:"primaryKey;autoIncrement" json:"id"`
	MeetingID    int64      `gorm:"not null;index" json:"meeting_id"`
	JobType      JobType    `gorm:"size:50;not null" json:"job_type"`
	Status       JobStatus  `gorm:"size:50;not null;default:pending;index" json:"status"`
	ErrorMessage string     `gorm:"type:nvarchar(max)" json:"error_message"`
	RetryCount   int        `gorm:"default:0" json:"retry_count"`
	StartedAt    *time.Time `json:"started_at"`
	FinishedAt   *time.Time `json:"finished_at"`
	CreatedAt    time.Time  `gorm:"autoCreateTime" json:"created_at"`
}

func (ProcessingJob) TableName() string { return "processing_jobs" }
