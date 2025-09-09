package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// PageHandler 页面处理器
type PageHandler struct{}

// NewPageHandler 创建新的页面处理器
func NewPageHandler() *PageHandler {
	return &PageHandler{}
}

// Index 文献体检页面
func (h *PageHandler) Index(c *gin.Context) {
	c.HTML(http.StatusOK, "index.html", gin.H{
		"title": "文献体检页面",
	})
}

// Reader 文献阅读页面
func (h *PageHandler) Reader(c *gin.Context) {
	name := c.Param("name")
	c.HTML(http.StatusOK, "reader.html", gin.H{
		"title":        "文献阅读页面",
		"documentName": name,
	})
}