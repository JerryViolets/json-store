package main

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
	"path/filepath"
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

// JSONStore 提供 JSON 文件的存储和读取功能
type JSONStore struct {
	baseDir   string
	changelog *Changelog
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

// User 示例数据结构
type User struct {
	ID       int      `json:"id"`
	Name     string   `json:"name"`
	Email    string   `json:"email"`
	Tags     []string `json:"tags"`
	Active   bool     `json:"active"`
}

func main() {
	// 创建 JSONStore 实例
	store, err := NewJSONStore("./data")
	if err != nil {
		log.Fatalf("Failed to create store: %v", err)
	}

	fmt.Println("=== JSON Store Demo ===")
	fmt.Println()

	// 1. 保存用户数据
	user := User{
		ID:     1,
		Name:   "Jerry",
		Email:  "jerry@example.com",
		Tags:   []string{"admin", "developer"},
		Active: true,
	}

	fmt.Println("1. Saving user data...")
	if err := store.Save("user.json", user, "Initial user data"); err != nil {
		log.Fatalf("Failed to save: %v", err)
	}
	fmt.Println("   ✅ User saved successfully")
	fmt.Println()

	// 2. 读取用户数据
	fmt.Println("2. Loading user data...")
	var loadedUser User
	if err := store.Load("user.json", &loadedUser); err != nil {
		log.Fatalf("Failed to load: %v", err)
	}
	fmt.Printf("   ✅ Loaded user: %+v\n", loadedUser)
	fmt.Println()

	// 3. 更新用户数据
	fmt.Println("3. Updating user data...")
	loadedUser.Name = "Jerry Updated"
	loadedUser.Tags = append(loadedUser.Tags, "veteran")
	if err := store.Save("user.json", loadedUser, "Updated user name and added tag"); err != nil {
		log.Fatalf("Failed to update: %v", err)
	}
	fmt.Println("   ✅ User updated successfully")
	fmt.Println()

	// 4. 列出所有文件
	fmt.Println("4. Listing files...")
	files, err := store.List()
	if err != nil {
		log.Fatalf("Failed to list files: %v", err)
	}
	fmt.Printf("   ✅ Found %d files:\n", len(files))
	for _, f := range files {
		fmt.Printf("      - %s\n", f)
	}
	fmt.Println()

	// 5. 查看变更日志
	fmt.Println("5. Viewing changelog...")
	changelog := store.GetChangelog()
	fmt.Printf("   ✅ Total changes: %d\n", len(changelog))
	for _, change := range changelog {
		fmt.Printf("      [%s] %s - %s: %s\n",
			change.Timestamp.Format("2006-01-02 15:04:05"),
			change.Action,
			change.Filename,
			change.Message)
	}
	fmt.Println()

	// 6. 查看特定文件的变更日志
	fmt.Println("6. Changelog for user.json...")
	userChangelog := store.GetChangelogForFile("user.json")
	fmt.Printf("   ✅ Changes for user.json: %d\n", len(userChangelog))
	for _, change := range userChangelog {
		fmt.Printf("      [%s] %s: %s\n",
			change.Timestamp.Format("2006-01-02 15:04:05"),
			change.Action,
			change.Message)
	}
	fmt.Println()

	fmt.Println("=== Demo Complete! ===")
	fmt.Println()
	fmt.Println("Check the ./data directory for:")
	fmt.Println("  - user.json: the saved user data")
	fmt.Println("  - changelog.json: the full change history")
}
