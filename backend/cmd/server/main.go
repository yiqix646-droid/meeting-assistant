package main

import (
	"log"
	"os"

	"meeting-assistant/internal/config"
	"meeting-assistant/internal/handler"
	"meeting-assistant/internal/repository"
	"meeting-assistant/internal/service"
	"meeting-assistant/internal/worker"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"gorm.io/driver/sqlserver"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("load config: %v", err)
	}

	if err := os.MkdirAll(cfg.StoragePath, 0755); err != nil {
		log.Fatalf("create storage: %v", err)
	}

	db, err := gorm.Open(sqlserver.Open(cfg.DSN()), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Info),
	})
	if err != nil {
		log.Fatalf("connect database: %v", err)
	}

	repo := repository.New(db)
	if err := repo.AutoMigrate(); err != nil {
		log.Fatalf("auto migrate: %v", err)
	}

	svc := service.New(repo, cfg)
	w := worker.New(repo, cfg)
	w.Start()

	gin.SetMode(cfg.GinMode)
	r := gin.Default()
	r.MaxMultipartMemory = 100 << 20 // 100MB upload limit

	r.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"http://localhost:5173", "http://127.0.0.1:5173"},
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Authorization"},
		AllowCredentials: true,
	}))

	h := handler.New(svc)
	h.RegisterRoutes(r)

	addr := ":" + cfg.ServerPort
	log.Printf("server listening on %s", addr)
	if err := r.Run(addr); err != nil {
		log.Fatalf("run server: %v", err)
	}
}
