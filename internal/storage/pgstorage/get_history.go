package pgstorage

import (
	"context"

	sq "github.com/Masterminds/squirrel"
	"github.com/Niptlox/stalcraft-auction/internal/models"
)

func (s *PGStorage) GetHistory(ctx context.Context, f models.HistoryFilter) ([]models.HistoryRecord, error) {
	query := sqlBuilder.Select("sold_at", "price", "amount").From("public.auction_history").
		Where(sq.Eq{"item_id": f.ItemID}).OrderBy("sold_at DESC").
		Limit(uint64(f.Limit)).Offset(uint64(f.Offset))
	if f.Left != nil {
		query = query.Where(sq.GtOrEq{"sold_at": *f.Left})
	}
	if f.Right != nil {
		query = query.Where(sq.LtOrEq{"sold_at": *f.Right})
	}
	stmt, args, err := query.ToSql()
	if err != nil {
		return nil, err
	}
	rows, err := s.db.Query(ctx, stmt, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	records := make([]models.HistoryRecord, 0)
	for rows.Next() {
		var record models.HistoryRecord
		if err := rows.Scan(&record.Time, &record.Price, &record.Amount); err != nil {
			return nil, err
		}
		records = append(records, record)
	}
	return records, rows.Err()
}
