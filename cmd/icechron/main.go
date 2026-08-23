// Command icechron 冰芯气泡年代层位推断服务。
//
// 用法：
//
//	go run ./cmd/icechron --smoke-test          # 离线自检（含持久化重启恢复验证）
//	go run ./cmd/icechron --addr :8080 --db ./icechron.db   # 启动 HTTP 服务
package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"task196-bubblechron/internal/httpapi"
	"task196-bubblechron/internal/service"
	"task196-bubblechron/internal/store"
)

func main() {
	addr := flag.String("addr", ":8080", "HTTP 监听地址")
	dbPath := flag.String("db", "./icechron.db", "SQLite 数据库路径")
	smoke := flag.Bool("smoke-test", false, "运行离线自检后退出")
	flag.Parse()

	if *smoke {
		report, err := service.RunSmokeTest(*dbPath)
		fmt.Print(service.FormatSmokeReport(report))
		if err != nil {
			fmt.Fprintf(os.Stderr, "smoke-test 失败: %v\n", err)
			os.Exit(1)
		}
		fmt.Println("smoke-test PASS")
		os.Exit(0)
	}

	if err := serve(*addr, *dbPath); err != nil {
		log.Fatalf("服务启动失败: %v", err)
	}
}

// serve 打开数据库并启动 HTTP 服务，支持优雅退出。
func serve(addr, dbPath string) error {
	st, err := store.Open(store.Options{Path: dbPath})
	if err != nil {
		return err
	}
	defer st.Close()

	app := service.NewApp(st)
	handler := httpapi.NewHandler(app)

	server := &http.Server{
		Addr:              addr,
		Handler:           handler,
		ReadHeaderTimeout: 10 * time.Second,
	}

	// 优雅退出。
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	go func() {
		<-ctx.Done()
		log.Println("收到退出信号，优雅关闭…")
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = server.Shutdown(shutdownCtx)
	}()

	log.Printf("task196-bubblechron 服务已启动: http://%s (db=%s)", addr, dbPath)
	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		return err
	}
	return nil
}
