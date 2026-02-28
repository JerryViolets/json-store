# JSON Store

一个简单的 Go 语言 JSON 文件存储库，支持数据的存储、读取、删除，并自动记录所有变更历史。

## 功能特性

- 保存数据到 JSON 文件
- 从 JSON 文件读取数据
- 删除 JSON 文件
- 自动记录所有变更历史（包括旧数据和新数据）
- 按文件名过滤变更历史
- 列出所有 JSON 文件

## 项目结构

```
json-store/
├── store.go      # 核心存储功能
├── changelog.go  # 变更日志管理
├── main.go       # 示例程序
├── go.mod        # Go 模块文件
└── README.md     # 项目说明
```

## 快速开始

### 1. 运行示例程序

```bash
cd json-store
go run main.go
```

这会创建一个 `data` 目录，保存一些示例数据，并展示如何使用各种功能。

### 2. 在你的项目中使用

```go
package main

import "fmt"

type YourData struct {
    Field1 string `json:"field1"`
    Field2 int    `json:"field2"`
}

func main() {
    // 创建存储实例
    store, err := NewJSONStore("./your-data-dir")
    if err != nil {
        panic(err)
    }

    // 保存数据
    data := YourData{Field1: "hello", Field2: 42}
    if err := store.Save("data.json", data, "Initial save"); err != nil {
        panic(err)
    }

    // 读取数据
    var loaded YourData
    if err := store.Load("data.json", &loaded); err != nil {
        panic(err)
    }

    // 查看变更日志
    changelog := store.GetChangelog()
    for _, change := range changelog {
        fmt.Printf("%s: %s\n", change.Action, change.Message)
    }
}
```

## API 文档

### JSONStore

#### NewJSONStore(baseDir string) (*JSONStore, error)
创建一个新的 JSONStore 实例。
- `baseDir`: 数据存储的基础目录

#### Save(filename string, data interface{}, message string) error
保存数据到 JSON 文件。
- `filename`: 文件名
- `data`: 要保存的数据（任意结构体）
- `message`: 变更描述信息

#### Load(filename string, data interface{}) error
从 JSON 文件读取数据。
- `filename`: 文件名
- `data`: 指向目标结构体的指针

#### Delete(filename string, message string) error
删除 JSON 文件。
- `filename`: 文件名
- `message`: 删除描述信息

#### List() ([]string, error)
列出所有 JSON 文件（不包括 changelog.json）。

#### GetChangelog() []Change
获取所有变更历史。

#### GetChangelogForFile(filename string) []Change
获取特定文件的变更历史。

### Change 结构体

```go
type Change struct {
    Timestamp time.Time   // 变更时间
    Filename  string      // 文件名
    Action    string      // 操作类型: save, load, delete
    Message   string      // 描述信息
    OldData   interface{} // 变更前的数据
    NewData   interface{} // 变更后的数据
}
```

## 示例输出

运行 `main.go` 后，你会看到：

```
=== JSON Store Demo ===

1. Saving user data...
   ✅ User saved successfully

2. Loading user data...
   ✅ Loaded user: {ID:1 Name:Jerry Email:jerry@example.com Tags:[admin developer] Active:true}

3. Updating user data...
   ✅ User updated successfully

4. Listing files...
   ✅ Found 1 files:
      - user.json

5. Viewing changelog...
   ✅ Total changes: 3
      [2026-02-28 15:13:00] save - user.json: Initial user data
      [2026-02-28 15:13:00] load - user.json: Data loaded
      [2026-02-28 15:13:00] save - user.json: Updated user name and added tag

6. Changelog for user.json...
   ✅ Changes for user.json: 3
      [2026-02-28 15:13:00] save: Initial user data
      [2026-02-28 15:13:00] load: Data loaded
      [2026-02-28 15:13:00] save: Updated user name and added tag

=== Demo Complete! ===
```

## 数据目录结构

```
data/
├── user.json         # 你保存的数据文件
└── changelog.json    # 所有变更的历史记录
```

## 许可证

MIT License
