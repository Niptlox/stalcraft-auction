package pgstorage

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"sort"
	"strings"
)

func (s *PGStorage) ImportItems(ctx context.Context, path string) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	data = bytes.TrimPrefix(data, []byte{0xEF, 0xBB, 0xBF})
	var catalog map[string]string
	if err := json.Unmarshal(data, &catalog); err != nil {
		return err
	}
	if len(catalog) == 0 {
		return fmt.Errorf("empty items catalog")
	}
	seeds := make([]string, 0, len(catalog))
	for seed, name := range catalog {
		if strings.TrimSpace(seed) == "" || strings.TrimSpace(name) == "" {
			return fmt.Errorf("empty seed or name")
		}
		seeds = append(seeds, seed)
	}
	sort.Strings(seeds)

	tx, err := s.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(context.Background())
	for _, seed := range seeds {
		query := sqlBuilder.Insert("public.items").Columns("seed", "name").Values(seed, catalog[seed]).
			Suffix("ON CONFLICT (seed) DO UPDATE SET name = EXCLUDED.name")
		if err := execute(ctx, tx, query); err != nil {
			return err
		}
	}
	return tx.Commit(ctx)
}
