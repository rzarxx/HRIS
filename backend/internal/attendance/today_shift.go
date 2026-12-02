package attendance

import (
	"context"
	"fmt"
	"time"

	"github.com/rzarxx/HRIS/backend/internal/auth"
	"github.com/rzarxx/HRIS/backend/internal/platform/pgconv"
)

// TodayShift adalah jadwal shift hari kerja saat ini, agar kartu Beranda bisa menampilkan jam shift
// sebelum Pejuang presensi masuk (D75). Shift dipilih dengan aturan yang sama dengan presensi masuk.
type TodayShift struct {
	Name    string `json:"name"`
	Start   string `json:"start"` // HH:MM WIB
	End     string `json:"end"`
	WorkDay bool   `json:"work_day"` // hari ini termasuk hari kerja shift
	Holiday bool   `json:"holiday"`  // hari ini libur nasional atau libur yayasan
}

// TodayShift mengembalikan nil bila Pejuang belum punya shift.
func (s *Service) TodayShift(ctx context.Context, p auth.Principal) (*TodayShift, error) {
	shifts, err := s.q.ListEmployeeShifts(ctx, p.EmployeeID)
	if err != nil || len(shifts) == 0 {
		return nil, err
	}
	schedules := make([]Schedule, len(shifts))
	for i, sh := range shifts {
		schedules[i] = scheduleOf(sh)
	}
	picked := PickShift(s.opt.Now(), schedules)
	shift, schedule := shifts[picked], schedules[picked]
	date := WorkDate(s.opt.Now(), schedule)
	holiday, err := s.q.IsHoliday(ctx, pgconv.Date(date))
	if err != nil {
		return nil, err
	}
	return &TodayShift{
		Name: shift.Name, Start: clockText(schedule.Start), End: clockText(schedule.End),
		WorkDay: IsWorkDay(date, schedule), Holiday: holiday,
	}, nil
}

// clockText menulis jarak dari tengah malam sebagai HH:MM.
func clockText(d time.Duration) string {
	minutes := int(d.Minutes()) % (24 * 60)
	return fmt.Sprintf("%02d:%02d", minutes/60, minutes%60)
}
