package services

import (
	"io/ioutil"
	"os"
	"path/filepath"
	"readpaper/models"
	"strings"
)

// Scanner 目录扫描器
type Scanner struct {
	RootPath string
}

// NewScanner 创建新的扫描器
func NewScanner(rootPath string) *Scanner {
	return &Scanner{
		RootPath: rootPath,
	}
}

// ScanDocuments 扫描目录中的文献
func (s *Scanner) ScanDocuments() ([]models.Document, error) {
	documents := make(map[string]*models.Document)
	
	err := filepath.Walk(s.RootPath, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		
		if info.IsDir() {
			return nil
		}
		
		filename := info.Name()
		baseName := models.GetBaseName(filename)
		
		// 检查是否是PDF文件
		if strings.HasSuffix(strings.ToLower(filename), ".pdf") {
			if _, exists := documents[baseName]; !exists {
				documents[baseName] = &models.Document{
					Name:        baseName,
					Path:        filepath.Dir(path),
					PDFPath:     path,
					LastOpened:  info.ModTime(),
				}
			} else {
				documents[baseName].PDFPath = path
			}
		}
		
		// 检查markdown文件
		if strings.HasSuffix(strings.ToLower(filename), ".md") {
			// 提取基础名称（去除-en, -cn, -readed后缀）
			var docBaseName string
			if strings.HasSuffix(baseName, "-en") {
				docBaseName = strings.TrimSuffix(baseName, "-en")
			} else if strings.HasSuffix(baseName, "-cn") {
				docBaseName = strings.TrimSuffix(baseName, "-cn")
			} else if strings.HasSuffix(baseName, "-readed") {
				docBaseName = strings.TrimSuffix(baseName, "-readed")
			} else {
				return nil // 不是我们关心的markdown文件
			}
			
			if _, exists := documents[docBaseName]; !exists {
				documents[docBaseName] = &models.Document{
					Name:       docBaseName,
					Path:       filepath.Dir(path),
					LastOpened: info.ModTime(),
				}
			}
			
			doc := documents[docBaseName]
			if strings.HasSuffix(baseName, "-en") {
				doc.HasEnglish = true
				doc.EnglishPath = path
			} else if strings.HasSuffix(baseName, "-cn") {
				doc.HasChinese = true
				doc.ChinesePath = path
			} else if strings.HasSuffix(baseName, "-readed") {
				doc.HasSummary = true
				doc.SummaryPath = path
			}
		}
		
		return nil
	})
	
	if err != nil {
		return nil, err
	}
	
	// 转换为切片并设置状态
	var result []models.Document
	for _, doc := range documents {
		doc.Status = doc.GetStatus()
		result = append(result, *doc)
	}
	
	return result, nil
}

// ReadFileContent 读取文件内容
func ReadFileContent(filePath string) (string, error) {
	if filePath == "" {
		return "", nil
	}
	
	content, err := ioutil.ReadFile(filePath)
	if err != nil {
		return "", err
	}
	
	return string(content), nil
}

// GetDocumentContent 获取文献的完整内容
func (s *Scanner) GetDocumentContent(name string) (*models.DocumentContent, error) {
	documents, err := s.ScanDocuments()
	if err != nil {
		return nil, err
	}
	
	for _, doc := range documents {
		if doc.Name == name {
			english, _ := ReadFileContent(doc.EnglishPath)
			chinese, _ := ReadFileContent(doc.ChinesePath)
			summary, _ := ReadFileContent(doc.SummaryPath)
			
			return &models.DocumentContent{
				Name:    doc.Name,
				English: english,
				Chinese: chinese,
				Summary: summary,
			}, nil
		}
	}
	
	return nil, nil
}