package handlers

import (
	"net/http"
	"readpaper/services"

	"github.com/gin-gonic/gin"
)

// FileHandler 文件处理器
type FileHandler struct {
	scanner *services.Scanner
}

// NewFileHandler 创建新的文件处理器
func NewFileHandler() *FileHandler {
	return &FileHandler{}
}

// ScanDirectory 扫描目录
func (h *FileHandler) ScanDirectory(c *gin.Context) {
	var req struct {
		Path string `json:"path" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "路径不能为空"})
		return
	}

	h.scanner = services.NewScanner(req.Path)
	documents, err := h.scanner.ScanDocuments()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "扫描目录失败: " + err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success":   true,
		"documents": documents,
		"count":     len(documents),
	})
}

// GetDocuments 获取文献列表
func (h *FileHandler) GetDocuments(c *gin.Context) {
	if h.scanner == nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "请先扫描目录"})
		return
	}

	documents, err := h.scanner.ScanDocuments()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "获取文献列表失败: " + err.Error()})
		return
	}

	c.JSON(http.StatusOK, documents)
}

// GetDocument 获取单个文献内容
func (h *FileHandler) GetDocument(c *gin.Context) {
	name := c.Param("name")
	if name == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "文献名称不能为空"})
		return
	}

	// 如果scanner为空，尝试使用默认路径
	if h.scanner == nil {
		// 使用当前工作目录下的test_documents作为默认扫描路径
		h.scanner = services.NewScanner("./test_documents")
	}

	content, err := h.scanner.GetDocumentContent(name)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "获取文献内容失败: " + err.Error()})
		return
	}

	if content == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "文献不存在"})
		return
	}

	c.JSON(http.StatusOK, content)
}
