package main

import (
	"encoding/json"
	"fmt"
	"html/template"
	"log"
	"net/http"
	"os"
	"time"
)

// Change 表示一次变更记录
type Change struct {
	Timestamp time.Time   `json:"timestamp"`
	Filename  string      `json:"filename"`
	Action    string      `json:"action"`
	Message   string      `json:"message"`
	OldData   interface{} `json:"oldData"`
	NewData   interface{} `json:"newData"`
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

	if err := cl.load(); err != nil {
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

// JSONStore 提供 JSON 文件的存储和读取功能
type JSONStore struct {
	baseDir   string
	changelog *Changelog
}

// NewJSONStore 创建一个新的 JSONStore 实例
func NewJSONStore(baseDir string) (*JSONStore, error) {
	if err := os.MkdirAll(baseDir, 0755); err != nil {
		return nil, fmt.Errorf("failed to create base directory: %w", err)
	}

	changelog, err := NewChangelog(baseDir + "/changelog.json")
	if err != nil {
		return nil, fmt.Errorf("failed to create changelog: %w", err)
	}

	return &JSONStore{
		baseDir:   baseDir,
		changelog: changelog,
	}, nil
}

// ValidateJSON 验证 JSON 格式
func ValidateJSON(data string) error {
	var v interface{}
	return json.Unmarshal([]byte(data), &v)
}

// Save 将数据保存到 JSON 文件
func (s *JSONStore) Save(filename string, data interface{}, message string) error {
	filePath := s.baseDir + "/" + filename

	var oldData interface{}
	if _, err := os.Stat(filePath); err == nil {
		oldContent, _ := os.ReadFile(filePath)
		json.Unmarshal(oldContent, &oldData)
	}

	content, err := json.MarshalIndent(data, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal JSON: %w", err)
	}

	if err := os.WriteFile(filePath, content, 0644); err != nil {
		return fmt.Errorf("failed to write file: %w", err)
	}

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
	filePath := s.baseDir + "/" + filename

	content, err := os.ReadFile(filePath)
	if err != nil {
		return fmt.Errorf("failed to read file: %w", err)
	}

	if err := json.Unmarshal(content, data); err != nil {
		return fmt.Errorf("failed to unmarshal JSON: %w", err)
	}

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
	filePath := s.baseDir + "/" + filename

	var oldData interface{}
	if content, err := os.ReadFile(filePath); err == nil {
		json.Unmarshal(content, &oldData)
	}

	if err := os.Remove(filePath); err != nil {
		return fmt.Errorf("failed to delete file: %w", err)
	}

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
		if !entry.IsDir() && len(entry.Name()) > 5 && entry.Name()[len(entry.Name())-5:] == ".json" && entry.Name() != "changelog.json" {
			files = append(files, entry.Name())
		}
	}

	return files, nil
}

// GetChangelog 获取变更日志
func (s *JSONStore) GetChangelog() []Change {
	return s.changelog.GetAll()
}

// WebResponse API 响应结构
type WebResponse struct {
	Success bool        `json:"success"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
}

var store *JSONStore

func main() {
	var err error
	store, err = NewJSONStore("./data")
	if err != nil {
		log.Fatalf("Failed to create store: %v", err)
	}

	http.HandleFunc("/", indexHandler)
	http.HandleFunc("/api/save", saveHandler)
	http.HandleFunc("/api/load", loadHandler)
	http.HandleFunc("/api/delete", deleteHandler)
	http.HandleFunc("/api/list", listHandler)
	http.HandleFunc("/api/changelog", changelogHandler)
	http.HandleFunc("/api/validate", validateHandler)

	fmt.Println("Starting server on http://localhost:8080")
	fmt.Println("Open your browser and visit http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}

func indexHandler(w http.ResponseWriter, r *http.Request) {
	tmpl := template.Must(template.New("index").Parse(`
<!DOCTYPE html>
<html lang="zh-CN">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>JSON Store - Enhanced</title>
    <style>
        * { margin: 0; padding: 0; box-sizing: border-box; }
        body {
            font-family: -apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, sans-serif;
            background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
            min-height: 100vh;
            padding: 20px;
        }
        .container { max-width: 1400px; margin: 0 auto; }
        h1 { color: white; text-align: center; margin-bottom: 30px; font-size: 2.5em; }
        .grid { display: grid; grid-template-columns: 1fr 1fr; gap: 20px; margin-bottom: 20px; }
        .card { background: white; border-radius: 12px; padding: 25px; box-shadow: 0 10px 40px rgba(0,0,0,0.1); }
        .card h2 { color: #333; margin-bottom: 20px; font-size: 1.5em; border-bottom: 2px solid #667eea; padding-bottom: 10px; }
        .form-group { margin-bottom: 15px; }
        label { display: block; margin-bottom: 5px; color: #555; font-weight: 500; }
        input, textarea, select { width: 100%; padding: 12px; border: 2px solid #e0e0e0; border-radius: 8px; font-size: 14px; }
        input:focus, textarea:focus, select:focus { outline: none; border-color: #667eea; }
        button { background: linear-gradient(135deg, #667eea 0%, #764ba2 100%); color: white; border: none; padding: 12px 24px; border-radius: 8px; cursor: pointer; font-size: 14px; font-weight: 600; margin-right: 10px; }
        button:hover { transform: translateY(-2px); box-shadow: 0 5px 20px rgba(102, 126, 234, 0.4); }
        button.secondary { background: linear-gradient(135deg, #a8a8a8 0%, #888 100%); }
        .file-list { list-style: none; max-height: 300px; overflow-y: auto; }
        .file-list li { padding: 12px; background: #f5f5f5; margin-bottom: 8px; border-radius: 6px; cursor: pointer; display: flex; justify-content: space-between; align-items: center; }
        .file-list li:hover { background: #e0e0e0; }
        .delete-btn { background: #ff4757; padding: 6px 12px; font-size: 12px; }
        .changelog { max-height: 500px; overflow-y: auto; }
        .change-item { padding: 15px; background: #f5f5f5; margin-bottom: 10px; border-radius: 8px; border-left: 4px solid #667eea; }
        .change-item.save { border-left-color: #2ed573; }
        .change-item.load { border-left-color: #ffa502; }
        .change-item.delete { border-left-color: #ff4757; }
        .change-time { font-size: 12px; color: #888; margin-bottom: 5px; }
        .change-action { font-weight: 600; margin-bottom: 5px; }
        .diff-btn { background: #2ed573; padding: 4px 8px; font-size: 11px; margin-left: 10px; }
        .full-card { grid-column: 1 / -1; }
        .result { margin-top: 15px; padding: 15px; border-radius: 8px; background: #f5f5f5; white-space: pre-wrap; word-break: break-all; }
        .success { background: #d4edda; color: #155724; }
        .error { background: #f8d7da; color: #721c24; }
        textarea { min-height: 150px; font-family: 'Monaco', 'Menlo', monospace; }
        .diff-container { display: none; margin-top: 10px; padding: 15px; background: #fff; border: 1px solid #ddd; border-radius: 8px; }
        .diff-container.show { display: block; }
        .diff-old { background: #ffe6e6; padding: 10px; margin-bottom: 5px; border-radius: 4px; }
        .diff-new { background: #e6ffe6; padding: 10px; margin-bottom: 5px; border-radius: 4px; }
        .validation-status { display: inline-block; padding: 4px 8px; border-radius: 4px; font-size: 12px; margin-left: 10px; }
        .validation-status.valid { background: #d4edda; color: #155724; }
        .validation-status.invalid { background: #f8d7da; color: #721c24; }
    </style>
</head>
<body>
    <div class="container">
        <h1>JSON Store (增强版)</h1>
        
        <div class="grid">
            <div class="card">
                <h2>保存数据</h2>
                <div class="form-group">
                    <label>文件名</label>
                    <select id="saveFilenameSelect" onchange="document.getElementById('saveFilename').value=this.value">
                        <option value="">选择现有文件或输入新文件名</option>
                    </select>
                    <input type="text" id="saveFilename" placeholder="或输入新文件名" style="margin-top:10px;">
                </div>
                <div class="form-group">
                    <label>JSON 数据 <span id="validationStatus" class="validation-status"></span></label>
                    <textarea id="saveData" placeholder='{"name": "Jerry", "age": 25}' oninput="validateJSONInput()"></textarea>
                </div>
                <div class="form-group">
                    <label>备注信息</label>
                    <input type="text" id="saveMessage" placeholder="描述这次保存">
                </div>
                <button onclick="saveData()">保存</button>
                <button class="secondary" onclick="validateJSON()">验证格式</button>
                <div id="saveResult"></div>
            </div>
            
            <div class="card">
                <h2>文件列表</h2>
                <button onclick="listFiles()" style="margin-bottom:15px;">刷新列表</button>
                <ul class="file-list" id="fileList"><li>点击刷新按钮查看文件</li></ul>
            </div>
        </div>
        
        <div class="grid">
            <div class="card">
                <h2>读取数据</h2>
                <div class="form-group">
                    <label>文件名</label>
                    <select id="loadFilenameSelect" onchange="document.getElementById('loadFilename').value=this.value; loadData();">
                        <option value="">选择文件</option>
                    </select>
                    <input type="text" id="loadFilename" placeholder="或输入文件名" style="margin-top:10px;">
                </div>
                <button onclick="loadData()">读取</button>
                <div id="loadResult"></div>
            </div>
            
            <div class="card">
                <h2>删除文件</h2>
                <div class="form-group">
                    <label>文件名</label>
                    <select id="deleteFilenameSelect" onchange="document.getElementById('deleteFilename').value=this.value">
                        <option value="">选择文件</option>
                    </select>
                    <input type="text" id="deleteFilename" placeholder="或输入文件名" style="margin-top:10px;">
                </div>
                <div class="form-group">
                    <label>备注信息</label>
                    <input type="text" id="deleteMessage" placeholder="描述删除原因">
                </div>
                <button onclick="deleteFile()" style="background: linear-gradient(135deg, #ff4757 0%, #ff6b81 100%);">删除</button>
                <div id="deleteResult"></div>
            </div>
        </div>
        
        <div class="card full-card">
            <h2>变更历史</h2>
            <div class="form-group">
                <label>筛选文件</label>
                <select id="changelogFilter" onchange="loadChangelog()">
                    <option value="">全部文件</option>
                </select>
            </div>
            <button onclick="loadChangelog()" style="margin-bottom:15px;">刷新历史</button>
            <div class="changelog" id="changelog"><p>点击刷新按钮查看变更历史</p></div>
        </div>
    </div>

    <script>
        let allChanges = [];
        let allFiles = [];

        async function apiRequest(url, method, data) {
            const options = { method: method };
            if (data) {
                options.headers = { 'Content-Type': 'application/json' };
                options.body = JSON.stringify(data);
            }
            const response = await fetch(url, options);
            return response.json();
        }

        function showResult(elementId, message, isSuccess) {
            const el = document.getElementById(elementId);
            el.className = 'result ' + (isSuccess ? 'success' : 'error');
            el.textContent = message;
        }

        function validateJSONInput() {
            const dataStr = document.getElementById('saveData').value;
            const statusEl = document.getElementById('validationStatus');
            if (!dataStr) {
                statusEl.textContent = '';
                statusEl.className = 'validation-status';
                return;
            }
            try {
                JSON.parse(dataStr);
                statusEl.textContent = '格式正确';
                statusEl.className = 'validation-status valid';
            } catch (e) {
                statusEl.textContent = '格式错误: ' + e.message;
                statusEl.className = 'validation-status invalid';
            }
        }

        async function validateJSON() {
            const dataStr = document.getElementById('saveData').value;
            if (!dataStr) {
                showResult('saveResult', '请输入 JSON 数据', false);
                return;
            }
            const result = await apiRequest('/api/validate', 'POST', { data: dataStr });
            showResult('saveResult', result.message, result.success);
        }

        async function saveData() {
            const filename = document.getElementById('saveFilename').value || document.getElementById('saveFilenameSelect').value;
            const dataStr = document.getElementById('saveData').value;
            const message = document.getElementById('saveMessage').value;
            
            if (!filename || !dataStr) {
                showResult('saveResult', '请填写文件名和数据', false);
                return;
            }
            
            try {
                JSON.parse(dataStr);
            } catch (e) {
                showResult('saveResult', 'JSON 格式错误: ' + e.message, false);
                return;
            }
            
            const result = await apiRequest('/api/save', 'POST', { filename: filename, data: dataStr, message: message });
            showResult('saveResult', result.message, result.success);
            if (result.success) {
                listFiles();
                loadChangelog();
                updateSelects();
            }
        }

        async function loadData() {
            const filename = document.getElementById('loadFilename').value || document.getElementById('loadFilenameSelect').value;
            if (!filename) {
                showResult('loadResult', '请选择或输入文件名', false);
                return;
            }
            
            const result = await apiRequest('/api/load?filename=' + encodeURIComponent(filename), 'GET');
            if (result.success) {
                document.getElementById('loadResult').className = 'result';
                document.getElementById('loadResult').textContent = JSON.stringify(result.data, null, 2);
                document.getElementById('saveData').value = JSON.stringify(result.data, null, 2);
                document.getElementById('saveFilename').value = filename;
                validateJSONInput();
            } else {
                showResult('loadResult', result.message, false);
            }
        }

        async function deleteFile() {
            const filename = document.getElementById('deleteFilename').value || document.getElementById('deleteFilenameSelect').value;
            const message = document.getElementById('deleteMessage').value;
            
            if (!filename) {
                showResult('deleteResult', '请选择或输入文件名', false);
                return;
            }
            
            const result = await apiRequest('/api/delete', 'POST', { filename: filename, message: message });
            showResult('deleteResult', result.message, result.success);
            if (result.success) {
                listFiles();
                loadChangelog();
                updateSelects();
            }
        }

        async function listFiles() {
            const result = await apiRequest('/api/list', 'GET');
            const listEl = document.getElementById('fileList');
            if (result.success && result.data.length > 0) {
                allFiles = result.data;
                listEl.innerHTML = result.data.map(function(file) {
                    return '<li><span onclick="document.getElementById(\'loadFilename\').value=\'' + file + '\'; document.getElementById(\'loadFilenameSelect\').value=\'' + file + '\'; loadData();">' + file + '</span><button class="delete-btn" onclick="document.getElementById(\'deleteFilename\').value=\'' + file + '\'; document.getElementById(\'deleteFilenameSelect\').value=\'' + file + '\'; deleteFile();">删除</button></li>';
                }).join('');
            } else {
                listEl.innerHTML = '<li>暂无文件</li>';
                allFiles = [];
            }
        }

        function updateSelects() {
            const selects = ['saveFilenameSelect', 'loadFilenameSelect', 'deleteFilenameSelect', 'changelogFilter'];
            selects.forEach(function(selectId) {
                const select = document.getElementById(selectId);
                const currentValue = select.value;
                select.innerHTML = '<option value="">' + (selectId === 'changelogFilter' ? '全部文件' : '选择文件') + '</option>';
                allFiles.forEach(function(file) {
                    select.innerHTML += '<option value="' + file + '">' + file + '</option>';
                });
                if (currentValue) {
                    select.value = currentValue;
                }
            });
        }

        async function loadChangelog() {
            const result = await apiRequest('/api/changelog', 'GET');
            const logEl = document.getElementById('changelog');
            const filter = document.getElementById('changelogFilter').value;
            
            if (result.success && result.data.length > 0) {
                allChanges = result.data;
                let filteredChanges = result.data;
                if (filter) {
                    filteredChanges = result.data.filter(function(c) { return c.filename === filter; });
                }
                
                logEl.innerHTML = filteredChanges.map(function(change, index) {
                    let diffHtml = '';
                    if (change.action === 'save' && change.oldData) {
                        diffHtml = '<button class="diff-btn" onclick="showDiff(' + index + ')">对比</button>';
                    }
                    return '<div class="change-item ' + change.action + '"><div class="change-time">' + change.timestamp + '</div><div class="change-action">' + change.action.toUpperCase() + ' - ' + change.filename + ' ' + diffHtml + '</div><div class="change-message">' + change.message + '</div><div id="diff-' + index + '" class="diff-container"></div></div>';
                }).join('');
            } else {
                logEl.innerHTML = '<p>暂无变更记录</p>';
            }
        }

        function showDiff(index) {
            const change = allChanges[index];
            const diffEl = document.getElementById('diff-' + index);
            if (diffEl.classList.contains('show')) {
                diffEl.classList.remove('show');
                return;
            }
            diffEl.classList.add('show');
            diffEl.innerHTML = '<div style="font-weight:600;margin-bottom:10px;">数据对比:</div>';
            if (change.oldData) {
                diffEl.innerHTML += '<div class="diff-old"><div style="color:#ff4757;font-weight:600;">旧数据:</div><pre>' + JSON.stringify(change.oldData, null, 2) + '</pre></div>';
            }
            if (change.newData) {
                diffEl.innerHTML += '<div class="diff-new"><div style="color:#2ed573;font-weight:600;">新数据:</div><pre>' + JSON.stringify(change.newData, null, 2) + '</pre></div>';
            }
        }

        // 初始化
        listFiles().then(function() {
            updateSelects();
            loadChangelog();
        });
    </script>
</body>
</html>
`))
	tmpl.Execute(w, nil)
}

func saveHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	
	var req struct {
		Filename string `json:"filename"`
		Data     string `json:"data"`
		Message  string `json:"message"`
	}
	
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		json.NewEncoder(w).Encode(WebResponse{Success: false, Message: "无效的请求: " + err.Error()})
		return
	}
	
	var data interface{}
	if err := json.Unmarshal([]byte(req.Data), &data); err != nil {
		json.NewEncoder(w).Encode(WebResponse{Success: false, Message: "JSON 解析错误: " + err.Error()})
		return
	}
	
	if req.Message == "" {
		req.Message = "Saved via web interface"
	}
	
	if err := store.Save(req.Filename, data, req.Message); err != nil {
		json.NewEncoder(w).Encode(WebResponse{Success: false, Message: "保存失败: " + err.Error()})
		return
	}
	
	json.NewEncoder(w).Encode(WebResponse{Success: true, Message: "保存成功: " + req.Filename})
}

func loadHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	
	filename := r.URL.Query().Get("filename")
	if filename == "" {
		json.NewEncoder(w).Encode(WebResponse{Success: false, Message: "缺少 filename 参数"})
		return
	}
	
	var data interface{}
	if err := store.Load(filename, &data); err != nil {
		json.NewEncoder(w).Encode(WebResponse{Success: false, Message: "读取失败: " + err.Error()})
		return
	}
	
	json.NewEncoder(w).Encode(WebResponse{Success: true, Message: "读取成功", Data: data})
}

func deleteHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	
	var req struct {
		Filename string `json:"filename"`
		Message  string `json:"message"`
	}
	
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		json.NewEncoder(w).Encode(WebResponse{Success: false, Message: "无效的请求: " + err.Error()})
		return
	}
	
	if req.Message == "" {
		req.Message = "Deleted via web interface"
	}
	
	if err := store.Delete(req.Filename, req.Message); err != nil {
		json.NewEncoder(w).Encode(WebResponse{Success: false, Message: "删除失败: " + err.Error()})
		return
	}
	
	json.NewEncoder(w).Encode(WebResponse{Success: true, Message: "删除成功: " + req.Filename})
}

func listHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	
	files, err := store.List()
	if err != nil {
		json.NewEncoder(w).Encode(WebResponse{Success: false, Message: "获取列表失败: " + err.Error()})
		return
	}
	
	json.NewEncoder(w).Encode(WebResponse{Success: true, Message: "获取成功", Data: files})
}

func changelogHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	
	changes := store.GetChangelog()
	
	type FormattedChange struct {
		Timestamp string      `json:"timestamp"`
		Filename  string      `json:"filename"`
		Action    string      `json:"action"`
		Message   string      `json:"message"`
		OldData   interface{} `json:"oldData,omitempty"`
		NewData   interface{} `json:"newData,omitempty"`
	}
	
	formatted := make([]FormattedChange, len(changes))
	for i, c := range changes {
		formatted[i] = FormattedChange{
			Timestamp: c.Timestamp.Format("2006-01-02 15:04:05"),
			Filename:  c.Filename,
			Action:    c.Action,
			Message:   c.Message,
			OldData:   c.OldData,
			NewData:   c.NewData,
		}
	}
	
	for i, j := 0, len(formatted)-1; i < j; i, j = i+1, j-1 {
		formatted[i], formatted[j] = formatted[j], formatted[i]
	}
	
	json.NewEncoder(w).Encode(WebResponse{Success: true, Message: "获取成功", Data: formatted})
}

func validateHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	
	var req struct {
		Data string `json:"data"`
	}
	
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		json.NewEncoder(w).Encode(WebResponse{Success: false, Message: "无效的请求"})
		return
	}
	
	if err := ValidateJSON(req.Data); err != nil {
		json.NewEncoder(w).Encode(WebResponse{Success: false, Message: err.Error()})
		return
	}
	
	json.NewEncoder(w).Encode(WebResponse{Success: true, Message: "JSON 格式正确"})
}
