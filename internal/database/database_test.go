package database

import (
	"context"
	"path/filepath"
	"testing"
)

func TestMigrateIsRepeatable(t *testing.T) {
	ctx := context.Background()
	// The folder does not exist yet: Open creates it.
	db, err := Open("file:" + filepath.Join(t.TempDir(), "sub", "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	first, err := Migrate(ctx, db)
	if err != nil || len(first) == 0 {
		t.Fatalf("first Migrate applied %v, %v", first, err)
	}
	again, err := Migrate(ctx, db)
	if err != nil || len(again) != 0 {
		t.Fatalf("second Migrate applied %v, %v", again, err)
	}
	applied, pending, err := MigrationStatus(ctx, db)
	if err != nil || len(applied) != len(first) || len(pending) != 0 {
		t.Fatalf("status: applied %v, pending %v, %v", applied, pending, err)
	}
}
