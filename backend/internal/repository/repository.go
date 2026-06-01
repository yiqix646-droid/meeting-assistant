package repository

import (
	"meeting-assistant/internal/model"

	"gorm.io/gorm"
)

type Repository struct {
	db *gorm.DB
}

func New(db *gorm.DB) *Repository {
	return &Repository{db: db}
}

func (r *Repository) DB() *gorm.DB {
	return r.db
}

func (r *Repository) AutoMigrate() error {
	return r.db.AutoMigrate(
		&model.Meeting{},
		&model.MediaFile{},
		&model.Transcript{},
		&model.Minutes{},
		&model.ActionItem{},
		&model.ProcessingJob{},
	)
}

func (r *Repository) CreateMeeting(m *model.Meeting) error {
	return r.db.Create(m).Error
}

func (r *Repository) GetMeeting(id int64) (*model.Meeting, error) {
	var m model.Meeting
	err := r.db.Preload("MediaFiles").Preload("Transcript").Preload("Minutes").
		Preload("ActionItems").Preload("Jobs").
		First(&m, id).Error
	if err != nil {
		return nil, err
	}
	return &m, nil
}

type MeetingListParams struct {
	Page     int
	PageSize int
	Status   string
	Keyword  string
}

func (r *Repository) ListMeetings(p MeetingListParams) ([]model.Meeting, int64, error) {
	var meetings []model.Meeting
	var total int64

	q := r.db.Model(&model.Meeting{})
	if p.Status != "" {
		q = q.Where("status = ?", p.Status)
	}
	if p.Keyword != "" {
		q = q.Where("title LIKE ?", "%"+p.Keyword+"%")
	}
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	offset := (p.Page - 1) * p.PageSize
	err := q.Order("created_at DESC").Offset(offset).Limit(p.PageSize).Find(&meetings).Error
	return meetings, total, err
}

func (r *Repository) UpdateMeeting(m *model.Meeting) error {
	return r.db.Save(m).Error
}

func (r *Repository) DeleteMeeting(id int64) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("meeting_id = ?", id).Delete(&model.ProcessingJob{}).Error; err != nil {
			return err
		}
		if err := tx.Where("meeting_id = ?", id).Delete(&model.ActionItem{}).Error; err != nil {
			return err
		}
		if err := tx.Where("meeting_id = ?", id).Delete(&model.Minutes{}).Error; err != nil {
			return err
		}
		if err := tx.Where("meeting_id = ?", id).Delete(&model.Transcript{}).Error; err != nil {
			return err
		}
		if err := tx.Where("meeting_id = ?", id).Delete(&model.MediaFile{}).Error; err != nil {
			return err
		}
		return tx.Delete(&model.Meeting{}, id).Error
	})
}

func (r *Repository) CreateMediaFile(f *model.MediaFile) error {
	return r.db.Create(f).Error
}

func (r *Repository) GetMediaFilesByMeeting(meetingID int64) ([]model.MediaFile, error) {
	var files []model.MediaFile
	err := r.db.Where("meeting_id = ?", meetingID).Find(&files).Error
	return files, err
}

func (r *Repository) CreateJob(j *model.ProcessingJob) error {
	return r.db.Create(j).Error
}

func (r *Repository) GetPendingJobs(limit int) ([]model.ProcessingJob, error) {
	var jobs []model.ProcessingJob
	err := r.db.Where("status = ?", model.JobStatusPending).
		Order("created_at ASC").Limit(limit * 10).Find(&jobs).Error
	if err != nil {
		return nil, err
	}

	var ready []model.ProcessingJob
	for _, job := range jobs {
		if r.isJobReady(&job) {
			ready = append(ready, job)
			if len(ready) >= limit {
				break
			}
		}
	}
	return ready, nil
}

func (r *Repository) isJobReady(job *model.ProcessingJob) bool {
	prereq := map[model.JobType]model.JobType{
		model.JobTypeTranscribe:     model.JobTypeExtractAudio,
		model.JobTypeExtractActions: model.JobTypeTranscribe,
	}

	required, hasPrereq := prereq[job.JobType]
	if !hasPrereq {
		return true
	}

	var prereqJob model.ProcessingJob
	err := r.db.Where("meeting_id = ? AND job_type = ?", job.MeetingID, required).
		Order("created_at DESC").First(&prereqJob).Error
	if err != nil {
		return false
	}
	return prereqJob.Status == model.JobStatusDone
}

func (r *Repository) UpdateJob(j *model.ProcessingJob) error {
	return r.db.Save(j).Error
}

func (r *Repository) GetJobsByMeeting(meetingID int64) ([]model.ProcessingJob, error) {
	var jobs []model.ProcessingJob
	err := r.db.Where("meeting_id = ?", meetingID).Order("created_at ASC").Find(&jobs).Error
	return jobs, err
}

func (r *Repository) CreateTranscript(t *model.Transcript) error {
	return r.db.Create(t).Error
}

func (r *Repository) UpsertTranscript(t *model.Transcript) error {
	var existing model.Transcript
	err := r.db.Where("meeting_id = ?", t.MeetingID).First(&existing).Error
	if err == gorm.ErrRecordNotFound {
		return r.db.Create(t).Error
	}
	if err != nil {
		return err
	}
	t.ID = existing.ID
	return r.db.Save(t).Error
}

func (r *Repository) CreateMinutes(m *model.Minutes) error {
	return r.db.Create(m).Error
}

func (r *Repository) UpsertMinutes(m *model.Minutes) error {
	var existing model.Minutes
	err := r.db.Where("meeting_id = ?", m.MeetingID).First(&existing).Error
	if err == gorm.ErrRecordNotFound {
		return r.db.Create(m).Error
	}
	if err != nil {
		return err
	}
	m.ID = existing.ID
	m.Version = existing.Version + 1
	return r.db.Save(m).Error
}

func (r *Repository) UpdateMinutes(m *model.Minutes) error {
	return r.db.Save(m).Error
}

func (r *Repository) GetMinutesByMeeting(meetingID int64) (*model.Minutes, error) {
	var m model.Minutes
	err := r.db.Where("meeting_id = ?", meetingID).First(&m).Error
	if err != nil {
		return nil, err
	}
	return &m, nil
}

func (r *Repository) CreateActionItems(items []model.ActionItem) error {
	if len(items) == 0 {
		return nil
	}
	return r.db.Create(&items).Error
}

func (r *Repository) DeleteActionItemsByMeeting(meetingID int64) error {
	return r.db.Where("meeting_id = ?", meetingID).Delete(&model.ActionItem{}).Error
}

func (r *Repository) ListActionItems(status string, page, pageSize int) ([]model.ActionItem, int64, error) {
	var items []model.ActionItem
	var total int64

	q := r.db.Model(&model.ActionItem{}).Preload("Meeting")
	if status != "" {
		q = q.Where("status = ?", status)
	}
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	offset := (page - 1) * pageSize
	err := q.Order("created_at DESC").Offset(offset).Limit(pageSize).Find(&items).Error
	return items, total, err
}

func (r *Repository) GetActionItem(id int64) (*model.ActionItem, error) {
	var item model.ActionItem
	err := r.db.Preload("Meeting").First(&item, id).Error
	if err != nil {
		return nil, err
	}
	return &item, nil
}

func (r *Repository) UpdateActionItem(item *model.ActionItem) error {
	return r.db.Save(item).Error
}
