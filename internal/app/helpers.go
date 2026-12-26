package app

import (
	"time"

	"mowen/internal/ai"
)

func aiIsSensitive(name string) bool { return ai.IsSensitive(name) }

func nowISO() string { return time.Now().UTC().Format(time.RFC3339) }
