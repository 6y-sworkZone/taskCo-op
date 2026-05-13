# 任务协作与投票系统

一个完整的前后端全栈任务协作系统，支持任务管理和投票功能。

## 技术栈

### 后端
- **Go** - 编程语言
- **Gin** - Web 框架
- **GORM** - ORM 库
- **SQLite** - 数据库
- **JWT** - 身份验证

### 前端
- **React** - UI 框架
- **TypeScript** - 类型系统
- **React Router** - 路由管理
- **Axios** - HTTP 客户端

## 功能特性

### 用户管理
- 用户注册与登录
- 角色权限控制（普通成员/管理员）
- JWT Token 认证

### 任务管理
- 创建、编辑、删除任务
- 分配任务给不同用户
- 标记任务完成状态
- 截止日期管理
- 任务状态和优先级筛选
- 任务排序（按截止日期、优先级）

### 投票模块
- 对任务进行投票（支持/反对/中立）
- 实时显示投票统计和百分比
- 截止日期后禁止投票
- 已完成任务禁止投票

### 权限控制
- 普通成员只能查看和操作自己的任务
- 管理员可以操作所有任务
- 只有任务创建者或管理员可以编辑/删除任务
- 任务负责人或管理员可以标记任务完成

## 项目结构

```
taskCo-op/
├── backend/                 # 后端 Go 项目
│   ├── main.go             # 主程序入口和路由
│   ├── auth.go             # 用户认证相关
│   ├── tasks.go            # 任务管理相关
│   ├── votes.go            # 投票模块相关
│   ├── .env                # 环境变量
│   └── go.mod              # Go 依赖管理
└── frontend/               # 前端 React 项目
    ├── src/
    │   ├── components/     # React 组件
    │   │   ├── Login.tsx
    │   │   ├── Register.tsx
    │   │   ├── Dashboard.tsx
    │   │   ├── TaskCard.tsx
    │   │   ├── TaskForm.tsx
    │   │   └── VoteButtons.tsx
    │   ├── contexts/       # React Context
    │   │   └── AuthContext.tsx
    │   ├── services/       # API 服务
    │   │   └── api.ts
    │   ├── types/          # TypeScript 类型定义
    │   │   └── index.ts
    │   └── App.tsx         # 主应用组件
    └── package.json        # Node 依赖管理
```

## 快速开始

### 前置要求
- Go 1.21+
- Node.js 16+
- npm 或 yarn

### 后端启动

1. 进入后端目录
```bash
cd backend
```

2. 安装依赖
```bash
go mod tidy
```

3. 启动服务器
```bash
go run .
```

后端服务器将在 `http://localhost:8080` 启动

### 前端启动

1. 进入前端目录
```bash
cd frontend
```

2. 安装依赖
```bash
npm install
```

3. 启动开发服务器
```bash
npm start
```

前端应用将在 `http://localhost:3000` 启动

## API 接口文档

### 认证相关

#### 注册
```
POST /api/register
Body: {
  "username": "string",
  "password": "string",
  "role": "admin|member"  // 可选，默认为 member
}
```

#### 登录
```
POST /api/login
Body: {
  "username": "string",
  "password": "string"
}
Response: {
  "token": "jwt_token",
  "user": { ... }
}
```

#### 获取用户信息
```
GET /api/profile
Header: Authorization: Bearer {token}
```

#### 获取所有用户列表
```
GET /api/users
Header: Authorization: Bearer {token}
```

### 任务相关

#### 获取任务列表
```
GET /api/tasks?status={status}&priority={priority}&sort_by={sort_by}&assigned_to={user_id}
Header: Authorization: Bearer {token}
```

参数说明：
- `status`: pending | in_progress | completed
- `priority`: high | medium | low
- `sort_by`: due_date | priority

#### 获取单个任务
```
GET /api/tasks/:id
Header: Authorization: Bearer {token}
```

#### 创建任务
```
POST /api/tasks
Header: Authorization: Bearer {token}
Body: {
  "title": "string",
  "description": "string",
  "priority": "high|medium|low",
  "assigned_to": number,
  "due_date": "ISO date string"
}
```

#### 更新任务
```
PUT /api/tasks/:id
Header: Authorization: Bearer {token}
Body: { ... }  // 同上
```

#### 删除任务
```
DELETE /api/tasks/:id
Header: Authorization: Bearer {token}
```

#### 标记任务完成
```
PUT /api/tasks/:id/complete
Header: Authorization: Bearer {token}
```

### 投票相关

#### 投票
```
POST /api/tasks/:id/vote
Header: Authorization: Bearer {token}
Body: {
  "vote_type": "up|down|neutral"
}
```

#### 获取投票统计
```
GET /api/tasks/:id/votes
Header: Authorization: Bearer {token}
Response: {
  "total_votes": number,
  "breakdown": {
    "up": number,
    "down": number,
    "neutral": number
  },
  "percent": {
    "up": number,
    "down": number,
    "neutral": number
  },
  "user_voted": "up|down|neutral"
}
```

## 使用说明

1. 首次使用时，先注册一个管理员账号
2. 使用管理员账号登录
3. 创建任务并分配给团队成员
4. 团队成员可以对任务进行投票
5. 根据投票结果和任务状态进行管理

## 注意事项

- 数据库文件 `taskcoop.db` 会在首次运行时自动创建
- 默认 JWT 密钥在 `.env` 文件中，生产环境请务必修改
- 所有密码都经过 bcrypt 加密存储
- 截止日期后任务无法编辑和投票
