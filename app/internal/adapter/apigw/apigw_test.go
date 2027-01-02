package apigw

import (
	"encoding/base64"
	"encoding/json"
	"io"
	"net/http"
	"slices"
	"testing"

	"github.com/aws/aws-lambda-go/events"
)

// capture は受け取ったリクエストと本文を控えるハンドラーを返す。
func capture(t *testing.T, got **http.Request, body *string) http.Handler {
	t.Helper()
	return http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		b, err := io.ReadAll(r.Body)
		if err != nil {
			t.Errorf("read body: %v", err)
		}
		*got, *body = r, string(b)
	})
}

func newEvent(method, rawPath string) events.APIGatewayV2HTTPRequest {
	var event events.APIGatewayV2HTTPRequest
	event.RawPath = rawPath
	event.RequestContext.HTTP.Method = method
	return event
}

// API Gateway が実際に送る JSON の形から変換できることを確かめる。
func TestRequest(t *testing.T) {
	const payload = `{
		"version": "2.0",
		"routeKey": "$default",
		"rawPath": "/videos",
		"rawQueryString": "tag=a&tag=b%20c",
		"cookies": ["session=abc", "theme=dark"],
		"headers": {"host": "example.com", "content-type": "text/plain", "x-multi": "1,2"},
		"requestContext": {"http": {"method": "POST", "path": "/videos", "sourceIp": "192.0.2.1"}},
		"body": "hello",
		"isBase64Encoded": false
	}`
	var event events.APIGatewayV2HTTPRequest
	if err := json.Unmarshal([]byte(payload), &event); err != nil {
		t.Fatal(err)
	}

	var req *http.Request
	var body string
	if _, err := NewHandler(capture(t, &req, &body))(t.Context(), event); err != nil {
		t.Fatal(err)
	}

	if req.Method != http.MethodPost || req.URL.Path != "/videos" {
		t.Errorf("request = %s %s, want POST /videos", req.Method, req.URL.Path)
	}
	if got, want := req.URL.Query()["tag"], []string{"a", "b c"}; !slices.Equal(got, want) {
		t.Errorf("query tag = %q, want %q", got, want)
	}
	if c, err := req.Cookie("theme"); err != nil || c.Value != "dark" {
		t.Errorf("cookie theme = %v, %v, want dark", c, err)
	}
	if req.Host != "example.com" {
		t.Errorf("host = %q, want example.com", req.Host)
	}
	if got := req.Header.Get("X-Multi"); got != "1,2" {
		t.Errorf("X-Multi = %q, want 1,2", got)
	}
	if req.RemoteAddr != "192.0.2.1" {
		t.Errorf("remote addr = %q, want 192.0.2.1", req.RemoteAddr)
	}
	if body != "hello" {
		t.Errorf("body = %q, want hello", body)
	}
}

func TestRequestPath(t *testing.T) {
	tests := []struct {
		name    string
		rawPath string
		want    string
	}{
		{name: "そのまま", rawPath: "/videos/1", want: "/videos/1"},
		{name: "エンコードされている", rawPath: "/videos/%E5%8B%95%E7%94%BB", want: "/videos/動画"},
		{name: "デコード済み", rawPath: "/videos/動画", want: "/videos/動画"},
		{name: "デコードできない", rawPath: "/100%", want: "/100%"},
		{name: "ホスト名に見える", rawPath: "//evil.example/x", want: "//evil.example/x"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var req *http.Request
			var body string
			if _, err := NewHandler(capture(t, &req, &body))(t.Context(), newEvent(http.MethodGet, tt.rawPath)); err != nil {
				t.Fatal(err)
			}
			if req.URL.Path != tt.want {
				t.Errorf("path = %q, want %q", req.URL.Path, tt.want)
			}
			if req.URL.Host != "" {
				t.Errorf("url host = %q, want empty", req.URL.Host)
			}
		})
	}
}

func TestRequestBase64Body(t *testing.T) {
	event := newEvent(http.MethodPost, "/")
	event.Body = base64.StdEncoding.EncodeToString([]byte{0xff, 0x00})
	event.IsBase64Encoded = true

	var req *http.Request
	var body string
	h := NewHandler(capture(t, &req, &body))
	if _, err := h(t.Context(), event); err != nil {
		t.Fatal(err)
	}
	if body != "\xff\x00" {
		t.Errorf("body = %q, want %q", body, "\xff\x00")
	}

	event.Body = "!"
	if _, err := h(t.Context(), event); err == nil {
		t.Error("壊れた base64 なのにエラーにならない")
	}
}

func TestResponse(t *testing.T) {
	h := NewHandler(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Add("Vary", "Cookie")
		w.Header().Add("Vary", "HX-Request")
		http.SetCookie(w, &http.Cookie{Name: "a", Value: "1"})
		http.SetCookie(w, &http.Cookie{Name: "b", Value: "2"})
		w.WriteHeader(http.StatusCreated)
		w.Header().Set("X-Late", "1")
		_, _ = io.WriteString(w, "動画")
	}))
	res, err := h(t.Context(), newEvent(http.MethodGet, "/"))
	if err != nil {
		t.Fatal(err)
	}

	if res.StatusCode != http.StatusCreated {
		t.Errorf("status = %d, want 201", res.StatusCode)
	}
	if got := res.Headers["Vary"]; got != "Cookie,HX-Request" {
		t.Errorf("Vary = %q, want Cookie,HX-Request", got)
	}
	if want := []string{"a=1", "b=2"}; !slices.Equal(res.Cookies, want) {
		t.Errorf("cookies = %q, want %q", res.Cookies, want)
	}
	for _, name := range []string{"Set-Cookie", "X-Late"} {
		if _, ok := res.Headers[name]; ok {
			t.Errorf("headers に %s が入っている", name)
		}
	}
	if res.Body != "動画" || res.IsBase64Encoded {
		t.Errorf("body = %q (base64 %t), want 動画", res.Body, res.IsBase64Encoded)
	}
}

func TestResponseDefaults(t *testing.T) {
	tests := []struct {
		name            string
		body            []byte
		wantBody        string
		wantBase64      bool
		wantContentType string
	}{
		{name: "何も書かない", wantBody: ""},
		{name: "Content-Type を推測する", body: []byte("<html></html>"), wantBody: "<html></html>", wantContentType: "text/html; charset=utf-8"},
		{name: "バイナリは base64", body: []byte{0xff, 0xd8, 0xff}, wantBody: "/9j/", wantBase64: true, wantContentType: "image/jpeg"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h := NewHandler(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				if tt.body != nil {
					_, _ = w.Write(tt.body)
				}
			}))
			res, err := h(t.Context(), newEvent(http.MethodGet, "/"))
			if err != nil {
				t.Fatal(err)
			}
			if res.StatusCode != http.StatusOK {
				t.Errorf("status = %d, want 200", res.StatusCode)
			}
			if res.Body != tt.wantBody || res.IsBase64Encoded != tt.wantBase64 {
				t.Errorf("body = %q (base64 %t), want %q (base64 %t)", res.Body, res.IsBase64Encoded, tt.wantBody, tt.wantBase64)
			}
			if got := res.Headers["Content-Type"]; got != tt.wantContentType {
				t.Errorf("Content-Type = %q, want %q", got, tt.wantContentType)
			}
		})
	}
}
