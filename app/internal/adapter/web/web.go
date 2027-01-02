// Package web は HTTP のルーティングと画面の描画を受け持つ。
package web

import (
	"io"
	"log/slog"
	"net/http"
)

// NewHandler はアプリのすべてのルートを持つハンドラーを返す。
func NewHandler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", hello)
	return mux
}

func hello(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	if _, err := io.WriteString(w, "Hello\n"); err != nil {
		slog.ErrorContext(r.Context(), "write response", "error", err)
	}
}
