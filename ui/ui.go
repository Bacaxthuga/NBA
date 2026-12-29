// Package ui incorpora a interface ao executável.
package ui

import "embed"

//go:embed all:web
var Arquivos embed.FS
