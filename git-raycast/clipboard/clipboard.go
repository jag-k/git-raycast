// Package clipboard hands text to Raycast through the system clipboard and
// puts back what the clipboard held before.
package clipboard

import (
	"context"
	"errors"

	"golang.design/x/clipboard"
)

// Snapshot is the clipboard content in every format it was offered in.
type Snapshot struct {
	items     []clipboard.Item
	Sensitive bool
}

// Save reads the current clipboard content in all of its formats. Content a
// password manager marked as sensitive is reported but not kept.
func Save(ctx context.Context) (Snapshot, error) {
	if err := clipboard.Init(); err != nil {
		return Snapshot{}, err
	}

	if sensitive, err := clipboard.Sensitive(ctx); err == nil && sensitive {
		return Snapshot{Sensitive: true}, nil
	}

	formats, err := clipboard.Formats(ctx)
	if err != nil {
		return Snapshot{}, err
	}

	var snapshot Snapshot
	for _, format := range formats {
		data, err := clipboard.Read(ctx, format)
		if errors.Is(err, clipboard.ErrNoData) {
			continue
		}
		if err != nil {
			return Snapshot{}, err
		}
		snapshot.items = append(snapshot.items, clipboard.Item{Format: format, Bytes: data})
	}

	return snapshot, nil
}

// CopyText puts text on the clipboard. The returned channel fires when
// something else replaces it.
func CopyText(ctx context.Context, text string) (<-chan struct{}, error) {
	if err := clipboard.Init(); err != nil {
		return nil, err
	}

	return clipboard.Write(ctx, clipboard.FmtText, []byte(text))
}

// Restore puts the saved content back. An empty snapshot clears the clipboard.
func Restore(ctx context.Context, snapshot Snapshot) error {
	if len(snapshot.items) == 0 {
		_, err := clipboard.Write(ctx, clipboard.FmtText, nil)
		return err
	}

	items := make([]clipboard.Option, len(snapshot.items))
	for i, item := range snapshot.items {
		items[i] = item
	}

	_, err := clipboard.WriteAll(ctx, items...)
	return err
}
