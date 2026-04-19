# CloseGist API 开发计划

## 项目现状
- Go + Echo + GORM + SQLite
- 基于 session 的 Web 认证
- 已有 HTML 形式的 CRUD handlers

## 目标
新增 RESTful API，实现 gist 的增删查改（JSON 格式）

## 分支
- `feature/api-crud` （当前分支）

## 开发步骤

### Step 1: 创建 API handler 文件
**文件:** `internal/apihandler/gist.go`
**内容:**
- API 响应结构体定义
- API 错误处理函数
- 认证中间件（从 session 提取 user）
- Gist API handlers（List, Get, Create, Update, Delete）

### Step 2: 添加 API 路由
**文件:** `cmd/main.go`
**新增路由:**
```
GET    /api/v1/gists           - 列出所有 gist
POST   /api/v1/gists           - 创建 gist
GET    /api/v1/gists/:title    - 获取单个 gist
PUT    /api/v1/gists/:title    - 更新 gist
DELETE /api/v1/gists/:title    - 删除 gist
```

### Step 3: API 认证方案
- 采用 HTTP Basic Auth（username + password）
- 返回 API Token 供后续请求使用
- Token 存入 User 表的 api_token 字段
- 注册端点: POST /api/v1/auth/register（可选）
- 登录端点: POST /api/v1/auth/login → 返回 token

### Step 4: API 测试验证
- 启动服务，测试各端点
- 验证认证流程
- 验证 CRUD 操作

## API 规范

### 认证
- Header: `Authorization: Basic <base64(username:password)>`
- 或: Header: `Authorization: Bearer <api_token>`

### 端点详情

#### POST /api/v1/auth/login
Request:
```json
{"username": "admin", "password": "xxx"}
```
Response:
```json
{"token": "xxx", "user_id": 1}
```

#### GET /api/v1/gists
Response:
```json
{
  "gists": [
    {"id": 1, "title": "xxx", "filename": "x.txt", "visibility": "public", ...}
  ],
  "total": 10
}
```

#### POST /api/v1/gists
Request:
```json
{"title": "xxx", "content": "xxx", "filename": "x.txt", "visibility": "public"}
```

#### GET /api/v1/gists/:title
Response:
```json
{"gist": {...}}
```

#### PUT /api/v1/gists/:title
Request:
```json
{"title": "xxx", "content": "xxx", "filename": "x.txt", "visibility": "public"}
```

#### DELETE /api/v1/gists/:title
Response:
```json
{"message": "deleted"}
```
