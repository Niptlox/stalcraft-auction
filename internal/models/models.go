package models

import (
	"errors"
	"fmt"
	"strings"
	"time"
)

var (
	ErrNotFound = errors.New("not found")
	ErrInvalid  = errors.New("invalid request")
)

const (
	MaxRows  = 50000
	MaxBatch = 100
)

type Item struct {
	ID   int64
	Seed string
	Name string
}

type HistoryRecord struct {
	Time   time.Time `json:"time"`
	Price  int64     `json:"price"`
	Amount int32     `json:"amount"`
}

type HistoryFilter struct {
	ItemID int64
	Limit  int32
	Offset int32
	Left   *time.Time
	Right  *time.Time
}

type HistoryRequest struct {
	ID            string     `json:"id"`
	Limit         int32      `json:"limit,omitempty"`
	TimestampLeft *time.Time `json:"timestamp_left,omitempty"`
}

func ValidateBatch(tasks []HistoryRequest) error {
	if len(tasks) == 0 || len(tasks) > MaxBatch {
		return fmt.Errorf("%w: batch must contain 1..%d items", ErrInvalid, MaxBatch)
	}
	seen := make(map[string]bool, len(tasks))
	for _, task := range tasks {
		if task.ID == "" || task.ID != strings.TrimSpace(task.ID) || len(task.ID) > 256 || seen[task.ID] {
			return fmt.Errorf("%w: empty, invalid or duplicate id %q", ErrInvalid, task.ID)
		}
		seen[task.ID] = true
		if task.Limit < 0 || task.Limit > MaxRows || (task.Limit > 0) == (task.TimestampLeft != nil) {
			return fmt.Errorf("%w: specify exactly one of limit (1..%d) and timestamp_left", ErrInvalid, MaxRows)
		}
		if task.TimestampLeft != nil && (task.TimestampLeft.IsZero() || task.TimestampLeft.After(time.Now())) {
			return fmt.Errorf("%w: invalid timestamp_left", ErrInvalid)
		}
	}
	return nil
}

type HistorySale struct {
	Timestamp time.Time `json:"timestamp"`
	Price     int64     `json:"price"`
	Amount    int32     `json:"amount"`
}

type HistoryResult struct {
	ID      string         `json:"id"`
	History *[]HistorySale `json:"history,omitempty"`
	Error   string         `json:"error,omitempty"`
}

func SuccessResult(id string, records []HistoryRecord) HistoryResult {
	history := make([]HistorySale, 0, len(records))
	for _, r := range records {
		history = append(history, HistorySale{Timestamp: r.Time, Price: r.Price, Amount: r.Amount})
	}
	return HistoryResult{ID: id, History: &history}
}

type CollectionItem struct {
	ID       string
	Status   string
	Received int32
	Error    string
}
