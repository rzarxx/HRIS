// Package emonev mengelola e-monev 360 derajat (D80): SDM membuat periode dan aspek penilaian, Pejuang
// menilai rekan satu subdiv (kadiv menilai dan dinilai anggota divisinya), dan hasil tampil tanpa nama
// penilai. Nilai hanya disimpan sebagai agregat per Pejuang dan aspek, sehingga siapa memberi nilai berapa
// tidak tercatat di mana pun.
package emonev

import (
	"context"
	"math"
	"math/rand/v2"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/rzarxx/HRIS/backend/internal/audit"
	"github.com/rzarxx/HRIS/backend/internal/platform/database"
	"github.com/rzarxx/HRIS/backend/internal/platform/httpx"
	"github.com/rzarxx/HRIS/backend/internal/platform/pgconv"
	"github.com/rzarxx/HRIS/backend/internal/store"
)

const (
	StatusDraft  = "draft"
	StatusOpen   = "open"
	StatusClosed = "closed"

	// MinRaters: hasil seorang Pejuang disembunyikan bila penilainya kurang dari ini, agar penilai
	// tidak bisa ditebak.
	MinRaters = 3
	// MaxCriteria per periode.
	MaxCriteria = 20
	// MaxComment adalah panjang komentar per orang yang dinilai.
	MaxComment = 500
	MinScore   = 1
	MaxScore   = 5
)

type Service struct {
	pool *pgxpool.Pool
	q    *store.Queries
	now  func() time.Time
}

func NewService(pool *pgxpool.Pool) *Service {
	return &Service{pool: pool, q: store.New(pool), now: time.Now}
}

// Pending menjawab apakah Pejuang masih wajib mengisi e-monev yang sedang terbuka (kunci aplikasi).
func (s *Service) Pending(ctx context.Context, employeeID uuid.UUID) (bool, error) {
	return s.q.EmonevPendingFor(ctx, employeeID)
}

// Criterion adalah aspek yang dinilai.
type Criterion struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
}

// PeriodView adalah respons API periode e-monev.
type PeriodView struct {
	ID             string      `json:"id"`
	Title          string      `json:"title"`
	Description    string      `json:"description"`
	StartsOn       string      `json:"starts_on"`
	EndsOn         string      `json:"ends_on"`
	Status         string      `json:"status"`
	OpenedAt       *string     `json:"opened_at"`
	ClosedAt       *string     `json:"closed_at"`
	RaterCount     int         `json:"rater_count"`
	SubmittedCount int         `json:"submitted_count"`
	Criteria       []Criterion `json:"criteria"`
}

func dateString(d interface{ Format(string) string }) string { return d.Format(time.DateOnly) }

func periodView(p store.EmonevPeriod, raters, submitted int64, criteria []Criterion) PeriodView {
	if criteria == nil {
		criteria = []Criterion{}
	}
	return PeriodView{
		ID: p.ID.String(), Title: p.Title, Description: p.Description,
		StartsOn: dateString(p.StartsOn.Time), EndsOn: dateString(p.EndsOn.Time), Status: string(p.Status),
		OpenedAt: pgconv.TimeString(p.OpenedAt), ClosedAt: pgconv.TimeString(p.ClosedAt),
		RaterCount: int(raters), SubmittedCount: int(submitted), Criteria: criteria,
	}
}

func statusError(message string) error {
	return httpx.NewError(http.StatusConflict, "PERIOD_LOCKED", message)
}

func notOpen() error {
	return httpx.NewError(http.StatusConflict, "EMONEV_NOT_OPEN", "Tidak ada e-monev yang sedang dibuka.")
}

func (s *Service) criteria(ctx context.Context, q *store.Queries, periodID uuid.UUID) ([]Criterion, error) {
	rows, err := q.ListEmonevCriteria(ctx, periodID)
	if err != nil {
		return nil, err
	}
	out := make([]Criterion, 0, len(rows))
	for _, c := range rows {
		out = append(out, Criterion{ID: c.ID.String(), Name: c.Name, Description: c.Description})
	}
	return out, nil
}

// ---------------------------------------------------------------------------------------------------------
// SDM: periode dan aspek

// PeriodInput membuat atau mengubah periode beserta aspeknya (hanya saat draft).
type PeriodInput struct {
	Title       string           `json:"title"`
	Description string           `json:"description"`
	StartsOn    string           `json:"starts_on"`
	EndsOn      string           `json:"ends_on"`
	Criteria    []CriterionInput `json:"criteria"`
}

type CriterionInput struct {
	Name        string `json:"name"`
	Description string `json:"description"`
}

type validInput struct {
	title, description string
	startsOn, endsOn   time.Time
	criteria           []CriterionInput
}

func validate(in PeriodInput) (validInput, error) {
	fields := map[string]string{}
	out := validInput{title: strings.TrimSpace(in.Title), description: strings.TrimSpace(in.Description)}
	if n := utf8.RuneCountInString(out.title); n == 0 || n > 120 {
		fields["title"] = "Judul wajib diisi, paling banyak 120 karakter."
	}
	if utf8.RuneCountInString(out.description) > 1000 {
		fields["description"] = "Keterangan paling banyak 1000 karakter."
	}
	start, errStart := time.Parse(time.DateOnly, in.StartsOn)
	end, errEnd := time.Parse(time.DateOnly, in.EndsOn)
	switch {
	case errStart != nil:
		fields["starts_on"] = "Mohon isi tanggal mulai."
	case errEnd != nil:
		fields["ends_on"] = "Mohon isi tanggal tenggat."
	case end.Before(start):
		fields["ends_on"] = "Tenggat harus sama dengan atau setelah tanggal mulai."
	}
	out.startsOn, out.endsOn = start, end
	if len(in.Criteria) == 0 || len(in.Criteria) > MaxCriteria {
		fields["criteria"] = "Isi 1 sampai 20 aspek penilaian."
	}
	seen := map[string]bool{}
	for _, c := range in.Criteria {
		name, desc := strings.TrimSpace(c.Name), strings.TrimSpace(c.Description)
		key := strings.ToLower(name)
		switch {
		case name == "" || utf8.RuneCountInString(name) > 120:
			fields["criteria"] = "Nama aspek wajib diisi, paling banyak 120 karakter."
		case utf8.RuneCountInString(desc) > 500:
			fields["criteria"] = "Penjelasan aspek paling banyak 500 karakter."
		case seen[key]:
			fields["criteria"] = "Nama aspek tidak boleh sama."
		}
		seen[key] = true
		out.criteria = append(out.criteria, CriterionInput{Name: name, Description: desc})
	}
	if len(fields) > 0 {
		return out, httpx.Validation(fields)
	}
	return out, nil
}

func replaceCriteria(ctx context.Context, q *store.Queries, periodID uuid.UUID, criteria []CriterionInput) error {
	if err := q.DeleteEmonevCriteria(ctx, periodID); err != nil {
		return err
	}
	for i, c := range criteria {
		if err := q.InsertEmonevCriterion(ctx, store.InsertEmonevCriterionParams{
			PeriodID: periodID, Name: c.Name, Description: c.Description, SortOrder: int16(i),
		}); err != nil {
			return err
		}
	}
	return nil
}

func (s *Service) ListPeriods(ctx context.Context) ([]PeriodView, error) {
	rows, err := s.q.ListEmonevPeriods(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]PeriodView, 0, len(rows))
	for _, r := range rows {
		p := store.EmonevPeriod{
			ID: r.ID, Title: r.Title, Description: r.Description, StartsOn: r.StartsOn, EndsOn: r.EndsOn,
			Status: r.Status, OpenedAt: r.OpenedAt, ClosedAt: r.ClosedAt,
		}
		out = append(out, periodView(p, r.RaterCount, r.SubmittedCount, nil))
	}
	return out, nil
}

func (s *Service) Period(ctx context.Context, id uuid.UUID) (PeriodView, error) {
	p, err := s.q.GetEmonevPeriod(ctx, id)
	if pgconv.IsNoRows(err) {
		return PeriodView{}, httpx.ErrNotFound()
	}
	if err != nil {
		return PeriodView{}, err
	}
	criteria, err := s.criteria(ctx, s.q, id)
	if err != nil {
		return PeriodView{}, err
	}
	progress, err := s.q.EmonevProgress(ctx, id)
	if err != nil {
		return PeriodView{}, err
	}
	submitted := 0
	for _, r := range progress {
		if r.Submitted {
			submitted++
		}
	}
	return periodView(p, int64(len(progress)), int64(submitted), criteria), nil
}

func (s *Service) CreatePeriod(ctx context.Context, entry audit.Entry, in PeriodInput) (PeriodView, error) {
	v, err := validate(in)
	if err != nil {
		return PeriodView{}, err
	}
	var id uuid.UUID
	err = database.InTx(ctx, s.pool, func(q *store.Queries) error {
		row, err := q.InsertEmonevPeriod(ctx, store.InsertEmonevPeriodParams{
			Title: v.title, Description: v.description, StartsOn: pgconv.Date(v.startsOn), EndsOn: pgconv.Date(v.endsOn),
			CreatedBy: entry.UserID.UUID,
		})
		if err != nil {
			return err
		}
		id = row.ID
		if err := replaceCriteria(ctx, q, id, v.criteria); err != nil {
			return err
		}
		entry.Action, entry.Entity, entry.EntityID = audit.EmonevPeriodCreated, "emonev_period", id
		entry.Detail = map[string]any{"title": v.title, "criteria": len(v.criteria)}
		return audit.Write(ctx, q, entry)
	})
	if err != nil {
		return PeriodView{}, err
	}
	return s.Period(ctx, id)
}

func lockPeriod(ctx context.Context, q *store.Queries, id uuid.UUID) (store.EmonevPeriod, error) {
	p, err := q.LockEmonevPeriod(ctx, id)
	if pgconv.IsNoRows(err) {
		return p, httpx.ErrNotFound()
	}
	return p, err
}

func (s *Service) UpdatePeriod(ctx context.Context, entry audit.Entry, id uuid.UUID, in PeriodInput) (PeriodView, error) {
	v, err := validate(in)
	if err != nil {
		return PeriodView{}, err
	}
	err = database.InTx(ctx, s.pool, func(q *store.Queries) error {
		p, err := lockPeriod(ctx, q, id)
		if err != nil {
			return err
		}
		if string(p.Status) != StatusDraft {
			return statusError("E-monev yang sudah dibuka tidak bisa diubah.")
		}
		if _, err := q.UpdateEmonevPeriod(ctx, store.UpdateEmonevPeriodParams{
			ID: id, Title: v.title, Description: v.description, StartsOn: pgconv.Date(v.startsOn), EndsOn: pgconv.Date(v.endsOn),
		}); err != nil {
			return err
		}
		if err := replaceCriteria(ctx, q, id, v.criteria); err != nil {
			return err
		}
		entry.Action, entry.Entity, entry.EntityID = audit.EmonevPeriodUpdated, "emonev_period", id
		entry.Detail = map[string]any{"change": "updated", "title": v.title, "criteria": len(v.criteria)}
		return audit.Write(ctx, q, entry)
	})
	if err != nil {
		return PeriodView{}, err
	}
	return s.Period(ctx, id)
}

func (s *Service) DeletePeriod(ctx context.Context, entry audit.Entry, id uuid.UUID) error {
	return database.InTx(ctx, s.pool, func(q *store.Queries) error {
		p, err := lockPeriod(ctx, q, id)
		if err != nil {
			return err
		}
		if string(p.Status) != StatusDraft {
			return statusError("Hanya e-monev draft yang bisa dihapus.")
		}
		if _, err := q.DeleteEmonevPeriod(ctx, id); err != nil {
			return err
		}
		entry.Action, entry.Entity, entry.EntityID = audit.EmonevPeriodUpdated, "emonev_period", id
		entry.Detail = map[string]any{"change": "deleted", "title": p.Title}
		return audit.Write(ctx, q, entry)
	})
}

// Open membuka periode: pasangan penilai dibentuk dari susunan organisasi saat ini, dan sejak saat itu
// aplikasi Pejuang yang belum mengisi terkunci (EMONEV_REQUIRED).
func (s *Service) Open(ctx context.Context, entry audit.Entry, id uuid.UUID) error {
	return database.InTx(ctx, s.pool, func(q *store.Queries) error {
		p, err := lockPeriod(ctx, q, id)
		if err != nil {
			return err
		}
		if string(p.Status) != StatusDraft {
			return statusError("Hanya e-monev draft yang bisa dibuka.")
		}
		criteria, err := q.ListEmonevCriteria(ctx, id)
		if err != nil {
			return err
		}
		if len(criteria) == 0 {
			return httpx.Validation(map[string]string{"criteria": "Isi minimal satu aspek penilaian sebelum membuka e-monev."})
		}
		if _, err := q.SetEmonevPeriodOpen(ctx, store.SetEmonevPeriodOpenParams{ID: id, UserID: entry.UserID}); err != nil {
			if _, dup := pgconv.UniqueConstraint(err); dup {
				return statusError("Masih ada e-monev lain yang terbuka. Tutup dulu sebelum membuka yang baru.")
			}
			return err
		}
		pairs, err := q.CreateEmonevAssignments(ctx, id)
		if err != nil {
			return err
		}
		if pairs == 0 {
			return httpx.Validation(map[string]string{"period": "Belum ada Pejuang aktif yang bisa saling menilai."})
		}
		entry.Action, entry.Entity, entry.EntityID = audit.EmonevOpened, "emonev_period", id
		entry.Detail = map[string]any{"pairs": pairs, "criteria": len(criteria)}
		return audit.Write(ctx, q, entry)
	})
}

// Close menutup periode: kunci aplikasi terlepas dan hasil bisa dilihat.
func (s *Service) Close(ctx context.Context, entry audit.Entry, id uuid.UUID) error {
	return database.InTx(ctx, s.pool, func(q *store.Queries) error {
		p, err := lockPeriod(ctx, q, id)
		if err != nil {
			return err
		}
		if string(p.Status) != StatusOpen {
			return statusError("Hanya e-monev yang sedang dibuka yang bisa ditutup.")
		}
		if _, err := q.SetEmonevPeriodClosed(ctx, store.SetEmonevPeriodClosedParams{ID: id, UserID: entry.UserID}); err != nil {
			return err
		}
		entry.Action, entry.Entity, entry.EntityID = audit.EmonevClosed, "emonev_period", id
		return audit.Write(ctx, q, entry)
	})
}

// ProgressRow adalah satu penilai dan apakah ia sudah mengisi.
type ProgressRow struct {
	EmployeeID  string `json:"employee_id"`
	FullName    string `json:"full_name"`
	Nip         string `json:"nip"`
	Division    string `json:"division_name"`
	Subdivision string `json:"subdivision_name"`
	Submitted   bool   `json:"submitted"`
}

func (s *Service) Progress(ctx context.Context, id uuid.UUID) ([]ProgressRow, error) {
	if _, err := s.Period(ctx, id); err != nil {
		return nil, err
	}
	rows, err := s.q.EmonevProgress(ctx, id)
	if err != nil {
		return nil, err
	}
	out := make([]ProgressRow, 0, len(rows))
	for _, r := range rows {
		out = append(out, ProgressRow{
			EmployeeID: r.ID.String(), FullName: r.FullName, Nip: r.Nip, Division: r.DivisionName,
			Subdivision: r.SubdivisionName, Submitted: r.Submitted,
		})
	}
	return out, nil
}

// ---------------------------------------------------------------------------------------------------------
// Hasil

// Score adalah rata-rata satu aspek.
type Score struct {
	CriterionID string  `json:"criterion_id"`
	Name        string  `json:"name"`
	Average     float64 `json:"average"`
}

// Result adalah hasil satu Pejuang. Bila Hidden, Scores, Overall, dan Comments dikosongkan agar penilai
// yang sedikit tidak bisa ditebak.
type Result struct {
	EmployeeID  string   `json:"employee_id"`
	FullName    string   `json:"full_name,omitempty"`
	Nip         string   `json:"nip,omitempty"`
	Division    string   `json:"division_name,omitempty"`
	Subdivision string   `json:"subdivision_name,omitempty"`
	RaterCount  int      `json:"rater_count"`
	Hidden      bool     `json:"hidden"`
	Overall     *float64 `json:"overall"`
	Scores      []Score  `json:"scores"`
	Comments    []string `json:"comments"`
}

func round2(v float64) float64 { return math.Round(v*100) / 100 }

// buildResults menyusun hasil per Pejuang dari agregat dan komentar.
func buildResults(criteria []Criterion, totals []store.EmonevTotalsRow, comments []store.EmonevCommentsRow, ratees []uuid.UUID) map[uuid.UUID]Result {
	byRatee := map[uuid.UUID]map[string]store.EmonevTotalsRow{}
	for _, t := range totals {
		if byRatee[t.RateeID] == nil {
			byRatee[t.RateeID] = map[string]store.EmonevTotalsRow{}
		}
		byRatee[t.RateeID][t.CriterionID.String()] = t
	}
	notes := map[uuid.UUID][]string{}
	for _, c := range comments {
		notes[c.RateeID] = append(notes[c.RateeID], c.Body)
	}
	out := make(map[uuid.UUID]Result, len(ratees))
	for _, id := range ratees {
		r := Result{EmployeeID: id.String(), Scores: []Score{}, Comments: []string{}}
		rows := byRatee[id]
		for _, t := range rows {
			if int(t.ScoreCount) > r.RaterCount {
				r.RaterCount = int(t.ScoreCount)
			}
		}
		if r.RaterCount < MinRaters {
			r.Hidden = true
			out[id] = r
			continue
		}
		var sum float64
		for _, c := range criteria {
			t, ok := rows[c.ID]
			if !ok || t.ScoreCount == 0 {
				continue
			}
			avg := float64(t.ScoreSum) / float64(t.ScoreCount)
			sum += avg
			r.Scores = append(r.Scores, Score{CriterionID: c.ID, Name: c.Name, Average: round2(avg)})
		}
		if len(r.Scores) > 0 {
			overall := round2(sum / float64(len(r.Scores)))
			r.Overall = &overall
		}
		if n := notes[id]; n != nil {
			r.Comments = n
		}
		out[id] = r
	}
	return out
}

// Results adalah hasil semua Pejuang yang dinilai pada periode yang sudah ditutup (untuk SDM).
func (s *Service) Results(ctx context.Context, id uuid.UUID) ([]Result, error) {
	p, err := s.Period(ctx, id)
	if err != nil {
		return nil, err
	}
	if p.Status != StatusClosed {
		return nil, statusError("Hasil e-monev tampil setelah periode ditutup.")
	}
	ratees, err := s.q.EmonevRateeList(ctx, id)
	if err != nil {
		return nil, err
	}
	totals, err := s.q.EmonevTotals(ctx, store.EmonevTotalsParams{PeriodID: id})
	if err != nil {
		return nil, err
	}
	comments, err := s.q.EmonevComments(ctx, store.EmonevCommentsParams{PeriodID: id})
	if err != nil {
		return nil, err
	}
	ids := make([]uuid.UUID, 0, len(ratees))
	for _, r := range ratees {
		ids = append(ids, r.ID)
	}
	built := buildResults(p.Criteria, totals, comments, ids)
	out := make([]Result, 0, len(ratees))
	for _, r := range ratees {
		res := built[r.ID]
		res.FullName, res.Nip, res.Division, res.Subdivision = r.FullName, r.Nip, r.DivisionName, r.SubdivisionName
		out = append(out, res)
	}
	return out, nil
}

// MyResult adalah hasil diri sendiri untuk satu periode yang sudah ditutup.
type MyResult struct {
	Period PeriodView `json:"period"`
	Result
}

func (s *Service) MyResults(ctx context.Context, employeeID uuid.UUID) ([]MyResult, error) {
	periods, err := s.q.ListClosedEmonevPeriodsFor(ctx, employeeID)
	if err != nil {
		return nil, err
	}
	out := make([]MyResult, 0, len(periods))
	for _, p := range periods {
		criteria, err := s.criteria(ctx, s.q, p.ID)
		if err != nil {
			return nil, err
		}
		self := uuid.NullUUID{UUID: employeeID, Valid: true}
		totals, err := s.q.EmonevTotals(ctx, store.EmonevTotalsParams{PeriodID: p.ID, RateeID: self})
		if err != nil {
			return nil, err
		}
		comments, err := s.q.EmonevComments(ctx, store.EmonevCommentsParams{PeriodID: p.ID, RateeID: self})
		if err != nil {
			return nil, err
		}
		res := buildResults(criteria, totals, comments, []uuid.UUID{employeeID})[employeeID]
		out = append(out, MyResult{Period: periodView(p, 0, 0, criteria), Result: res})
	}
	return out, nil
}

// ---------------------------------------------------------------------------------------------------------
// Pejuang: mengisi

// Ratee adalah rekan yang dinilai.
type Ratee struct {
	EmployeeID  string  `json:"employee_id"`
	FullName    string  `json:"full_name"`
	Nip         string  `json:"nip"`
	Position    *string `json:"position"`
	Subdivision string  `json:"subdivision_name"`
}

// Current adalah e-monev yang sedang terbuka untuk Pejuang ini.
type Current struct {
	Period    PeriodView `json:"period"`
	Ratees    []Ratee    `json:"ratees"`
	Submitted bool       `json:"submitted"`
}

// Current mengembalikan nil bila tidak ada e-monev terbuka yang perlu diisi Pejuang ini.
func (s *Service) Current(ctx context.Context, employeeID uuid.UUID) (*Current, error) {
	p, err := s.q.OpenEmonevPeriodRow(ctx)
	if pgconv.IsNoRows(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	ratees, err := s.q.ListEmonevRatees(ctx, store.ListEmonevRateesParams{PeriodID: p.ID, RaterID: employeeID})
	if err != nil {
		return nil, err
	}
	if len(ratees) == 0 {
		return nil, nil
	}
	criteria, err := s.criteria(ctx, s.q, p.ID)
	if err != nil {
		return nil, err
	}
	submitted, err := s.q.EmonevSubmitted(ctx, store.EmonevSubmittedParams{PeriodID: p.ID, RaterID: employeeID})
	if err != nil {
		return nil, err
	}
	out := &Current{Period: periodView(p, 0, 0, criteria), Submitted: submitted, Ratees: make([]Ratee, 0, len(ratees))}
	for _, r := range ratees {
		out.Ratees = append(out.Ratees, Ratee{
			EmployeeID: r.ID.String(), FullName: r.FullName, Nip: r.Nip, Position: pgconv.TextPtr(r.Position), Subdivision: r.SubdivisionName,
		})
	}
	return out, nil
}

// SubmitInput berisi penilaian untuk SEMUA rekan yang ditugaskan, sekali kirim.
type SubmitInput struct {
	PeriodID string        `json:"period_id"`
	Ratings  []RatingInput `json:"ratings"`
}

type RatingInput struct {
	EmployeeID string         `json:"employee_id"`
	Scores     map[string]int `json:"scores"`
	Comment    string         `json:"comment"`
}

type rating struct {
	ratee   uuid.UUID
	scores  map[uuid.UUID]int
	comment string
}

// checkRatings memastikan penilaian tepat untuk rekan yang ditugaskan dan semua aspek terisi 1-5.
func checkRatings(in []RatingInput, assigned map[uuid.UUID]bool, criteria []uuid.UUID) ([]rating, error) {
	incomplete := httpx.Validation(map[string]string{"ratings": "Lengkapi nilai semua aspek untuk semua rekan sebelum mengirim."})
	if len(in) != len(assigned) {
		return nil, incomplete
	}
	out := make([]rating, 0, len(in))
	seen := map[uuid.UUID]bool{}
	for _, r := range in {
		id, err := uuid.Parse(r.EmployeeID)
		if err != nil || !assigned[id] || seen[id] {
			return nil, incomplete
		}
		seen[id] = true
		if len(r.Scores) != len(criteria) {
			return nil, incomplete
		}
		scores := make(map[uuid.UUID]int, len(criteria))
		for _, c := range criteria {
			v, ok := r.Scores[c.String()]
			if !ok || v < MinScore || v > MaxScore {
				return nil, incomplete
			}
			scores[c] = v
		}
		comment := strings.TrimSpace(r.Comment)
		if utf8.RuneCountInString(comment) > MaxComment {
			return nil, httpx.Validation(map[string]string{"ratings": "Komentar paling banyak 500 karakter per rekan."})
		}
		out = append(out, rating{ratee: id, scores: scores, comment: comment})
	}
	return out, nil
}

// Submit mencatat bahwa Pejuang sudah mengisi, lalu menambahkan nilainya ke agregat dan komentarnya
// tanpa identitas dalam urutan acak. Satu Pejuang hanya bisa mengirim sekali per periode.
func (s *Service) Submit(ctx context.Context, entry audit.Entry, employeeID uuid.UUID, in SubmitInput) error {
	return database.InTx(ctx, s.pool, func(q *store.Queries) error {
		p, err := q.OpenEmonevPeriodRow(ctx)
		if pgconv.IsNoRows(err) {
			return notOpen()
		}
		if err != nil {
			return err
		}
		if in.PeriodID != "" && in.PeriodID != p.ID.String() {
			return notOpen()
		}
		if _, err := lockPeriod(ctx, q, p.ID); err != nil {
			return err
		}
		ratees, err := q.ListEmonevRatees(ctx, store.ListEmonevRateesParams{PeriodID: p.ID, RaterID: employeeID})
		if err != nil {
			return err
		}
		if len(ratees) == 0 {
			return notOpen()
		}
		assigned := make(map[uuid.UUID]bool, len(ratees))
		for _, r := range ratees {
			assigned[r.ID] = true
		}
		crit, err := q.ListEmonevCriteria(ctx, p.ID)
		if err != nil {
			return err
		}
		critIDs := make([]uuid.UUID, 0, len(crit))
		for _, c := range crit {
			critIDs = append(critIDs, c.ID)
		}
		ratings, err := checkRatings(in.Ratings, assigned, critIDs)
		if err != nil {
			return err
		}
		inserted, err := q.InsertEmonevSubmission(ctx, store.InsertEmonevSubmissionParams{PeriodID: p.ID, RaterID: employeeID})
		if err != nil {
			return err
		}
		if inserted == 0 {
			return httpx.NewError(http.StatusConflict, "EMONEV_ALREADY_SUBMITTED", "E-monev Anda sudah terkirim.")
		}
		// Urutan acak agar urutan baris tidak mencerminkan siapa mengirim apa.
		rand.Shuffle(len(ratings), func(i, j int) { ratings[i], ratings[j] = ratings[j], ratings[i] })
		for _, r := range ratings {
			for c, v := range r.scores {
				if err := q.AddEmonevScore(ctx, store.AddEmonevScoreParams{PeriodID: p.ID, RateeID: r.ratee, CriterionID: c, Score: int32(v)}); err != nil {
					return err
				}
			}
			if r.comment != "" {
				if err := q.InsertEmonevComment(ctx, store.InsertEmonevCommentParams{PeriodID: p.ID, RateeID: r.ratee, Body: r.comment}); err != nil {
					return err
				}
			}
		}
		// Audit hanya mencatat bahwa ia sudah mengisi, tanpa nilai maupun yang dinilai.
		entry.Action, entry.Entity, entry.EntityID = audit.EmonevSubmitted, "emonev_period", p.ID
		entry.Detail = map[string]any{"ratee_count": len(ratings)}
		return audit.Write(ctx, q, entry)
	})
}
