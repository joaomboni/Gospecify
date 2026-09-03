package cli

import "github.com/gospecify/gospecify/internal/i18n"

func usageError(key string, args ...any) *UsageError {
	return &UsageError{Msg: i18n.T(key, args...)}
}
