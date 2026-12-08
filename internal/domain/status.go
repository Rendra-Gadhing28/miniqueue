package domain

// JobStatus merepresentasikan status siklus hidup job (PRD 3.1).
type JobStatus string

const (
	StatusWaiting   JobStatus = "waiting"
	StatusDelayed   JobStatus = "delayed"
	StatusActive    JobStatus = "active"
	StatusCompleted JobStatus = "completed"
	StatusDead      JobStatus = "dead"
)

// IsValid memeriksa apakah status termasuk salah satu dari 5 status resmi.
// TODO (Langkah 1): Implementasikan pengecekan status valid.
func (s JobStatus) IsValid() bool {
	panic("TODO: implement JobStatus.IsValid()")
}
