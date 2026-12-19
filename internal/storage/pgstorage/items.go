package pgstorage

import (
	"context"
	"errors"

	sq "github.com/Masterminds/squirrel"
	"github.com/Niptlox/stalcraft-auction/internal/models"
	"github.com/jackc/pgx/v5"
)

func catalogQuery() sq.SelectBuilder {
	return sqlBuilder.Select("id", "seed", "name").From("public.items")
}

func (s *PGStorage) GetItems(ctx context.Context) ([]models.Item, error) {
	stmt, args, err := catalogQuery().OrderBy("id").ToSql()
	if err != nil {
		return nil, err
	}
	rows, err := s.db.Query(ctx, stmt, args...)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByPos[models.Item])
}

func (s *PGStorage) getItem(ctx context.Context, where sq.Eq) (models.Item, error) {
	var item models.Item
	stmt, args, err := catalogQuery().Where(where).ToSql()
	if err != nil {
		return item, err
	}
	err = s.db.QueryRow(ctx, stmt, args...).Scan(&item.ID, &item.Seed, &item.Name)
	if errors.Is(err, pgx.ErrNoRows) {
		return item, models.ErrNotFound
	}
	return item, err
}

func (s *PGStorage) GetItem(ctx context.Context, id int64) (models.Item, error) {
	return s.getItem(ctx, sq.Eq{"id": id})
}

func (s *PGStorage) GetItemBySeed(ctx context.Context, seed string) (models.Item, error) {
	return s.getItem(ctx, sq.Eq{"seed": seed})
}
