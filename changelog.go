package main

import (
	"encoding/json"
	"os"
	"time"
)

// Change 表示一次变更记录
type Change struct {
	Timestamp time.Time   `json:"timestamp"`
	Filename  string      `json:"filename"`
	Action    string      `json:"action"`    // save, load, delete
	Message   string      `json:"message"`   // 用户提供的描述信息
	OldData   interface{} `json:"oldData"`   // 变更前的数据
	NewData   interface{} `json:"newData"`   // 变更后的数据
}

// Changelog 管理变更历史
type Changelog struct {
	filepath string
	changes  []Change
}

// NewChangelog 创建一个新的 Changelog 实例
func NewChangelog(filepath string) (*Changelog, error) {
	cl := &Changelog{
		filepath: filepath,
		changes:  []Change{},
	}

	// 尝试加载现有变更日志
	if err := cl.load(); err != nil {
		// 如果文件不存在，就创建一个空的
		if !os.IsNotExist(err) {
			return nil, err
		}
	}

	return cl, nil
}

// Add 添加一条变更记录
func (c *Changelog) Add(change Change) {
	c.changes = append(c.changes, change)
	c.save()
}

// GetAll 获取所有变更记录
func (c *Changelog) GetAll() []Change {
	return c.changes
}

// GetForFile 获取特定文件的变更记录
func (c *Changelog) GetForFile(filename string) []Change {
	var result []Change
	for _, change := range c.changes {
		if change.Filename == filename {
			result = append(result, change)
		}
	}
	return result
}

// GetRecent 获取最近的 N 条变更记录
func (c *Changelog) GetRecent(n int) []Change {
	if n >= len(c.changes) {
		return c.changes
	}
	return c.changes[len(c.changes)-n:]
}

// 加载变更日志
func (c *Changelog) load() error {
	content, err := os.ReadFile(c.filepath)
	if err != nil {
		return err
	}

	return json.Unmarshal(content, &c.changes)
}

// 保存变更日志
func (c *Changelog) save() error {
	content, err := json.MarshalIndent(c.changes, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(c.filepath, content, 0644)
}

// Clear 清空变更日志
func (c *Changelog) Clear() {
	c.changes = []Change{}
	c.save()
}
