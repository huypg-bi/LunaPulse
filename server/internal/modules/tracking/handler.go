package tracking

import (
	"context"
	"errors"
	"net/http"

	"github.com/go-chi/chi/v5"

	"lunapulse/server/internal/modules/cycle"
	"lunapulse/server/internal/modules/dailylog"
	"lunapulse/server/internal/modules/triage"
	"lunapulse/server/internal/platform/dates"
	"lunapulse/server/internal/platform/httpx"
)

// Routes mounts the API for the user identified by userID(request).
func Routes(r chi.Router, s *Service, userID func(*http.Request) string) {
	r.Get("/dashboard", func(w http.ResponseWriter, req *http.Request) {
		out, err := s.Dashboard(req.Context(), userID(req))
		respond(w, req, out, err)
	})

	r.Put("/logs/{date}", func(w http.ResponseWriter, req *http.Request) {
		date, err := dates.Parse(chi.URLParam(req, "date"))
		if err != nil {
			respond(w, req, nil, invalid("Ngày không đúng định dạng."))
			return
		}
		var entry dailylog.Log
		if err := httpx.Decode(w, req, &entry); err != nil {
			respond(w, req, nil, invalid("Dữ liệu gửi lên không hợp lệ."))
			return
		}
		entry.Date = date
		out, err := s.SaveCheckin(req.Context(), userID(req), entry)
		respond(w, req, out, err)
	})

	period := func(action func(context.Context, string, dates.Date) error) http.HandlerFunc {
		return func(w http.ResponseWriter, req *http.Request) {
			var body struct {
				Date dates.Date `json:"date"`
			}
			if err := httpx.Decode(w, req, &body); err != nil || body.Date.IsZero() {
				respond(w, req, nil, invalid("Hãy chọn một ngày hợp lệ."))
				return
			}
			err := action(req.Context(), userID(req), body.Date)
			respond(w, req, map[string]bool{"ok": true}, err)
		}
	}
	r.Post("/cycles/start", period(s.StartPeriod))
	r.Post("/cycles/end", period(s.EndPeriod))

	r.Delete("/logs/{date}", func(w http.ResponseWriter, req *http.Request) {
		date, err := dates.Parse(chi.URLParam(req, "date"))
		if err != nil {
			respond(w, req, nil, invalid("Ngày không đúng định dạng."))
			return
		}
		err = s.DeleteCheckin(req.Context(), userID(req), date)
		respond(w, req, map[string]bool{"ok": true}, err)
	})

	// The month is a path segment because the web proxy forwards paths only.
	r.Get("/calendar", func(w http.ResponseWriter, req *http.Request) {
		out, err := s.Calendar(req.Context(), userID(req), "")
		respond(w, req, out, err)
	})
	r.Get("/calendar/{month}", func(w http.ResponseWriter, req *http.Request) {
		out, err := s.Calendar(req.Context(), userID(req), chi.URLParam(req, "month"))
		respond(w, req, out, err)
	})

	r.Put("/cycles/{id}", func(w http.ResponseWriter, req *http.Request) {
		var body struct {
			StartDate dates.Date  `json:"start_date"`
			EndDate   *dates.Date `json:"end_date"`
		}
		if err := httpx.Decode(w, req, &body); err != nil || body.StartDate.IsZero() {
			respond(w, req, nil, invalid("Hãy chọn một ngày hợp lệ."))
			return
		}
		err := s.UpdatePeriod(req.Context(), userID(req), chi.URLParam(req, "id"), body.StartDate, body.EndDate)
		respond(w, req, map[string]bool{"ok": true}, err)
	})

	r.Delete("/cycles/{id}", func(w http.ResponseWriter, req *http.Request) {
		err := s.DeletePeriod(req.Context(), userID(req), chi.URLParam(req, "id"))
		respond(w, req, map[string]bool{"ok": true}, err)
	})

	r.Get("/cycles/latest-review", func(w http.ResponseWriter, req *http.Request) {
		out, err := s.LatestReview(req.Context(), userID(req))
		respond(w, req, map[string]any{"review": out}, err)
	})
	r.Get("/cycles/{id}/review", func(w http.ResponseWriter, req *http.Request) {
		out, err := s.Review(req.Context(), userID(req), chi.URLParam(req, "id"))
		respond(w, req, map[string]any{"review": out}, err)
	})

	r.Get("/advice", func(w http.ResponseWriter, req *http.Request) {
		out, err := s.Advice(req.Context(), userID(req))
		respond(w, req, out, err)
	})

	r.Get("/summary", func(w http.ResponseWriter, req *http.Request) {
		out, err := s.DoctorSummary(req.Context(), userID(req))
		respond(w, req, out, err)
	})

	r.Post("/alerts/{id}/ack", func(w http.ResponseWriter, req *http.Request) {
		err := s.AcknowledgeAlert(req.Context(), userID(req), chi.URLParam(req, "id"))
		respond(w, req, map[string]bool{"ok": true}, err)
	})
}

func respond(w http.ResponseWriter, req *http.Request, out any, err error) {
	var appErr *Error
	switch {
	case err == nil:
		httpx.JSON(w, http.StatusOK, out)
	case errors.As(err, &appErr):
		httpx.Error(w, appErr.Status, appErr.Code, appErr.Message)
	case errors.Is(err, cycle.ErrNotFound), errors.Is(err, dailylog.ErrNotFound), errors.Is(err, triage.ErrNotFound):
		httpx.Error(w, http.StatusNotFound, "not_found", "Không tìm thấy dữ liệu.")
	default:
		httpx.Internal(w, req, err)
	}
}
