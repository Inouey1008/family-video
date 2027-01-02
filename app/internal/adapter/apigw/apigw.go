// Package apigw は API Gateway (HTTP API、payload 2.0) のイベントと net/http を変換する。
package apigw

import (
	"bytes"
	"context"
	"encoding/base64"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"unicode/utf8"

	"github.com/aws/aws-lambda-go/events"
)

// HandlerFunc は lambda.Start に渡す関数の型。
type HandlerFunc func(context.Context, events.APIGatewayV2HTTPRequest) (events.APIGatewayV2HTTPResponse, error)

// NewHandler は h を、HTTP API のイベントで呼べるようにする。
func NewHandler(h http.Handler) HandlerFunc {
	return func(ctx context.Context, event events.APIGatewayV2HTTPRequest) (events.APIGatewayV2HTTPResponse, error) {
		req, err := newRequest(ctx, event)
		if err != nil {
			return events.APIGatewayV2HTTPResponse{}, fmt.Errorf("convert event to request: %w", err)
		}
		w := &responseWriter{header: http.Header{}}
		h.ServeHTTP(w, req)
		return w.response(), nil
	}
}

func newRequest(ctx context.Context, event events.APIGatewayV2HTTPRequest) (*http.Request, error) {
	body := []byte(event.Body)
	if event.IsBase64Encoded {
		decoded, err := base64.StdEncoding.DecodeString(event.Body)
		if err != nil {
			return nil, fmt.Errorf("decode body: %w", err)
		}
		body = decoded
	}

	req, err := http.NewRequestWithContext(ctx, event.RequestContext.HTTP.Method, "/", bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	req.URL = requestURL(event)
	req.RequestURI = req.URL.RequestURI()
	req.RemoteAddr = event.RequestContext.HTTP.SourceIP

	// 同じ名前のヘッダーは、API Gateway がカンマでつないで 1 つにしている
	for name, value := range event.Headers {
		req.Header.Set(name, value)
	}
	// Cookie はヘッダーから外され、cookies に 1 件ずつ入っている
	if len(event.Cookies) > 0 {
		req.Header.Set("Cookie", strings.Join(event.Cookies, "; "))
	}
	// net/http のサーバーと同じく、Host はヘッダーから外して req.Host に入れる
	req.Host = req.Header.Get("Host")
	req.Header.Del("Host")

	return req, nil
}

// requestURL は rawPath と rawQueryString から URL を作る。
// rawPath がエンコードされていても、デコード済みでも受け付ける。
func requestURL(event events.APIGatewayV2HTTPRequest) *url.URL {
	u := &url.URL{Path: event.RawPath, RawQuery: event.RawQueryString}
	if decoded, err := url.PathUnescape(event.RawPath); err == nil {
		u.Path = decoded
		u.RawPath = event.RawPath
	}
	return u
}

// responseWriter はレスポンスをメモリにためる http.ResponseWriter。
type responseWriter struct {
	header http.Header
	sent   http.Header // WriteHeader を呼んだ時点のヘッダー。あとからの変更は反映しない
	status int
	body   bytes.Buffer
}

func (w *responseWriter) Header() http.Header { return w.header }

func (w *responseWriter) WriteHeader(status int) {
	if w.status != 0 {
		return
	}
	w.status = status
	w.sent = w.header.Clone()
}

func (w *responseWriter) Write(b []byte) (int, error) {
	if w.status == 0 {
		if w.header.Get("Content-Type") == "" {
			w.header.Set("Content-Type", http.DetectContentType(b))
		}
		w.WriteHeader(http.StatusOK)
	}
	return w.body.Write(b)
}

func (w *responseWriter) response() events.APIGatewayV2HTTPResponse {
	w.WriteHeader(http.StatusOK) // ハンドラーが何も書かなかったときは 200

	res := events.APIGatewayV2HTTPResponse{
		StatusCode: w.status,
		Headers:    make(map[string]string, len(w.sent)),
		Cookies:    w.sent.Values("Set-Cookie"),
	}
	for name, values := range w.sent {
		if name != "Set-Cookie" {
			res.Headers[name] = strings.Join(values, ",")
		}
	}

	// 本文は JSON の文字列で返すので、UTF-8 でないものだけ base64 にする
	if utf8.Valid(w.body.Bytes()) {
		res.Body = w.body.String()
	} else {
		res.Body = base64.StdEncoding.EncodeToString(w.body.Bytes())
		res.IsBase64Encoded = true
	}
	return res
}
