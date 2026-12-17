package models

import "time"

type HistoryRecord struct {
	Time   time.Time `json:"time"`
	Price  int64     `json:"price"`
	Amount int32     `json:"amount"`
}
