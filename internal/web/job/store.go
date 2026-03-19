package job

import (
	"context"
	"sync"
	"time"

	"github.com/google/uuid"
	"magi/pkg/core"
)

// EventType identifies the kind of WebSocket broadcast event.
type EventType string

const (
	EventStarted   EventType = "started"
	EventComplete  EventType = "complete"
	EventError     EventType = "error"
	EventCancelled EventType = "cancelled"
)

// Event is a message broadcast to WebSocket subscribers.
type Event struct {
	Type   EventType          `json:"type"`
	Status string             `json:"status"`
	Result *core.EvaluationResult `json:"result,omitempty"`
	Error  string             `json:"error,omitempty"`
}

// Job tracks the lifecycle of one async evaluation.
type Job struct {
	ID        string                  `json:"id"`
	Status    core.EvaluationStatusType `json:"status"`
	CreatedAt time.Time               `json:"created_at"`
	Result    *core.EvaluationResult  `json:"result,omitempty"`
	Error     string                  `json:"error,omitempty"`

	cancel  context.CancelFunc
	mu      sync.RWMutex
	subsMu  sync.Mutex
	subs    []chan Event
}

// subscribe registers a channel to receive broadcast events.
// The caller must call the returned unsubscribe func when done.
func (j *Job) subscribe() (<-chan Event, func()) {
	ch := make(chan Event, 4)
	j.subsMu.Lock()
	j.subs = append(j.subs, ch)
	j.subsMu.Unlock()

	unsub := func() {
		j.subsMu.Lock()
		defer j.subsMu.Unlock()
		for i, s := range j.subs {
			if s == ch {
				j.subs = append(j.subs[:i], j.subs[i+1:]...)
				close(ch)
				return
			}
		}
	}
	return ch, unsub
}

// broadcast sends an event to all current subscribers (non-blocking).
func (j *Job) broadcast(e Event) {
	j.subsMu.Lock()
	defer j.subsMu.Unlock()
	for _, ch := range j.subs {
		select {
		case ch <- e:
		default: // drop if subscriber is slow
		}
	}
}

// Store manages the lifecycle of evaluation jobs.
type Store struct {
	orch core.Orchestrator
	jobs sync.Map // map[string]*Job
}

// NewStore creates a Store backed by orch.
func NewStore(orch core.Orchestrator) *Store {
	return &Store{orch: orch}
}

// Create starts an async evaluation job and returns it immediately.
func (s *Store) Create(ctx context.Context, req core.EvaluationRequest) *Job {
	jobCtx, cancel := context.WithCancel(ctx)

	j := &Job{
		ID:        uuid.New().String(),
		Status:    core.StatusPending,
		CreatedAt: time.Now(),
		cancel:    cancel,
	}
	s.jobs.Store(j.ID, j)

	go func() {
		j.mu.Lock()
		j.Status = core.StatusRunning
		j.mu.Unlock()
		j.broadcast(Event{Type: EventStarted, Status: string(core.StatusRunning)})

		result, err := s.orch.Evaluate(jobCtx, req)

		j.mu.Lock()
		if err != nil {
			if jobCtx.Err() != nil {
				j.Status = core.StatusCancelled
				j.mu.Unlock()
				j.broadcast(Event{Type: EventCancelled, Status: string(core.StatusCancelled)})
			} else {
				j.Status = core.StatusFailed
				j.Error = err.Error()
				j.mu.Unlock()
				j.broadcast(Event{Type: EventError, Status: string(core.StatusFailed), Error: err.Error()})
			}
		} else {
			j.Status = result.Status
			j.Result = result
			j.mu.Unlock()
			j.broadcast(Event{Type: EventComplete, Status: string(result.Status), Result: result})
		}
	}()

	return j
}

// Get returns the job with the given ID, or false if not found.
func (s *Store) Get(id string) (*Job, bool) {
	v, ok := s.jobs.Load(id)
	if !ok {
		return nil, false
	}
	return v.(*Job), true
}

// Cancel cancels a running job by cancelling its context.
func (s *Store) Cancel(id string) bool {
	j, ok := s.Get(id)
	if !ok {
		return false
	}
	j.cancel()
	return true
}

// Subscribe returns a channel that receives broadcast events for the given job.
// Returns nil, nil if the job does not exist.
func (s *Store) Subscribe(id string) (<-chan Event, func()) {
	j, ok := s.Get(id)
	if !ok {
		return nil, nil
	}
	return j.subscribe()
}

// Snapshot returns a read-consistent copy of the job fields.
func (j *Job) Snapshot() Job {
	j.mu.RLock()
	defer j.mu.RUnlock()
	return Job{
		ID:        j.ID,
		Status:    j.Status,
		CreatedAt: j.CreatedAt,
		Result:    j.Result,
		Error:     j.Error,
	}
}
