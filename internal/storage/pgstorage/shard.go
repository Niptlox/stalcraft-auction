package pgstorage

import (
	"fmt"

	"github.com/jackc/pgx/v5"
)

const ShardCount = 4

func ShardSchema(itemID int64) string { return fmt.Sprintf("shard_%d", itemID%ShardCount) }

func historyTable(itemID int64) string {
	return pgx.Identifier{ShardSchema(itemID), "auction_history"}.Sanitize()
}
