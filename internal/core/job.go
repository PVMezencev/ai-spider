package core

import "time"

// JobStatus — статус задачи парсинга.
type JobStatus string

const (
	JobPending  JobStatus = "pending"
	JobRunning  JobStatus = "running"
	JobDone     JobStatus = "done"
	JobFailed   JobStatus = "failed"
	JobBlocked  JobStatus = "blocked"
)

// Job — единица работы планировщика: парсинг одного URL/страницы источника.
type Job struct {
	ID         int64
	Source     string
	URL        string
	Page       int
	Options    map[string]any
	Status     JobStatus
	CreatedAt  time.Time
	FinishedAt *time.Time
	Error      string
}

// NewJob создаёт задачу в статусе pending.
func NewJob(source, url string, page int, options map[string]any) Job {
	return Job{
		Source:    source,
		URL:       url,
		Page:      page,
		Options:   options,
		Status:    JobPending,
		CreatedAt: time.Now().UTC(),
	}
}

// Finish переводит задачу в завершённое состояние.
func (j *Job) Finish(status JobStatus, errMsg string) {
	now := time.Now().UTC()
	j.FinishedAt = &now
	j.Status = status
	j.Error = errMsg
}
