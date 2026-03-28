package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"github.com/bennett/mac-manager/internal/config"
	"github.com/bennett/mac-manager/internal/database"
	"github.com/bennett/mac-manager/internal/handlers"
	"github.com/bennett/mac-manager/internal/middleware"
	"github.com/gorilla/mux"
)

func main() {
	// 加载配置
	cfg := config.Load()

	// 连接数据库
	db, err := database.Connect(cfg.DBHost, cfg.DBPort, cfg.DBUser, cfg.DBPassword, cfg.DBName)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer db.Close()

	log.Printf("Connected to PostgreSQL at %s:%d/%s", cfg.DBHost, cfg.DBPort, cfg.DBName)

	// 初始化路由
	r := mux.NewRouter()

	// 健康检查
	r.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"status": "healthy"}`))
	}).Methods("GET")

	// API v1 路由
	v1 := r.PathPrefix("/api/v1").Subrouter()

	// API Key 认证中间件
	auth := middleware.NewAPIKeyAuth(cfg.APIKeys)

	// MAC 号段管理
	rangeHandler := handlers.NewRangeHandler(db.DB)
	v1.HandleFunc("/ranges/import", auth.Middleware(rangeHandler.Import)).Methods("POST")
	v1.HandleFunc("/ranges/{range_id:[0-9]+}/bind", auth.Middleware(rangeHandler.Bind)).Methods("POST")
	v1.HandleFunc("/ranges/{range_id:[0-9]+}/recycle", auth.Middleware(rangeHandler.Recycle)).Methods("POST")
	v1.HandleFunc("/ranges/{range_id:[0-9]+}", auth.Middleware(rangeHandler.Get)).Methods("GET")
	v1.HandleFunc("/ranges", auth.Middleware(rangeHandler.List)).Methods("GET")
	v1.HandleFunc("/ranges/{range_id:[0-9]+}/bind", auth.Middleware(rangeHandler.Bind)).Methods("POST")
	v1.HandleFunc("/ranges/{range_id:[0-9]+}/recycle", auth.Middleware(rangeHandler.Recycle)).Methods("POST")

	// 激活回调
	activateHandler := handlers.NewActivateHandler(db.DB)
	v1.HandleFunc("/activate", auth.Middleware(activateHandler.Activate)).Methods("POST")

	// 告警管理
	alertHandler := handlers.NewAlertHandler(db.DB)
	v1.HandleFunc("/alerts", auth.Middleware(alertHandler.List)).Methods("GET")
	v1.HandleFunc("/alerts/{alert_id:[0-9]+}/acknowledge", auth.Middleware(alertHandler.Acknowledge)).Methods("POST")

	// 启动服务器
	addr := fmt.Sprintf("%s:%d", cfg.ServerHost, cfg.ServerPort)
	log.Printf("Starting MAC Manager API server on %s", addr)

	// 优雅关闭
	go func() {
		sigChan := make(chan os.Signal, 1)
		signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
		<-sigChan
		log.Println("Shutting down server...")
		db.Close()
		os.Exit(0)
	}()

	if err := http.ListenAndServe(addr, r); err != nil {
		log.Fatalf("Server failed: %v", err)
	}
}
