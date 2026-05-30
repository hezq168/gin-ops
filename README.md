# gin-ops

一个基于 **Gin + Vue3** 的现代化后台用户管理系统，提供完整的 RBAC（Role-Based Access Control）权限管理功能。

## 📖 项目简介

gin-ops 是一个前后端分离的通用后台管理系统脚手架，专注于用户权限管理。项目采用 Go + Gin 框架构建后端 API，Vue3 + Element Plus 构建前端界面，提供完善的用户、角色、权限管理功能。

**核心特性**：
- ✅ 完整的 RBAC 权限模型
- ✅ 动态菜单和路由生成
- ✅ JWT 认证机制
- ✅ 按钮级权限控制
- ✅ 响应式布局设计

---

## 🏗️ 项目架构

```
gin-ops/
├── cmd/                  # 应用程序入口
│   └── server/           # 主服务程序
├── conf/                 # 配置文件
│   └── config.yaml       # 应用配置
├── internal/             # 内部应用代码
│   ├── api/              # 路由定义
│   ├── captcha/          # 验证码功能
│   ├── config/           # 配置管理
│   ├── middleware/        # 中间件（JWT、CORS、权限）
│   ├── model/            # 数据模型定义
│   ├── repo/             # 数据访问层
│   ├── user/             # 用户模块（handler、service、repo）
│   └── util/            # 工具函数
├── pkg/                  # 可复用的公共包
│   ├── errno/            # 错误处理
│   ├── gorm_logger/      # GORM 日志
│   ├── jwt/              # JWT 认证
│   ├── password/         # 密码加密
│   └── response/         # 响应格式化
├── web/                  # 前端项目（Vue3）
│   ├── src/              # 源代码
│   │   ├── api/          # API 接口定义
│   │   ├── assets/       # 静态资源
│   │   ├── components/   # 公共组件
│   │   ├── router/       # 路由配置
│   │   ├── stores/       # Pinia 状态管理
│   │   ├── utils/        # 工具函数
│   │   └── views/        # 页面组件
│   └── index.html        # 入口 HTML
├── scripts/              # 脚本文件
├── go.mod                # Go 模块定义
└── README.md             # 项目说明文档
```

---

## 🛠️ 技术栈

### 后端技术栈

| 技术 | 版本 | 说明 |
|------|------|------|
| [Gin](https://github.com/gin-gonic/gin) | v1.12.0 | 高性能 Go Web 框架 |
| [GORM](https://gorm.io/) | v1.31.1 | Go 语言 ORM 库 |
| MySQL | 8.0+ | 关系型数据库 |
| [JWT](https://github.com/golang-jwt/jwt) | v5.3.1 | JSON Web Token 认证 |
| [Viper](https://github.com/spf13/viper) | v1.21.0 | 配置管理库 |
| [Zap](https://github.com/uber-go/zap) | v1.28.0 | 高性能日志库 |
| [Lumberjack](https://github.com/natefinch/lumberjack) | v2.2.1 | 日志滚动切割 |
| [Swagger](https://swaggo.github.io/swag/) | v1.16.6 | API 文档生成 |
| [bcrypt](https://golang.org/x/crypto) | v0.51.0 | 密码加密 |

### 前端技术栈

| 技术 | 版本 | 说明 |
|------|------|------|
| [Vue](https://vuejs.org/) | 3.5.34 | 渐进式 JavaScript 框架 |
| [Element Plus](https://element-plus.org/) | 2.14.0 | Vue 3 组件库 |
| [Pinia](https://pinia.vuejs.org/) | 3.0.4 | Vue 3 官方状态管理 |
| [Vue Router](https://router.vuejs.org/) | 5.0.7 | Vue 路由管理 |
| [Axios](https://axios-http.com/) | 1.16.1 | HTTP 请求库 |
| [Vite](https://vitejs.dev/) | 8.0.12 | 新一代前端构建工具 |

---

## ✨ 核心功能

### 1. 用户管理
- ✅ 用户注册（支持验证码）
- ✅ 用户登录（JWT 认证）
- ✅ 用户列表（分页查询）
- ✅ 用户信息修改
- ✅ 用户删除
- ✅ 用户状态管理（启用/禁用）
- ✅ 密码修改

### 2. 角色管理
- ✅ 角色创建
- ✅ 角色列表查询（分页）
- ✅ 角色删除
- ✅ 角色权限分配
- ✅ 用户角色分配

### 3. 权限管理
- ✅ 权限创建（菜单权限、按钮权限）
- ✅ 权限列表查询
- ✅ 权限更新
- ✅ 权限删除
- ✅ 权限树形结构

### 4. 认证与授权
- ✅ JWT Token 认证
- ✅ 动态路由生成（基于用户权限）
- ✅ 动态菜单渲染
- ✅ 按钮级权限控制
- ✅ 路由守卫权限校验

### 5. 系统功能
- ✅ 图片验证码（自实现）
- ✅ 配置热加载（Viper + fsnotify）
- ✅ API 权限中间件（代码完成，待激活）
- ✅ 跨域支持（CORS）
- ✅ API 文档（Swagger）
- ✅ 前后端一体部署（后端托管 dist）

---

## 🚀 快速开始

### 环境要求

- **后端**：Go 1.25.0+
- **前端**：Node.js 18+
- **数据库**：MySQL 8.0+
- **包管理**：npm 或 yarn

---

### 后端启动

#### 1. 克隆项目

```bash
git clone <repository-url>
cd gin-ops
```

#### 2. 安装依赖

```bash
go mod download
```

#### 3. 配置数据库

创建 MySQL 数据库：

```sql
CREATE DATABASE user_app CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;
```

修改 `conf/config.yaml` 中的数据库配置：

```yaml
mysql:
  host: "127.0.0.1"
  port: 3306
  username: "root"
  password: "your_password"
  dbname: "user_app"
  max_idle_conns: 10
  max_open_conns: 100
  max_lifetime: "1h"
```

#### 4. 启动服务

```bash
# 使用默认配置文件
go run cmd/server/main.go

# 或指定配置文件
go run cmd/server/main.go /path/to/config.yaml
```

服务默认运行在 `http://localhost:8080`

#### 5. 默认管理员账号

```
用户名：admin
密码：admin123
```
拥有全部菜单和按钮权限。

#### 6. 访问 Swagger 文档

在开发模式下访问：`http://localhost:8080/swagger/index.html`

---

### 前端启动

#### 1. 进入前端目录

```bash
cd web
```

#### 2. 安装依赖

```bash
npm install
# 或
yarn install
```

#### 3. 启动开发服务器

```bash
npm run dev
# 或
yarn dev
```

前端默认运行在 `http://localhost:5173`

#### 4. 构建生产版本

```bash
npm run build
# 或
yarn build
```

构建产物在 `web/dist` 目录，可由后端静态文件服务托管。

---

## 📝 配置文件说明

配置文件位于 `conf/config.yaml`：

```yaml
app:
  name: "web_app"
  mode: "dev"          # 运行模式：dev | prod | test
  port: 8080           # 服务端口
  version: "v0.0.1"
  start_time: "2026-01-01"
  machine_id: 1

log:
  level: "debug"       # 日志级别：debug | info | warn | error
  filename: "logs/web_app.log"
  max_size: 200        # 单文件大小（MB）
  max_age: 30          # 保留天数
  max_backups: 7       # 最多保留文件数

mysql:
  host: "127.0.0.1"
  port: 3306
  username: "root"
  password: "123456"
  dbname: "user_app"
  max_idle_conns: 10
  max_open_conns: 100
  max_lifetime: "1h"

jwt:
  secret: "your-secret-key"   # JWT 签名密钥
  expire: 24                  # Token 过期时间（小时）
```

---

## 🔧 API 接口说明

### 认证相关（公开）

| 方法 | 路径 | 说明 |
|------|------|------|
| POST | `/api/v1/auth/register` | 用户注册 |
| POST | `/api/v1/auth/login` | 用户登录 |
| GET | `/api/v1/auth/captcha` | 获取验证码 |

### 用户相关（需要认证）

| 方法 | 路径 | 说明 |
|------|------|------|
| GET | `/api/v1/user/info` | 获取当前用户信息 |
| GET | `/api/v1/user/menus` | 获取用户菜单 |
| POST | `/api/v1/user/change-password` | 修改密码 |
| GET | `/api/v1/users?page=1&page_size=10` | 获取用户列表（分页） |
| PUT | `/api/v1/users/:id` | 更新用户 |
| DELETE | `/api/v1/users/:id` | 删除用户 |
| PUT | `/api/v1/users/:id/status` | 更新用户状态 |

### 角色相关（需要认证）

| 方法 | 路径 | 说明 |
|------|------|------|
| GET | `/api/v1/roles?page=1&page_size=10` | 获取角色列表（分页） |
| POST | `/api/v1/roles` | 创建角色 |
| DELETE | `/api/v1/roles/:id` | 删除角色 |

### 权限相关（需要认证）

| 方法 | 路径 | 说明 |
|------|------|------|
| GET | `/api/v1/permissions` | 获取权限列表 |
| POST | `/api/v1/permissions` | 创建权限 |
| PUT | `/api/v1/permissions/:id` | 更新权限 |
| DELETE | `/api/v1/permissions/:id` | 删除权限 |

### 角色权限分配

| 方法 | 路径 | 说明 |
|------|------|------|
| GET | `/api/v1/roles/:id/permissions` | 获取角色权限 |
| POST | `/api/v1/roles/:id/permissions` | 分配角色权限 |

### 用户角色分配

| 方法 | 路径 | 说明 |
|------|------|------|
| GET | `/api/v1/users/:id/roles` | 获取用户角色 |
| POST | `/api/v1/users/:id/roles` | 分配用户角色 |
| DELETE | `/api/v1/users/:id/roles` | 删除用户角色 |

---

## 🔐 权限控制

项目采用 **RBAC（Role-Based Access Control）** 权限模型，实现细粒度的权限管理。

### 权限模型

```
用户（User） ←→ 角色（Role） ←→ 权限（Permission）
```

### 权限类型

| 类型 | 说明 | 是否生成路由 | 是否显示菜单 |
|------|------|--------------|--------------|
| `menu` | 菜单权限 | ✅ 是 | ✅ 是 |
| `button` | 按钮权限 | ❌ 否 | ❌ 否 |

### 前端权限控制

#### 1. 动态路由生成

**文件**: `web/src/router/dynamicRoutes.js`

```javascript
// 1. 用户登录后获取权限菜单
const menus = await getUserMenus()

// 2. 转换为路由配置
const routes = generateRoutes(menus)

// 3. 动态添加到路由器
routes.forEach(route => {
  router.addRoute('Layout', route)
})
```

#### 2. 动态菜单渲染

**文件**: `web/src/views/Layout.vue`

```vue
<script setup>
const menuTree = computed(() => {
  const menus = userStore.menus || []
  // 构建树形结构
  return buildMenuTree(menus)
})
</script>

<template>
  <el-menu>
    <menu-item v-for="menu in menuTree" :key="menu.id" :menu="menu" />
  </el-menu>
</template>
```

#### 3. 按钮权限控制

**文件**: `web/src/stores/user.js`

```vue
<template>
  <el-button 
    v-permission="'system:user:add'" 
    @click="handleCreate"
  >
    新增用户
  </el-button>
</template>
```

#### 4. 路由守卫权限校验

**文件**: `web/src/router/index.js`

```javascript
router.beforeEach(async (to, from) => {
  // 1. 白名单检查
  if (whiteList.includes(to.path)) return true
  
  // 2. 登录检查
  if (!userStore.isLoggedIn) return '/login'
  
  // 3. 动态路由添加
  if (userStore.isLoggedIn && !hasAddedDynamicRoutes) {
    await userStore.initUserInfo()
    await addDynamicRoutes(userStore.menus, router)
  }
  
  // 4. 权限检查
  if (to.meta.permission) {
    if (!userStore.hasPermission(to.meta.permission)) {
      return '/403'
    }
  }
  
  return true
})
```

---

## 📦 部署说明

### 后端部署

#### 1. 编译二进制文件

```bash
go build -o gin-ops cmd/server/main.go
```

#### 2. 上传配置文件和二进制文件到服务器

```bash
# 上传文件
scp gin-ops user@server:/app/
scp conf/config.yaml user@server:/app/conf/
```

#### 3. 运行服务

```bash
cd /app
./gin-ops ./conf/config.yaml
```

建议使用 `systemd` 或 `supervisor` 管理进程。

---

### 前端部署

#### 1. 构建生产版本

```bash
cd web
npm run build
```

#### 2. 部署到 Web 服务器

**方案 A：由后端托管**

构建后的文件在 `web/dist` 目录，后端已配置静态文件服务：

```go
// 静态文件服务 - 托管前端构建产物
r.Static("/assets", "./web/dist/assets")
r.StaticFile("/favicon.ico", "./web/dist/favicon.ico")

// SPA 回退：非 API 路由返回 index.html
r.NoRoute(func(c *gin.Context) {
  c.File("./web/dist/index.html")
})
```

**方案 B：使用 Nginx 托管**

```nginx
server {
    listen 80;
    server_name your-domain.com;
    root /path/to/web/dist;
    index index.html;
    
    location / {
        try_files $uri $uri/ /index.html;
    }
    
    location /api {
        proxy_pass http://localhost:8080;
    }
}
```

---

## 🧪 测试

### 后端测试

```bash
# 运行所有测试
go test ./...

# 运行测试并查看覆盖率
go test -cover ./...

# 运行特定测试
go test -run TestLogin ./internal/user/service
```

### 前端测试

```bash
# TODO: 添加前端单元测试
npm run test
```

---

## 📄 许可证

待定

---

## 🤝 贡献指南

欢迎提交 Issue 和 Pull Request！

### 贡献流程

1. Fork 本项目
2. 创建特性分支 (`git checkout -b feature/AmazingFeature`)
3. 提交更改 (`git commit -m 'Add some AmazingFeature'`)
4. 推送到分支 (`git push origin feature/AmazingFeature`)
5. 打开 Pull Request

---

## 📮 联系方式

如有问题或建议，请提交 Issue 或联系项目维护者。

---

## 📚 参考资料

- [Gin 文档](https://gin-gonic.com/zh-cn/docs/)
- [Vue 3 文档](https://cn.vuejs.org/)
- [Element Plus 文档](https://element-plus.org/zh-CN/)
- [GORM 文档](https://gorm.io/zh_CN/docs/)
- [Pinia 文档](https://pinia.vuejs.org/zh/)

---

**注意**: 本项目已完成 RBAC 核心功能，可作为后台管理系统脚手架直接使用。