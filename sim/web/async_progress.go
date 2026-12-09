package main

import (
	"sync/atomic"
	"time"

	uuid "github.com/google/uuid"
	proto "github.com/wowsims/forever/sim/core/proto"
)

type asyncProgress struct {
	id             string
	latestProgress atomic.Value
	lastPoll       atomic.Pointer[time.Time] // The run's start, its last /asyncProgress read, or its last abort for want of one.
}

func (s *server) addNewSim() *asyncProgress {
	newID := uuid.NewString()
	simProgress := &asyncProgress{id: newID}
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
