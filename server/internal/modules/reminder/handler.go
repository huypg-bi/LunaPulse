package reminder

import (
	"errors"
	"net/http"

	"github.com/go-chi/chi/v5"

	"lunapulse/server/internal/platform/httpx"
)

// Routes mounts /reminder for the user identified by userID(request).
func Routes(r chi.Router, s *Service, userID func(*http.Request) string) {
	r.Get("/reminder", func(w http.ResponseWriter, req *http.Request) {
		out, err := s.Status(req.Context(), userID(req))
		respond(w, req, out, err)
	})
	r.Put("/reminder", func(w http.ResponseWriter, req *http.Request) {
		var body struct {
			Time         string       `json:"time"`
			Subscription Subscription `json:"subscription"`
		}
		if err := httpx.Decode(w, req, &body); err != nil {
			httpx.Error(w, http.StatusBadRequest, "invalid_request", "Dữ liệu gửi lên không hợp lệ.")
			return
		}
		err := s.Save(req.Context(), userID(req), body.Time, body.Subscription)
		respond(w, req, map[string]bool{"ok": true}, err)
	})
	r.Delete("/reminder", func(w http.ResponseWriter, req *http.Request) {
		err := s.Remove(req.Context(), userID(req))
		respond(w, req, map[string]bool{"ok": true}, err)
	})
	r.Post("/reminder/test", func(w http.ResponseWriter, req *http.Request) {
		err := s.Test(req.Context(), userID(req))
		respond(w, req, map[string]bool{"ok": true}, err)
	})
}

func respond(w http.ResponseWriter, req *http.Request, out any, err error) {
	switch {
	case err == nil:
		httpx.JSON(w, http.StatusOK, out)
	case errors.Is(err, ErrDisabled):
		httpx.Error(w, http.StatusServiceUnavailable, "reminder_off", "Máy chủ chưa bật tính năng nhắc nhở.")
	case errors.Is(err, ErrInvalidTime):
		httpx.Error(w, http.StatusBadRequest, "invalid_request", "Giờ nhắc chỉ nhận từ 19:00 đến 21:00.")
	case errors.Is(err, ErrInvalidEndpoint):
		httpx.Error(w, http.StatusBadRequest, "invalid_request", "Trình duyệt này chưa được hỗ trợ nhắc nhở.")
	case errors.Is(err, ErrNotFound):
		httpx.Error(w, http.StatusNotFound, "not_found", "Chưa bật nhắc nhở trên trình duyệt này.")
	default:
		httpx.Internal(w, req, err)
	}
}
