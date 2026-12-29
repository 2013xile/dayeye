package server

import (
	"encoding/json"
	"errors"
	"net/http"
	"slices"

	"github.com/2013xile/dayeye/core/auth"
	transport "github.com/2013xile/dayeye/core/server"
)

type deviceSession struct{ subject, token string }

func (a *app) authenticate(origins []string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Cache-Control", "no-store")
			if r.Header.Get("Authorization") != "" {
				token := auth.BearerToken(r)
				subject, err := a.store.DeviceSubject(r.Context(), token)
				if errors.Is(err, auth.ErrDenied) {
					fail(w, r, 401)
					return
				}
				if err != nil {
					fail(w, r, 500)
					return
				}
				// Never combine a CLI identity with ambient browser credentials.
				r.Header.Del("Cookie")
				r = r.WithContext(auth.WithActor(r.Context(), deviceSession{subject, token}))
			} else if r.Method != "GET" && r.Method != "HEAD" && !slices.Contains(origins, r.Header.Get("Origin")) {
				fail(w, r, 403)
				return
			}
			// Count malformed login attempts before Huma validates the request.
			if r.Method == "POST" && r.URL.Path == "/api/session" && !a.limit.Allow("ip:"+transport.ClientIP(r)) {
				fail(w, r, 429)
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

func (a *app) approve(w http.ResponseWriter, r *http.Request) {
	if r.Header.Get("Authorization") != "" {
		fail(w, r, 403)
		return
	}
	actor, problem := a.actor(r.Context())
	if problem != nil {
		writeProblem(w, r, problem)
		return
	}
	var decision struct {
		Code    string `json:"code"`
		Approve *bool  `json:"approve"`
	}
	if json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096)).Decode(&decision) != nil || decision.Approve == nil || decision.Code == "" {
		fail(w, r, 422)
		return
	}
	var err error
	if *decision.Approve {
		err = a.devices.ApproveDevice(r.Context(), decision.Code, actor.ID)
	} else {
		err = a.devices.DenyDevice(decision.Code)
	}
	if err != nil {
		writeProblem(w, r, coded(400, "expired_token", "The code is invalid or has expired."))
		return
	}
	w.WriteHeader(204)
}
