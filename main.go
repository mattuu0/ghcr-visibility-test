// サンプルの Web アプリ。ビルドから公開までの流れを確かめるためのもの。
package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"time"
)

// home は、あいさつと、現在の時刻を返す。
func home(writer http.ResponseWriter, request *http.Request) {
	writer.Header().Set("Content-Type", "text/plain; charset=utf-8")
	fmt.Fprintf(writer, "こんにちは、launchs!\n自動更新のお試しです(2 回目: 知らせの確認)。\n現在の時刻: %s\n", time.Now().Format(time.RFC3339))
}

// main は、PORT(指定が無ければ 8080)で待ち受ける。
func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", home)
	server := &http.Server{Addr: ":" + port, Handler: mux, ReadHeaderTimeout: 10 * time.Second}
	log.Printf("ポート %s で待ち受けます", port)
	log.Fatal(server.ListenAndServe())
}
