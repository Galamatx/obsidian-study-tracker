// Package migrations вшивает SQL-файлы в бинарник.
// Директива embed не умеет ходить в "../", поэтому этот файл лежит рядом с ними.
package migrations

import "embed"

//go:embed *.sql
var FS embed.FS
