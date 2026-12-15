// Package migrations embeds the SQL migrations so the API binary can apply
// them.
package migrations

import "embed"

//go:embed mysql/*.sql
var MySQL embed.FS

//go:embed postgres/*.sql
var Postgres embed.FS
