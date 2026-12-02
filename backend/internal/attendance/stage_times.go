package attendance

import (
	"context"
	"log/slog"
	"time"
)

// stageTimes mencatat lama tiap tahap presensi (verifikasi perangkat, pencocokan wajah) dan totalnya ke
// log, agar tahap yang lambat di produksi terlihat tanpa alat tambahan (D76). Aman dipanggil saat nil.
type stageTimes struct {
	start time.Time
	marks []any
}

func newStageTimes() *stageTimes { return &stageTimes{start: time.Now()} }

func (t *stageTimes) mark(name string, since time.Time) {
	if t == nil {
		return
	}
	t.marks = append(t.marks, name+"_ms", time.Since(since).Milliseconds())
}

func (t *stageTimes) log(ctx context.Context, purpose string) {
	if t == nil {
		return
	}
	attrs := append([]any{"purpose", purpose, "total_ms", time.Since(t.start).Milliseconds()}, t.marks...)
	slog.InfoContext(ctx, "lama presensi", attrs...)
}
