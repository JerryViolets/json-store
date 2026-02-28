package main

import (
	"fmt"
	"log"
)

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
