// Package migrations hold the sql migrations
package migrations

import "embed"

//go:embed *.sql
var Migrations embed.FS
