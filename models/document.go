package models

import (
	"path/filepath"
	"strings"
	"time"
)

// Document 文献结构体
type Document struct {
	Name         string    `json:"name"`
	Path         string    `json:"path"`
	Status       string    `json:"status"`
	LastOpened   time.Time `json:"last_opened"`
	HasEnglish   bool      `json:"has_english"`
	HasChinese   bool      `json:"has_chinese"`
	HasSummary   bool      `json:"has_summary"`
	EnglishPath  string    `json:"english_path"`
	ChinesePath  string    `json:"chinese_path"`
	SummaryPath  string    `json:"summary_path"`
	PDFPath      string    `json:"pdf_path"`
}

// GetStatus 根据文件存在情况返回状态
func (d *Document) GetStatus() string {
	if d.HasEnglish && d.HasChinese && d.HasSummary {
		return "解析完成"
	} else if d.HasEnglish || d.HasChinese || d.HasSummary {
		return "解析中"
	}
	return "未开始"
}

// GetBaseName 获取文献基础名称（去除扩展名）
func GetBaseName(filename string) string {
	name := filepath.Base(filename)
	ext := filepath.Ext(name)
	return strings.TrimSuffix(name, ext)
}

// DocumentContent 文献内容结构体
type DocumentContent struct {
	Name    string `json:"name"`
	English string `json:"english"`
	Chinese string `json:"chinese"`
	Summary string `json:"summary"`
}