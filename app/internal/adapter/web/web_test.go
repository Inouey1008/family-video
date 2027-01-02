package web

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestHandler(t *testing.T) {
	tests := []struct {
		name       string
		method     string
		path       string
		wantStatus int
		wantBody   string
	}{
		{name: "トップは Hello を返す", method: http.MethodGet, path: "/", wantStatus: http.StatusOK, wantBody: "Hello\n"},
		{name: "ない画面は 404", method: http.MethodGet, path: "/unknown", wantStatus: http.StatusNotFound, wantBody: "404 page not found\n"},
		{name: "許していないメソッドは 405", method: http.MethodPost, path: "/", wantStatus: http.StatusMethodNotAllowed, wantBody: "Method Not Allowed\n"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := httptest.NewRecorder()
			NewHandler().ServeHTTP(rec, httptest.NewRequest(tt.method, tt.path, nil))

			if rec.Code != tt.wantStatus {
				t.Errorf("status = %d, want %d", rec.Code, tt.wantStatus)
			}
			if got := rec.Body.String(); got != tt.wantBody {
				t.Errorf("body = %q, want %q", got, tt.wantBody)
			}
		})
	}
}
