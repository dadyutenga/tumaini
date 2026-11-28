// Package database embeds the BMS schema migrations.
package database

import "embed"

// Migrations is the authoritative schema: 000 (roles, extensions, schemas) then 010..150.
//
//go:embed migrations/*.sql
var Migrations embed.FS
