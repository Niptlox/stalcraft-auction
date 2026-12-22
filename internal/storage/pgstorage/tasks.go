package pgstorage

import (
	"context"

	sq "github.com/Masterminds/squirrel"
	"github.com/Niptlox/stalcraft-auction/internal/models"
	"github.com/jackc/pgx/v5"
)

const tasksTable = "public.collection_tasks"

func (s *PGStorage) CreateTasks(ctx context.Context, id string, tasks []models.HistoryRequest) error {
	q := sqlBuilder.Insert(tasksTable).Columns("request_id", "seed")
	for _, task := range tasks {
		q = q.Values(id, task.ID)
	}
	return execute(ctx, s.db, q)
}

func (s *PGStorage) FailTasks(ctx context.Context, id string) error {
	q := sqlBuilder.Update(tasksTable).Set("status", "failed").Set("error", "publication failed").
		Where(sq.Eq{"request_id": id, "status": "pending"})
	return execute(ctx, s.db, q)
}

func (s *PGStorage) FailItem(ctx context.Context, id, seed string) error {
	q := sqlBuilder.Update(tasksTable).Set("status", "failed").Set("error", "collection failed").
		Where(sq.Eq{"request_id": id, "seed": seed, "status": "pending"})
	return execute(ctx, s.db, q)
}

func (s *PGStorage) GetStatus(ctx context.Context, id string) ([]models.CollectionItem, error) {
	stmt, args, err := sqlBuilder.Select("seed", "status", "received", "error").From(tasksTable).Where(sq.Eq{"request_id": id}).OrderBy("seed").ToSql()
	if err != nil {
		return nil, err
	}
	rows, err := s.db.Query(ctx, stmt, args...)
	if err != nil {
		return nil, err
	}
	items, err := pgx.CollectRows(rows, pgx.RowToStructByPos[models.CollectionItem])
	if err == nil && len(items) == 0 {
		return nil, models.ErrNotFound
	}
	return items, err
}
