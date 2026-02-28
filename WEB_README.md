# JSON Store - Web 界面

这是一个简单的 Web 界面，让你可以通过浏览器来操作 JSON Store。

## 功能特性

- 💾 保存 JSON 数据到文件
- 📖 从文件读取 JSON 数据
- 📂 查看所有文件列表
- 🗑️ 删除文件
- 📋 查看完整的变更历史记录
- 🎨 美观的现代化界面

## 快速开始

### 1. 启动 Web 服务器

```bash
cd json-store
go run webserver.go
```

### 2. 打开浏览器

访问：http://localhost:8080

## 界面说明

### 保存数据
- 输入文件名（例如：`user.json`）
- 输入 JSON 数据（例如：`{"name": "Jerry", "age": 25}`）
- 可选：添加备注信息
- 点击"保存"按钮

### 读取数据
- 在"文件列表"中点击文件名，或者
- 在"读取数据"区域输入文件名
- 点击"读取"按钮
- 数据会显示在下方的结果区域

### 删除文件
- 在"文件列表"中点击文件名旁边的"删除"按钮，或者
- 在"删除文件"区域输入文件名
- 可选：添加删除原因
- 点击"删除"按钮

### 查看变更历史
- 变更历史会自动显示在页面底部
- 不同的操作类型有不同的颜色标记：
  - 🟢 绿色：保存操作
  - 🟡 橙色：读取操作
  - 🔴 红色：删除操作

## API 接口

如果你想通过编程方式使用，也可以直接调用 API：

### 保存数据
```
POST /api/save
Content-Type: application/json

{
  "filename": "data.json",
  "data": "{\"key\": \"value\"}",
  "message": "Optional description"
}
```

### 读取数据
```
GET /api/load?filename=data.json
```

### 删除文件
```
POST /api/delete
Content-Type: application/json

{
  "filename": "data.json",
  "message": "Optional description"
}
```

### 列出文件
```
GET /api/list
```

### 获取变更历史
```
GET /api/changelog
```

## 数据存储

所有数据存储在 `./data` 目录下：
- `user.json` - 你保存的数据文件
- `changelog.json` - 完整的变更历史记录

## 技术栈

- 后端：Go + net/http
- 前端：纯 HTML + CSS + JavaScript（无框架）
- 样式：渐变色 + 卡片设计
