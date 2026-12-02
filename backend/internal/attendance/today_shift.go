package attendance

import (
	"context"
	"encoding/json"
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

// TodayPlace adalah tempat kerja hari ini untuk cek area kantor langsung di aplikasi (D76): mode kerja dari
// pengaturan kerja yang berlaku dan lokasi kantor milik Pejuang. Server tetap menentukan hasil akhirnya
// saat presensi; ini hanya agar Pejuang tahu lebih awal.
type TodayPlace struct {
	// Mode: "onsite" wajib di area kantor, "wfa" bebas lokasi, "field" boleh di luar area (tercatat dinas luar).
	Mode      string        `json:"mode"`
	Locations []PlaceOffice `json:"locations"`
}

// PlaceOffice adalah satu lokasi kantor aktif milik Pejuang.
type PlaceOffice struct {
	ID        string  `json:"id"`
	Name      string  `json:"name"`
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
	RadiusM   int     `json:"radius_m"`
	Polygon   []Point `json:"polygon"`
}

// TodayPlace mengikuti aturan place: pengaturan WFA melewati geofence, pengaturan lain mengizinkan di
// luar area sebagai dinas luar, tanpa pengaturan wajib di area kantor.
func (s *Service) TodayPlace(ctx context.Context, p auth.Principal, shift *TodayShift) (TodayPlace, error) {
	date := pgconv.WorkDate(s.opt.Now())
	if shift != nil {
		if shifts, err := s.q.ListEmployeeShifts(ctx, p.EmployeeID); err == nil && len(shifts) > 0 {
			schedules := make([]Schedule, len(shifts))
			for i, sh := range shifts {
				schedules[i] = scheduleOf(sh)
			}
			date = WorkDate(s.opt.Now(), schedules[PickShift(s.opt.Now(), schedules)])
		}
	}
	out := TodayPlace{Mode: WorkModeOnsite, Locations: []PlaceOffice{}}
	rules, err := s.q.ListWorkArrangements(ctx, p.EmployeeID)
	if err != nil {
		return out, err
	}
	for i := range rules {
		if arrangementRule(rules[i]).ActiveOn(date) {
			out.Mode = WorkModeField
			if rules[i].Mode == ArrangementWFA {
				out.Mode = WorkModeWFA
			}
			break
		}
	}
	rows, err := s.q.ListEmployeeLocations(ctx, p.EmployeeID)
	if err != nil {
		return out, err
	}
	for _, r := range rows {
		if !r.IsActive {
			continue
		}
		office := PlaceOffice{
			ID: r.ID.String(), Name: r.Name, Latitude: r.Latitude.InexactFloat64(), Longitude: r.Longitude.InexactFloat64(),
			RadiusM: int(r.RadiusM), Polygon: []Point{},
		}
		if len(r.Polygon) > 0 {
			if err := json.Unmarshal(r.Polygon, &office.Polygon); err != nil {
				return out, err
			}
		}
		out.Locations = append(out.Locations, office)
	}
	return out, nil
}
