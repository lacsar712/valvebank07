package valve

import (
	"errors"
	"fmt"
	"strings"
)

var ErrRetryable = errors.New("valvebank retryable")

func WrapRetryable(op string, err error) error {
	if err == nil {
		return nil
	}
	if strings.TrimSpace(op) == "" {
		op = "op"
	}
	// Keep the original cause in the unwrap chain alongside ErrRetryable so
	// that errors.Is walks both: callers see the real failure while
	// IsRetryable/ClassifyOutcome still recognize the retryable tag.
	return fmt.Errorf("%s: %w: %w", op, err, ErrRetryable)
}

func IsRetryable(err error) bool {
	return errors.Is(err, ErrRetryable)
}

func ClassifyOutcome(err error) string {
	if err == nil {
		return "ok"
	}
	// Match through the wrap chain: outbound errors arrive wrapped by
	// WrapRetryable, so a bare err == ErrRetryable sentinel check never
	// fires and a retryable failure is misclassified as terminal — pinching
	// the reopen (补开度) chain. Walk the unwrap chain instead.
	if errors.Is(err, ErrRetryable) {
		return "retry"
	}
	return "terminal"
}
