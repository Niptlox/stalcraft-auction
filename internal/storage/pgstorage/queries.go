package pgstorage

import (
	"context"

	sq "github.com/Masterminds/squirrel"
	"github.com/jackc/pgx/v5/pgconn"
)

var sqlBuilder = sq.StatementBuilder.PlaceholderFormat(sq.Dollar)

type executor interface {
	Exec(context.Context, string, ...any) (pgconn.CommandTag, error)
}

func execute(ctx context.Context, db executor, query sq.Sqlizer) error {
	stmt, args, err := query.ToSql()
	if err != nil {
		return err
	}
	_, err = db.Exec(ctx, stmt, args...)
	return err
}
