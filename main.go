package main

import (
	"embed"
	"fmt"
	"io/fs"
	"net/http"
	"os"

	"markdown-browser/config"
	"markdown-browser/controller"

	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
)

//go:embed templates/*
var templateFS embed.FS

func main() {
	config.Load()

	r := gin.Default()

	templates, err := fs.Sub(templateFS, "templates")
	if err != nil {
		logrus.Fatalf("Failed to load templates: %v", err)
	}
	r.LoadHTMLFS(http.FS(templates), "*")

	// 注册健康检查
	r.GET("/health", controller.Health)
	r.GET("/view", controller.ViewMarkdown)

	// 预留中间件示例（取消注释使用）
	// r.Use(controller.ExampleMiddleware)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	logrus.Infof("Server starting on port %s", port)
	if err := r.Run(fmt.Sprintf(":%s", port)); err != nil {
		logrus.Fatalf("Failed to start server: %v", err)
	}
}
