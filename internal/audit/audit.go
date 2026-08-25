package audit

import (
	"time"

	"github.com/google/uuid"
)

type Event struct {
	ID    string
	At    time.Time
	Kind  string
	Value float64
}

type Recorder struct {
	events []Event
}

func NewRecorder() *Recorder {
	return &Recorder{}
}

func (r *Recorder) Record(kind string, value float64) Event {
	event := Event{ID: uuid.NewString(), At: time.Now(), Kind: kind, Value: value}
	r.events = append(r.events, event)
	return event
}
