package api

import (
	"encoding/json"
	"net/http/httptest"
	"strings"
	"task-board/service"
	"task-board/store"
	"testing"
)

func setup() *Handler { return New(service.New(store.New())) }
func req(h *Handler, method, path, body string) *httptest.ResponseRecorder {
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest(method, path, strings.NewReader(body)))
	return w
}
func TestRoutesAndLifecycle(t *testing.T) {
	h := setup()
	w := req(h, "POST", "/tasks", `{"title":"  Write tests  ","priority":"high"}`)
	if w.Code != 201 {
		t.Fatal(w.Code, w.Body)
	}
	var created map[string]any
	if e := json.Unmarshal(w.Body.Bytes(), &created); e != nil {
		t.Fatal(e)
	}
	if created["id"] != float64(1) || created["title"] != "Write tests" || created["completed"] != false {
		t.Fatal(created)
	}
	w = req(h, "GET", "/tasks?priority=high&completed=false", "")
	if w.Code != 200 || !strings.Contains(w.Body.String(), "Write tests") {
		t.Fatal(w.Code, w.Body)
	}
	w = req(h, "PATCH", "/tasks/1", `{"completed":true}`)
	if w.Code != 200 || !strings.Contains(w.Body.String(), `"completed":true`) {
		t.Fatal(w.Code, w.Body)
	}
	w = req(h, "DELETE", "/tasks/1", "")
	if w.Code != 204 || w.Body.Len() != 0 {
		t.Fatal(w.Code, w.Body)
	}
	w = req(h, "GET", "/tasks", "")
	if w.Code != 200 || w.Body.String() != "[]\n" {
		t.Fatal(w.Code, w.Body)
	}
	w = req(h, "POST", "/tasks", `{"title":"next","priority":"normal"}`)
	if !strings.Contains(w.Body.String(), `"id":2`) {
		t.Fatal(w.Body)
	}
}
func TestValidationAndNotFound(t *testing.T) {
	h := setup()
	for _, tc := range []struct {
		method, path, body string
		status             int
		msg                string
	}{{"POST", "/tasks", `{"title":" ","priority":"bad"}`, 400, "InvalidTitle"}, {"POST", "/tasks", "{", 400, "malformed JSON"}, {"GET", "/tasks?priority=urgent", "", 400, "invalid filter"}, {"GET", "/tasks?completed=perhaps", "", 400, "invalid filter"}, {"PATCH", "/tasks/no", `{}`, 400, "invalid task ID"}, {"PATCH", "/tasks/1", `{"completed":false}`, 400, "invalid completion request"}, {"PATCH", "/tasks/1", `{"completed":true}`, 404, "TaskNotFound"}, {"DELETE", "/tasks/0", "", 400, "invalid task ID"}, {"DELETE", "/tasks/1", "", 404, "TaskNotFound"}} {
		w := req(h, tc.method, tc.path, tc.body)
		if w.Code != tc.status || !strings.Contains(w.Body.String(), tc.msg) {
			t.Errorf("%s %s: got %d %s", tc.method, tc.path, w.Code, w.Body)
		}
	}
}
