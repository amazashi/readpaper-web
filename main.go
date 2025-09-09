package main

import (
	"log"
	"net/http"
	"readpaper/handlers"

	"github.com/gin-gonic/gin"
)

func main() {
	// 设置Gin模式
	gin.SetMode(gin.ReleaseMode)

	// 创建Gin引擎
	r := gin.Default()

	// 加载HTML模板
	r.LoadHTMLGlob("templates/*")

	// 静态文件服务
	r.Static("/static", "./static")

	// 创建处理器
	pageHandler := handlers.NewPageHandler()
	fileHandler := handlers.NewFileHandler()

	// 页面路由
	r.GET("/", pageHandler.Index)
	r.GET("/reader/:name", pageHandler.Reader)

	// API路由
	api := r.Group("/api")
	{
		api.POST("/scan", fileHandler.ScanDirectory)
		api.GET("/documents", fileHandler.GetDocuments)
		api.GET("/document/:name", fileHandler.GetDocument)
	}

	// 健康检查
	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"status":  "ok",
			"message": "ReadPaper服务运行正常",
		})
	})

	// 启动服务器
	port := ":8095" //禁止修改这个
	log.Printf("ReadPaper服务启动成功，访问地址: http://localhost%s", port)
	log.Printf("健康检查地址: http://localhost%s/health", port)

	if err := r.Run(port); err != nil {
		log.Fatal("启动服务器失败:", err)
	}
}
