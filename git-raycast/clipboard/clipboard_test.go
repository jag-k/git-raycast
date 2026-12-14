package clipboard

import (
	"bytes"
	"context"
	"os"
	"testing"
)

// TestRoundTrip uses the real system clipboard, so it runs only when asked:
// GIT_RAYCAST_CLIPBOARD_TEST=1 go test ./git-raycast/clipboard
func TestRoundTrip(t *testing.T) {
	if os.Getenv("GIT_RAYCAST_CLIPBOARD_TEST") == "" {
		t.Skip("set GIT_RAYCAST_CLIPBOARD_TEST=1 to use the system clipboard")
	}
	ctx := context.Background()

	before, err := Save(ctx)
	if err != nil {
		t.Fatalf("Save: %v", err)
	}
	if before.Sensitive {
		t.Skip("the clipboard holds sensitive content")
	}
	t.Cleanup(func() {
		if err := Restore(ctx, before); err != nil {
			t.Errorf("Restore: %v", err)
		}
	})

	if _, err := CopyText(ctx, "git-raycast test payload"); err != nil {
		t.Fatalf("CopyText: %v", err)
	}
	copied, err := Save(ctx)
	if err != nil {
		t.Fatalf("Save after CopyText: %v", err)
	}
	if len(copied.items) == 0 || string(copied.items[0].Bytes) != "git-raycast test payload" {
		t.Fatalf("clipboard after CopyText = %+v", copied.items)
	}

	if err := Restore(ctx, before); err != nil {
		t.Fatalf("Restore: %v", err)
	}
	after, err := Save(ctx)
	if err != nil {
		t.Fatalf("Save after Restore: %v", err)
	}

	if len(after.items) != len(before.items) {
		t.Fatalf("restored %d formats, want %d", len(after.items), len(before.items))
	}
	for i := range before.items {
		b, a := before.items[i], after.items[i]
		if a.Format != b.Format || !bytes.Equal(a.Bytes, b.Bytes) {
			t.Errorf("format %q: restored %d bytes, want %d", b.Format.MIME(), len(a.Bytes), len(b.Bytes))
		}
	}
	t.Logf("restored %d formats", len(before.items))
}
