package pgstorage

import (
	"context"
	"time"

	sq "github.com/Masterminds/squirrel"
	"github.com/Niptlox/stalcraft-auction/internal/models"
	"github.com/jackc/pgx/v5"
)

func (s *PGStorage) SaveHistory(ctx context.Context, seed string, records []models.HistoryRecord) error {
	tx, err := s.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(context.Background())
	var id int64
	stmt, args, err := sqlBuilder.Select("id").From("public.items").Where(sq.Eq{"seed": seed}).Suffix("FOR UPDATE").ToSql()
	if err != nil {
		return err
	}
	err = tx.QueryRow(ctx, stmt, args...).Scan(&id)
	if err == pgx.ErrNoRows {
		return models.ErrNotFound
	}
	if err != nil {
		return err
	}
	if len(records) > 0 {

		if err := execute(ctx, tx, historyInsert(id, records)); err != nil {
			return err
		}
	}
	return tx.Commit(ctx)
}

func historyInsert(id int64, records []models.HistoryRecord) sq.InsertBuilder {
	times := make([]time.Time, len(records))
	prices := make([]int64, len(records))
	amounts := make([]int32, len(records))
	for i, r := range records {
		times[i], prices[i], amounts[i] = r.Time, r.Price, r.Amount
	}

	sales := sq.Select().Column("?", id).Columns("sold_at", "price", "amount").
		Suffix(`FROM unnest(?::timestamptz[], ?::bigint[], ?::integer[])
 WITH ORDINALITY AS sales(sold_at,price,amount,seq) ORDER BY seq`, times, prices, amounts)
	return sqlBuilder.Insert("public.auction_history").
		Columns("item_id", "sold_at", "price", "amount").Select(sales).
		Suffix("ON CONFLICT (item_id,sold_at) DO NOTHING")
}
