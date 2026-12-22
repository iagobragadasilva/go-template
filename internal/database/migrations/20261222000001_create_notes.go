package migrations

import (
	"context"
	"time"

	"github.com/uptrace/bun"
)

// note is the notes table as this migration creates it. It is a copy on
// purpose: the type in the notes package may gain fields later, but what this migration does
// must stay the same forever.
type note struct {
	bun.BaseModel `bun:"table:notes"`
	ID            int64     `bun:",pk,autoincrement"`
	Text          string    `bun:",notnull"`
	CreatedAt     time.Time `bun:",notnull"`
}

func init() {
	// The name and order come from this file's name.
	Migrations.MustRegister(
		func(ctx context.Context, db *bun.DB) error {
			_, err := db.NewCreateTable().Model((*note)(nil)).IfNotExists().Exec(ctx)
			return err
		},
		func(ctx context.Context, db *bun.DB) error {
			_, err := db.NewDropTable().Model((*note)(nil)).IfExists().Exec(ctx)
			return err
		},
	)
}
