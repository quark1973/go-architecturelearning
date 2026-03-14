# Go 后端干净架构项目

## 项目简介

基于干净架构的 Go 后端服务，支持 MySQL 数据库，提供用户认证和任务管理功能。

## 技术栈

- **语言**：Go 1.19+
- **框架**：Gin Web 框架
- **ORM**：GORM
- **数据库**：MySQL
- **认证**：JWT
- **配置管理**：Viper

## 功能特性

- ✅ 用户注册/登录
- ✅ JWT 认证
- ✅ 个人资料管理
- ✅ 任务管理（创建、获取）
- ✅ 令牌刷新
- ✅ 数据库连接池
- ✅ 支持多种数据库（MySQL/MongoDB）

## 环境要求

- Go 1.19+
- MySQL 5.7+
- Git

## 安装和运行

### 1. 克隆项目

```bash
git clone https://github.com/quark1973/go-architecturelearning.git
cd go-architecturelearning
```

### 2. 配置环境变量

复制 `.env.example` 文件为 `.env` 并修改配置：

```bash
cp .env.example .env
# 编辑 .env 文件，设置数据库连接信息
```

### 3. 安装依赖

```bash
go mod download
```

### 4. 运行项目

```bash
go run cmd/main.go
```

服务将在 `http://localhost:8080` 启动。

## API 文档

### 公共接口

#### 注册

- **方法**：POST
- **路径**：`/signup`
- **参数**：
  - `name`：用户名
  - `email`：邮箱
  - `password`：密码
- **响应**：
  ```json
  {
    "accessToken": "jwt_token",
    "refreshToken": "jwt_token"
  }
  ```

#### 登录

- **方法**：POST
- **路径**：`/login`
- **参数**：
  - `email`：邮箱
  - `password`：密码
- **响应**：
  ```json
  {
    "accessToken": "jwt_token",
    "refreshToken": "jwt_token"
  }
  ```

### 受保护接口（需要 JWT 认证）

#### 获取个人资料

- **方法**：GET
- **路径**：`/profile`
- **请求头**：
  - `Authorization: Bearer <accessToken>`
- **响应**：
  ```json
  {
    "name": "用户名",
    "email": "邮箱"
  }
  ```

#### 创建任务

- **方法**：POST
- **路径**：`/task`
- **请求头**：
  - `Authorization: Bearer <accessToken>`
- **参数**：
  - `title`：任务标题
- **响应**：
  ```json
  {
    "message": "Task created successfully"
  }
  ```

#### 获取任务列表

- **方法**：GET
- **路径**：`/task`
- **请求头**：
  - `Authorization: Bearer <accessToken>`
- **响应**：
  ```json
  [
    {
      "title": "任务标题"
    }
  ]
  ```

#### 刷新令牌

- **方法**：POST
- **路径**：`/refresh`
- **参数**：
  - `refreshToken`：刷新令牌
- **响应**：
  ```json
  {
    "accessToken": "jwt_token",
    "refreshToken": "jwt_token"
  }
  ```

## 项目结构

```
go-cleanarchitecturelearning/
├── api/                    # API 层
│   ├── controller/         # 控制器
│   ├── middleware/         # 中间件
│   └── route/              # 路由
├── bootstrap/              # 启动配置（包含 MySQL 和 MongoDB 连接）
├── cmd/                    # 主程序入口
├── domain/                 # 领域模型
├── internal/               # 内部工具
├── mongo/                  # MongoDB 支持
├── repository/             # 数据访问层（包含 GORM 实现）
├── usecase/                # 业务逻辑层
├── .env                    # 环境变量
├── .env.example            # 环境变量示例
├── .gitignore              # Git 忽略配置
├── go.mod                  # 模块定义
├── go.sum                  # 依赖校验
└── README.md               # 项目说明
```

## 许可证

MIT License - 详见 [LICENSE](LICENSE) 文件

## 贡献

欢迎提交 Issue 和 Pull Request！

## 联系方式

- 作者：quark1973
- GitHub：[quark1973/go-architecturelearning](https://github.com/quark1973/go-architecturelearning)
