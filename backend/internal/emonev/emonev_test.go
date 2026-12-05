package emonev

import (
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/rzarxx/HRIS/backend/internal/store"
)

func TestValidate(t *testing.T) {
	ok := PeriodInput{Title: " Monev Q1 ", StartsOn: "2026-12-01", EndsOn: "2026-12-10", Criteria: []CriterionInput{{Name: "Disiplin"}, {Name: "Kerja sama"}}}
	v, err := validate(ok)
	if err != nil || v.title != "Monev Q1" || len(v.criteria) != 2 {
		t.Fatalf("input sah ditolak: %+v %v", v, err)
	}
	cases := map[string]PeriodInput{
		"judul kosong":     {Title: " ", StartsOn: "2026-12-01", EndsOn: "2026-12-10", Criteria: ok.Criteria},
		"tenggat terbalik": {Title: "A", StartsOn: "2026-12-10", EndsOn: "2026-12-01", Criteria: ok.Criteria},
		"tanpa aspek":      {Title: "A", StartsOn: "2026-12-01", EndsOn: "2026-12-10"},
		"aspek ganda":      {Title: "A", StartsOn: "2026-12-01", EndsOn: "2026-12-10", Criteria: []CriterionInput{{Name: "Disiplin"}, {Name: "disiplin "}}},
		"aspek kosong":     {Title: "A", StartsOn: "2026-12-01", EndsOn: "2026-12-10", Criteria: []CriterionInput{{Name: ""}}},
	}
	for name, in := range cases {
		if _, err := validate(in); err == nil {
			t.Errorf("%s: seharusnya ditolak", name)
		}
	}
	many := make([]CriterionInput, MaxCriteria+1)
	for i := range many {
		many[i] = CriterionInput{Name: strings.Repeat("a", i+1)}
	}
	if _, err := validate(PeriodInput{Title: "A", StartsOn: "2026-12-01", EndsOn: "2026-12-10", Criteria: many}); err == nil {
		t.Error("lebih dari 20 aspek seharusnya ditolak")
	}
}

func TestCheckRatings(t *testing.T) {
	a, b := uuid.New(), uuid.New()
	c1, c2 := uuid.New(), uuid.New()
	assigned := map[uuid.UUID]bool{a: true, b: true}
	crit := []uuid.UUID{c1, c2}
	full := func(id uuid.UUID, s1, s2 int, comment string) RatingInput {
		return RatingInput{EmployeeID: id.String(), Scores: map[string]int{c1.String(): s1, c2.String(): s2}, Comment: comment}
	}
	got, err := checkRatings([]RatingInput{full(a, 5, 4, " Baik "), full(b, 1, 3, "")}, assigned, crit)
	if err != nil || len(got) != 2 || got[0].comment != "Baik" || got[0].scores[c2] != 4 {
		t.Fatalf("penilaian sah ditolak: %+v %v", got, err)
	}
	bad := map[string][]RatingInput{
		"kurang satu rekan": {full(a, 5, 4, "")},
		"rekan ganda":       {full(a, 5, 4, ""), full(a, 5, 4, "")},
		"bukan rekan":       {full(a, 5, 4, ""), full(uuid.New(), 5, 4, "")},
		"nilai 0":           {full(a, 0, 4, ""), full(b, 5, 4, "")},
		"nilai 6":           {full(a, 6, 4, ""), full(b, 5, 4, "")},
		"aspek kurang":      {{EmployeeID: a.String(), Scores: map[string]int{c1.String(): 3}}, full(b, 5, 4, "")},
		"komentar panjang":  {full(a, 5, 4, strings.Repeat("x", MaxComment+1)), full(b, 5, 4, "")},
	}
	for name, in := range bad {
		if _, err := checkRatings(in, assigned, crit); err == nil {
			t.Errorf("%s: seharusnya ditolak", name)
		}
	}
}

func TestBuildResultsHidesFewRaters(t *testing.T) {
	c1, c2 := uuid.New(), uuid.New()
	criteria := []Criterion{{ID: c1.String(), Name: "Disiplin"}, {ID: c2.String(), Name: "Kerja sama"}}
	many, few, none := uuid.New(), uuid.New(), uuid.New()
	totals := []store.EmonevTotalsRow{
		{RateeID: many, CriterionID: c1, ScoreSum: 14, ScoreCount: 3},
		{RateeID: many, CriterionID: c2, ScoreSum: 10, ScoreCount: 3},
		{RateeID: few, CriterionID: c1, ScoreSum: 10, ScoreCount: 2},
		{RateeID: few, CriterionID: c2, ScoreSum: 8, ScoreCount: 2},
	}
	comments := []store.EmonevCommentsRow{{RateeID: many, Body: "Rajin"}, {RateeID: few, Body: "Tepat waktu"}}
	got := buildResults(criteria, totals, comments, []uuid.UUID{many, few, none})

	m := got[many]
	if m.Hidden || m.RaterCount != 3 || len(m.Scores) != 2 || m.Scores[0].Average != 4.67 || m.Scores[1].Average != 3.33 {
		t.Fatalf("hasil 3 penilai = %+v", m)
	}
	if m.Overall == nil || *m.Overall != 4 || len(m.Comments) != 1 {
		t.Errorf("rata-rata total/komentar = %+v", m)
	}
	for name, r := range map[string]Result{"2 penilai": got[few], "tanpa penilai": got[none]} {
		if !r.Hidden || len(r.Scores) != 0 || len(r.Comments) != 0 || r.Overall != nil {
			t.Errorf("%s seharusnya disembunyikan: %+v", name, r)
		}
	}
}
