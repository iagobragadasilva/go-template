// Package migrations holds every change ever made to the database schema,
// one file per change, applied in the order of the file names.
//
// To change the schema, add a file named YYYYMMDDHHMMSS_what_it_does.go that
// registers an "up" function (make the change) and a "down" function (undo
// it). Never edit a migration that has already run somewhere: that database
// will not run it again. Write a new one.
package migrations

import "github.com/uptrace/bun/migrate"

// Migrations is the list database.Migrate applies. Files add to it in init.
var Migrations = migrate.NewMigrations()
