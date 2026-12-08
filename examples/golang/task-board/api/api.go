package api

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
	"task-board/service"
	"task-board/types"
)

type Handler struct{ service *service.Service }

func New(s *service.Service) *Handler { return &Handler{service: s} }
func (h *Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	path := strings.Trim(r.URL.Path, "/")
	if path == "tasks" {
		switch r.Method {
		case http.MethodPost:
			h.create(w, r)
		case http.MethodGet:
			h.list(w, r)
		default:
			writeError(w, http.StatusNotFound, "NotFound")
		}
		return
	}
	parts := strings.Split(path, "/")
	if len(parts) != 2 || parts[0] != "tasks" {
		writeError(w, http.StatusNotFound, "NotFound")
		return
	}
	id, e := strconv.ParseInt(parts[1], 10, 64)
	if e != nil || id <= 0 {
		writeError(w, 400, "invalid task ID")
		return
	}
	switch r.Method {
	case http.MethodPatch:
		h.complete(w, r, types.TaskID(id))
	case http.MethodDelete:
		if e := h.service.DeleteTask(types.TaskID(id)); e != nil {
			writeError(w, 404, "TaskNotFound")
			return
		}
		w.WriteHeader(204)
	default:
		writeError(w, 404, "NotFound")
	}
}
func (h *Handler) create(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Title    string `json:"title"`
		Priority string `json:"priority"`
	}
	if !decode(w, r, &in) {
		return
	}
	t, e := h.service.CreateTask(in.Title, in.Priority)
	if e != nil {
		writeError(w, 400, e.Error())
		return
	}
	writeJSON(w, 201, t)
}
func (h *Handler) list(w http.ResponseWriter, r *http.Request) {
	var f types.Filter
	if v := r.URL.Query().Get("priority"); v != "" {
		p := types.Priority(strings.ToLower(v))
		if p != types.Low && p != types.Normal && p != types.High {
			writeError(w, 400, "invalid filter")
			return
		}
		f.Priority = &p
	}
	if v := r.URL.Query().Get("completed"); v != "" {
		b, e := strconv.ParseBool(v)
		if e != nil {
			writeError(w, 400, "invalid filter")
			return
		}
		f.Completed = &b
	}
	writeJSON(w, 200, h.service.ListTasks(f))
}
func (h *Handler) complete(w http.ResponseWriter, r *http.Request, id types.TaskID) {
	var in struct {
		Completed *bool `json:"completed"`
	}
	if !decode(w, r, &in) {
		return
	}
	if in.Completed == nil || !*in.Completed {
		writeError(w, 400, "invalid completion request")
		return
	}
	t, e := h.service.CompleteTask(id)
	if e != nil {
		writeError(w, 404, "TaskNotFound")
		return
	}
	writeJSON(w, 200, t)
}
func decode(w http.ResponseWriter, r *http.Request, v any) bool {
	d := json.NewDecoder(r.Body)
	d.DisallowUnknownFields()
	if e := d.Decode(v); e != nil {
		writeError(w, 400, "malformed JSON")
		return false
	}
	var extra any
	if e := d.Decode(&extra); e == nil {
		writeError(w, 400, "malformed JSON")
		return false
	}
	return true
}
func writeJSON(w http.ResponseWriter, status int, v any) {
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}
func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, types.ErrorBody{Error: message})
}
