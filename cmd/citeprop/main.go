// citeprop 是学术引文更正传播影响证明服务：
// 研究诚信编辑登记文献版本、断言与引用关系，发布更正后
// 沿引用图计算影响并生成可审计的影响通告。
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

	"task176-citeprop/internal/httpapi"
	"task176-citeprop/internal/service"
	"task176-citeprop/internal/store"
)

func main() {
	addr := flag.String("addr", ":8080", "HTTP 监听地址")
	db := flag.String("db", "citeprop.db", "SQLite 数据库路径")
	smoke := flag.Bool("smoke-test", false, "运行离线自检后退出（不启动服务）")
	flag.Parse()

	if *smoke {
		// smoke-test 强制使用临时数据库，避免读到残留数据。
		if err := service.SelfCheck(""); err != nil {
			fmt.Fprintln(os.Stderr, "selfcheck FAILED:", err)
			os.Exit(1)
		}
		return
	}

	st, err := store.Open(*db)
	if err != nil {
		log.Fatalf("打开数据库失败: %v", err)
	}
	defer st.Close()

	svc := service.New(st)
	// 重启恢复：继续未完成的传播运行。
	if n, err := svc.ResumeIncomplete(); err == nil && n > 0 {
		log.Printf("重启恢复：继续 %d 个未完成传播运行", n)
	}

	srv := &http.Server{
		Addr:              *addr,
		Handler:           httpapi.NewServer(svc).Handler(),
		ReadHeaderTimeout: 10 * time.Second,
	}

	// 优雅停机。
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	go func() {
		log.Printf("citeprop 服务启动于 %s（db=%s）", *addr, *db)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("HTTP 服务错误: %v", err)
		}
	}()

	<-ctx.Done()
	log.Println("收到退出信号，正在关闭…")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_ = srv.Shutdown(shutdownCtx)
	log.Println("服务已退出")
}
