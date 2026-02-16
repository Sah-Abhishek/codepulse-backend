// Package models manage the models of the application
package models

import (
	"fmt"
	"time"
)

// ---- Database Models ----

// Heartbeat is the raw event from Neovim. Append-only, never modified.
type Heartbeat struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	Extension string    `gorm:"not null;index" json:"extension"`
	Filename  string    `gorm:"not null;default:''" json:"filename"`
	Project   string    `gorm:"not null;default:'';index" json:"project"`
	Timestamp int64     `gorm:"not null;index" json:"timestamp"`
	CreatedAt time.Time `gorm:"autoCreateTime" json:"createdAt"`
}

// CodingSession is a computed span of continous coding on one extension.
// Duration = beats * heartbeat_interval (NOT ended_at - started_at).
type CodingSession struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	Extension string    `gorm:"not null;index" json:"extension"`
	Project   string    `gorm:"not null;default:'';index" json:"project"`
	StartedAt time.Time `gorm:"not null;index" json:"started_at"`
	EndedAt   time.Time `gorm:"not null" json:"ended_at"`
	Duration  int       `gorm:"not null;default:0" json:"duration"`
	Beats     int       `gorm:"not null;default:0" json:"beats"`
	CreatedAt time.Time `gorm:"autoCreateTime" json:"created_at"`
}

// ----Request / Response types ----

type HeartbeatRequest struct {
	Extension string `json:"extension" binding:"required"`
	Filename  string `json:"filename"`
	Project   string `json:"project"`
	Timestamp int64  `json:"timestamp"`
}

type LanguageStat struct {
	Extension string `json:"extension"`
	Language  string `json:"language"`
	Seconds   int    `json:"seconds"`
	Readable  string `json:"readable"`
}

type DailyStat struct {
	Date          string         `json:"date"`
	Stats         []LanguageStat `json:"stats"`
	TotalSeconds  int            `json:"total_seconds"`
	TotalReadable string         `json:"total_readable"`
}

type ProjectStat struct {
	Project      string `json:"project"`
	TotalSeconds int    `json:"total_readable"`
	Readable     string `json:"readable"`
}

// ---- Healpers ----

var extToLang = map[string]string{
	"go": "Go", "py": "Python", "js": "JavaScript", "ts": "TypeScript",
	"jsx": "React JSX", "tsx": "React TSX", "rs": "Rust", "rb": "Ruby",
	"java": "Java", "kt": "Kotlin", "c": "C", "h": "C Header",
	"cpp": "C++", "hpp": "C++ Header", "cs": "C#", "swift": "Swift",
	"lua": "Lua", "vim": "Vimscript", "sh": "Shell", "bash": "Bash",
	"zsh": "Zsh", "fish": "Fish", "html": "HTML", "css": "CSS",
	"scss": "SCSS", "less": "Less", "json": "JSON", "yaml": "YAML",
	"yml": "YAML", "toml": "TOML", "xml": "XML", "md": "Markdown",
	"sql": "SQL", "graphql": "GraphQL", "proto": "Protobuf",
	"dockerfile": "Dockerfile", "Dockerfile": "Dockerfile", "Makefile": "Makefile",
	"ex": "Elixir", "exs": "Elixir", "erl": "Erlang", "hs": "Haskell",
	"ml": "OCaml", "php": "PHP", "r": "R", "dart": "Dart", "zig": "Zig",
	"nix": "Nix", "tf": "Terraform", "svelte": "Svelte", "vue": "Vue",
	"astro": "Astro",
}

func LangFromExt(ext string) string {
	if lang, ok := extToLang[ext]; ok {
		return lang
	}

	if ext == "" {
		return "Unknown"
	}

	return "." + ext
}

func FormatDuration(seconds int) string {
	if seconds < 60 {
		return fmt.Sprintf("%d", seconds)
	}

	h := seconds / 3600
	m := (seconds % 3600) / 60

	if h > 0 {
		return fmt.Sprintf("%dh %dm", h, m)
	}

	return fmt.Sprintf("%dm", m)
}
