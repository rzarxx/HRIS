package emonev

import (
	"net/http"

	"github.com/google/uuid"

	"github.com/rzarxx/HRIS/backend/internal/audit"
	"github.com/rzarxx/HRIS/backend/internal/auth"
	"github.com/rzarxx/HRIS/backend/internal/platform/httpx"
)

// Handler melayani /v1/admin/emonev/* (SDM) dan /v1/emonev/* (Pejuang).
type Handler struct{ svc *Service }

func NewHandler(svc *Service) *Handler { return &Handler{svc: svc} }

func actor(r *http.Request) audit.Entry {
	p, _ := auth.PrincipalFrom(r.Context())
	return audit.Entry{UserID: audit.Actor(p.UserID), IP: audit.ClientIP(r)}
}

func employee(r *http.Request) uuid.UUID {
	p, _ := auth.PrincipalFrom(r.Context())
	return p.EmployeeID
}

func (h *Handler) ListPeriods(w http.ResponseWriter, r *http.Request) error {
	out, err := h.svc.ListPeriods(r.Context())
	if err != nil {
		return err
	}
	return httpx.Data(w, http.StatusOK, out)
}

func (h *Handler) CreatePeriod(w http.ResponseWriter, r *http.Request) error {
	var in PeriodInput
	if err := httpx.Decode(r, &in); err != nil {
		return err
	}
	out, err := h.svc.CreatePeriod(r.Context(), actor(r), in)
	if err != nil {
		return err
	}
	return httpx.Data(w, http.StatusCreated, out)
}

func (h *Handler) Period(w http.ResponseWriter, r *http.Request) error {
	id, err := httpx.PathID(r)
	if err != nil {
		return err
	}
	out, err := h.svc.Period(r.Context(), id)
	if err != nil {
		return err
	}
	return httpx.Data(w, http.StatusOK, out)
}

func (h *Handler) UpdatePeriod(w http.ResponseWriter, r *http.Request) error {
	id, err := httpx.PathID(r)
	if err != nil {
		return err
	}
	var in PeriodInput
	if err := httpx.Decode(r, &in); err != nil {
		return err
	}
	out, err := h.svc.UpdatePeriod(r.Context(), actor(r), id, in)
	if err != nil {
		return err
	}
	return httpx.Data(w, http.StatusOK, out)
}

func (h *Handler) DeletePeriod(w http.ResponseWriter, r *http.Request) error {
	id, err := httpx.PathID(r)
	if err != nil {
		return err
	}
	if err := h.svc.DeletePeriod(r.Context(), actor(r), id); err != nil {
		return err
	}
	return httpx.NoContent(w)
}

func (h *Handler) transition(w http.ResponseWriter, r *http.Request, fn func(*http.Request, audit.Entry, uuid.UUID) error) error {
	id, err := httpx.PathID(r)
	if err != nil {
		return err
	}
	if err := fn(r, actor(r), id); err != nil {
		return err
	}
	out, err := h.svc.Period(r.Context(), id)
	if err != nil {
		return err
	}
	return httpx.Data(w, http.StatusOK, out)
}

func (h *Handler) Open(w http.ResponseWriter, r *http.Request) error {
	return h.transition(w, r, func(r *http.Request, e audit.Entry, id uuid.UUID) error { return h.svc.Open(r.Context(), e, id) })
}

func (h *Handler) Close(w http.ResponseWriter, r *http.Request) error {
	return h.transition(w, r, func(r *http.Request, e audit.Entry, id uuid.UUID) error { return h.svc.Close(r.Context(), e, id) })
}

func (h *Handler) Progress(w http.ResponseWriter, r *http.Request) error {
	id, err := httpx.PathID(r)
	if err != nil {
		return err
	}
	out, err := h.svc.Progress(r.Context(), id)
	if err != nil {
		return err
	}
	return httpx.Data(w, http.StatusOK, out)
}

func (h *Handler) Results(w http.ResponseWriter, r *http.Request) error {
	id, err := httpx.PathID(r)
	if err != nil {
		return err
	}
	out, err := h.svc.Results(r.Context(), id)
	if err != nil {
		return err
	}
	return httpx.Data(w, http.StatusOK, out)
}

// Current: data null bila tidak ada e-monev yang perlu diisi.
func (h *Handler) Current(w http.ResponseWriter, r *http.Request) error {
	out, err := h.svc.Current(r.Context(), employee(r))
	if err != nil {
		return err
	}
	return httpx.Data(w, http.StatusOK, out)
}

func (h *Handler) Submit(w http.ResponseWriter, r *http.Request) error {
	var in SubmitInput
	if err := httpx.Decode(r, &in); err != nil {
		return err
	}
	if err := h.svc.Submit(r.Context(), actor(r), employee(r), in); err != nil {
		return err
	}
	return httpx.NoContent(w)
}

func (h *Handler) MyResults(w http.ResponseWriter, r *http.Request) error {
	out, err := h.svc.MyResults(r.Context(), employee(r))
	if err != nil {
		return err
	}
	return httpx.Data(w, http.StatusOK, out)
}
