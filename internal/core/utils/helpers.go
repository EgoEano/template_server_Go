package utils

import (
	"log/slog"
	"os"
	"runtime/debug"
)

func Go(name string, fn func()) {
	go func() {
		defer func() {
			if r := recover(); r != nil {
				slog.Error(
					"panic recovered in goroutine",
					"goroutine", name,
					"panic", r,
					"stack", string(debug.Stack()),
				)
				os.Exit(1)
			}
		}()

		fn()
	}()
}
