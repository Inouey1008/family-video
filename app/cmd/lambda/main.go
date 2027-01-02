// Command lambda はアプリの入口。Lambda の外で起動すると、手元用の HTTP サーバーになる。
package main

import (
	"log/slog"
	"net/http"
	"os"

	"github.com/aws/aws-lambda-go/lambda"

	"github.com/Inouey1008/family-video/app/internal/adapter/apigw"
	"github.com/Inouey1008/family-video/app/internal/adapter/web"
)

const localAddr = "localhost:8080"

func main() {
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, nil)))

	handler := web.NewHandler()

	// AWS_LAMBDA_RUNTIME_API は Lambda の実行環境が必ず設定する
	if os.Getenv("AWS_LAMBDA_RUNTIME_API") != "" {
		lambda.Start(apigw.NewHandler(handler))
		return
	}

	slog.Info("listening", "url", "http://"+localAddr)
	if err := http.ListenAndServe(localAddr, handler); err != nil {
		slog.Error("server stopped", "error", err)
		os.Exit(1)
	}
}
