package main

import (
	"sync/atomic"
	"time"

	uuid "github.com/google/uuid"
	proto "github.com/wowsims/forever/sim/core/proto"
	googleProto "google.golang.org/protobuf/proto"
)

type asyncProgress struct {
	id             string
	latestProgress atomic.Value
	lastPoll       atomic.Pointer[time.Time]                           // The run's start or its last /asyncProgress read.
	finalRead      chan struct{}                                       // Closed when a poll reads the final progress and drops the entry.
	request        func() googleProto.Message                          // The request as the page sent it, for a crash report. Nil without a run.
	ended          func(outcome *proto.ErrorOutcome, iterations int32) // Called with the final progress. Nil without a run.
}

func (s *server) addNewSim() *asyncProgress {
	newID := uuid.NewString()
	simProgress := &asyncProgress{id: newID, finalRead: make(chan struct{})}
	simProgress.latestProgress.Store(&proto.ProgressMetrics{})
	simProgress.polled()

	s.progMut.Lock()
	s.asyncProgresses[newID] = simProgress
	s.progMut.Unlock()

	return simProgress
}

func (p *asyncProgress) polled() {
	now := time.Now()
	p.lastPoll.Store(&now)
}
