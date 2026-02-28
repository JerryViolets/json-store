package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"
)

// JSONStore 提供 JSON 文件的存储和读取功能
type JSONStore struct {
	baseDir    string
	changelog  *Changelog
}

// NewJSONStore 创建一个新的 JSONStore 实例
func NewJSONStore(baseDir string) (*JSONStore, error) {
	// 确保目录存在
	if err := os.MkdirAll(baseDir, 0755); err != nil {
		return nil, fmt.Errorf("failed to create base directory: %w", err)
	}

	changelog, err := NewChangelog(filepath.Join(baseDir, "changelog.json"))
	if err != nil {
		return nil, fmt.Errorf("failed to create changelog: %w", err)
	}

	return &JSONStore{
		baseDir:   baseDir,
		changelog: changelog,
	}, nil
}

// Save 将数据保存到 JSON 文件
func (s *JSONStore) Save(filename string, data interface{}, message string) error {
	filePath := filepath.Join(s.baseDir, filename)

	// 读取旧数据（如果存在）
	var oldData interface{}
	if _, err := os.Stat(filePath); err == nil {
		oldContent, err := os.ReadFile(filePath)
		if err == nil {
			json.Unmarshal(oldContent, &oldData)
		}
	}

	// 编码新数据
	content, err := json.MarshalIndent(data, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal JSON: %w", err)
	}

	// 写入文件
	if err := os.WriteFile(filePath, content, 0644); err != nil {
		return fmt.Errorf("failed to write file: %w", err)
	}

	// 记录变更
	s.changelog.Add(Change{
		Timestamp: time.Now(),
		Filename:  filename,
		Action:    "save",
		Message:   message,
		OldData:   oldData,
		NewData:   data,
	})

	return nil
}

// Load 从 JSON 文件读取数据
func (s *JSONStore) Load(filename string, data interface{}) error {
	filePath := filepath.Join(s.baseDir, filename)

	content, err := os.ReadFile(filePath)
	if err != nil {
		return fmt.Errorf("failed to read file: %w", err)
	}

	if err := json.Unmarshal(content, data); err != nil {
		return fmt.Errorf("failed to unmarshal JSON: %w", err)
	}

	// 记录读取操作
	s.changelog.Add(Change{
		Timestamp: time.Now(),
		Filename:  filename,
		Action:    "load",
		Message:   "Data loaded",
	})

	return nil
}

// Delete 删除 JSON 文件
func (s *JSONStore) Delete(filename string, message string) error {
	filePath := filepath.Join(s.baseDir, filename)

	// 读取旧数据
	var oldData interface{}
	if content, err := os.ReadFile(filePath); err == nil {
		json.Unmarshal(content, &oldData)
	}

	if err := os.Remove(filePath); err != nil {
		return fmt.Errorf("failed to delete file: %w", err)
	}

	// 记录删除操作
	s.changelog.Add(Change{
		Timestamp: time.Now(),
		Filename:  filename,
		Action:    "delete",
		Message:   message,
		OldData:   oldData,
	})

	return nil
}

// List 列出所有 JSON 文件
func (s *JSONStore) List() ([]string, error) {
	var files []string

	entries, err := os.ReadDir(s.baseDir)
	if err != nil {
		return nil, fmt.Errorf("failed to read directory: %w", err)
	}

	for _, entry := range entries {
		if !entry.IsDir() && filepath.Ext(entry.Name()) == ".json" && entry.Name() != "changelog.json" {
			files = append(files, entry.Name())
		}
	}

	return files, nil
}

// GetChangelog 获取变更日志
func (s *JSONStore) GetChangelog() []Change {
	return s.changelog.GetAll()
}

// GetChangelogForFile 获取特定文件的变更日志
func (s *JSONStore) GetChangelogForFile(filename string) []Change {
	return s.changelog.GetForFile(filename)
}
