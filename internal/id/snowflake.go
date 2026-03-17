package id

import (
	"errors"
	"sync"
	"time"
)

const (
	customEpoch int64 = 1735689600000 // 2025-01-01 00:00:00 UTC em ms

	timestampBits uint8 = 41
	nodeBits      uint8 = 10
	sequenceBits  uint8 = 12

	maxNodeID   int64 = -1 ^ (-1 << nodeBits)     // 1023
	maxSequence int64 = -1 ^ (-1 << sequenceBits) // 4095

	nodeShift      uint8 = sequenceBits
	timestampShift uint8 = sequenceBits + nodeBits
)

var (
	ErrInvalidNodeID  = errors.New("invalid node id")
	ErrClockBackwards = errors.New("clock moved backwards")
)

type Snowflake struct {
	mu         sync.Mutex
	lastTimeMs int64
	sequence   int64
	nodeID     int64
}

func NewSnowflake(nodeID int64) (*Snowflake, error) {
	if nodeID < 0 || nodeID > maxNodeID {
		return nil, ErrInvalidNodeID
	}

	return &Snowflake{
		nodeID: nodeID,
	}, nil
}

func (s *Snowflake) NextID() (int64, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	nowMs := currentTimeMs()

	if nowMs < s.lastTimeMs {
		return 0, ErrClockBackwards
	}

	if nowMs == s.lastTimeMs {
		s.sequence = (s.sequence + 1) & maxSequence
		if s.sequence == 0 {
			nowMs = waitNextMillisecond(s.lastTimeMs)
		}
	} else {
		s.sequence = 0
	}

	s.lastTimeMs = nowMs

	id := ((nowMs - customEpoch) << timestampShift) |
		(s.nodeID << nodeShift) |
		s.sequence

	return id, nil
}

func currentTimeMs() int64 {
	return time.Now().UnixMilli()
}

func waitNextMillisecond(lastMs int64) int64 {
	nowMs := currentTimeMs()
	for nowMs <= lastMs {
		nowMs = currentTimeMs()
	}
	return nowMs
}
