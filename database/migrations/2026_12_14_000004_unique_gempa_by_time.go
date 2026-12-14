package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// BMKG revises a quake's coordinates, so only its time identifies it.
func uniqueGempaByTime(ctx context.Context) error {
	return schema.Alter(ctx, "gempa", func(table *schema.Blueprint) {
		table.DropUnique("gempa_terjadi_pada_lintang_bujur_unique")
		table.Unique("terjadi_pada")
	})
}
