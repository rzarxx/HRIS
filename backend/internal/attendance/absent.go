package attendance

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/rzarxx/HRIS/backend/internal/platform/pgconv"
	"github.com/rzarxx/HRIS/backend/internal/store"
)

// MaxAbsentLookbackDays membatasi berapa hari ke belakang job mark_absent mengejar.
const MaxAbsentLookbackDays = 62

// ClosedWorkDate adalah tanggal kerja terakhir yang sudah tertutup pada waktu now: semua presensi
// masuk untuk tanggal itu sudah lewat batasnya. Presensi masuk tanggal D paling lambat sebelum cutoff
// harian D+1, termasuk shift yang dimulai sebelum cutoff dan yang menerima datang awal (lihat WorkDate).
func ClosedWorkDate(now time.Time) time.Time {
	return pgconv.WorkDate(now.Add(-DayCutoff)).AddDate(0, 0, -1)
}

// AbsentRange adalah rentang tanggal kerja yang diperiksa job mark_absent: days hari yang berakhir di
// ClosedWorkDate(now). Hari yang sudah dicatat tidak diubah, jadi rentang yang tumpang tindih aman.
func AbsentRange(now time.Time, days int) (from, to time.Time, err error) {
	if days < 1 || days > MaxAbsentLookbackDays {
		return time.Time{}, time.Time{}, fmt.Errorf("jumlah hari harus 1 sampai %d", MaxAbsentLookbackDays)
	}
	to = ClosedWorkDate(now)
	return to.AddDate(0, 0, 1-days), to, nil
}

// MarkAbsent menjalankan job mark_absent (MASTER.md §11.3): mencatat alpha untuk hari kerja shift
// yang tidak libur dan tanpa presensi atau cuti, untuk days hari terakhir yang sudah tertutup.
// Mengembalikan jumlah baris alpha yang baru dicatat.
func MarkAbsent(ctx context.Context, pool *pgxpool.Pool, now time.Time, days int) (int64, error) {
	if pool == nil {
		return 0, errors.New("database wajib diisi")
	}
	from, to, err := AbsentRange(now, days)
	if err != nil {
		return 0, err
	}
	n, err := store.New(pool).MarkAbsentBetween(ctx, store.MarkAbsentBetweenParams{
		FromDate: pgconv.Date(from), ToDate: pgconv.Date(to),
	})
	if err != nil {
		return 0, fmt.Errorf("catat alpha: %w", err)
	}
	return n, nil
}

// AutoClockOut menutup presensi masuk tanpa pulang yang batasnya sudah lewat dengan jam akhir shift (D69).
// Dijalankan job harian bersama mark_absent; aman diulang. Mengembalikan jumlah presensi yang ditutup.
// AutoClockOutGrace adalah jeda setelah akhir shift sebelum presensi tanpa pulang ditutup otomatis (D74).
// Jam pulang yang dicatat tetap akhir shift, jadi menit kerja dan ubar tidak bertambah.
const AutoClockOutGrace = 3 * time.Hour

func AutoClockOut(ctx context.Context, pool *pgxpool.Pool, now time.Time) (int64, error) {
	if pool == nil {
		return 0, errors.New("database wajib diisi")
	}
	w := now.In(pgconv.WIB)
	wall := pgtype.Timestamp{Time: time.Date(w.Year(), w.Month(), w.Day(), w.Hour(), w.Minute(), w.Second(), 0, time.UTC), Valid: true}
	n, err := store.New(pool).AutoClockOut(ctx, store.AutoClockOutParams{NowWib: wall, GraceMinutes: int32(AutoClockOutGrace / time.Minute)})
	if err != nil {
		return 0, fmt.Errorf("pulang otomatis: %w", err)
	}
	return n, nil
}

// RunAutoClockOut menutup presensi tanpa pulang setiap interval sampai ctx selesai, agar penutupan terjadi
// sekitar 3 jam setelah akhir shift, bukan menunggu job harian esok pagi (D74).
func RunAutoClockOut(ctx context.Context, pool *pgxpool.Pool, interval time.Duration) {
	tick := time.NewTicker(interval)
	defer tick.Stop()
	for {
		if n, err := AutoClockOut(ctx, pool, time.Now()); err != nil {
			slog.Error("pulang otomatis gagal", "error", err.Error())
		} else if n > 0 {
			slog.Info("pulang otomatis", "presensi", n)
		}
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
		}
	}
}
