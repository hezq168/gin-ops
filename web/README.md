## Kube-Ops 前端项目概览

这是一个基于 Vue 3 + Vite + Element Plus 构建的 Kubernetes 运维管理平台前端应用。

### 技术栈
- **框架**: Vue 3 (Composition API)
- **构建工具**: Vite
- **UI 组件库**: Element Plus
- **状态管理**: Pinia
- **路由**: Vue Router
- **HTTP 客户端**: Axios
- **图标**: @element-plus/icons-vue

### 项目结构
```
web/
├── src/
│   ├── api/              # API 接口定义
│   │   ├── auth.js       # 认证相关接口
│   │   ├── cluster.js    # 集群管理接口
│   │   ├── permission.js # 权限管理接口
│   │   ├── resource.js   # K8s 资源接口
│   │   └── user.js       # 用户管理接口
│   ├── assets/           # 静态资源
│   ├── components/       # 公共组件
│   ├── directives/       # 自定义指令
│   │   └── permission.js # 权限控制指令
│   ├── router/           # 路由配置
│   │   ├── dynamicRoutes.js # 动态路由生成
│   │   └── index.js      # 路由主配置
│   ├── stores/           # 状态管理
│   │   └── user.js       # 用户状态
│   ├── utils/            # 工具函数
│   │   ├── loadComponent.js # 动态组件加载
│   │   └── request.js    # HTTP 请求封装
│   ├── views/            # 页面组件
│   │   ├── system/       # 系统管理页面
│   │   │   ├── PermissionList.vue # 权限管理
│   │   │   ├── RoleList.vue       # 角色管理
│   │   │   └── UserList.vue       # 用户管理
│   │   ├── ClusterDetail.vue      # 集群详情
│   │   ├── ClusterList.vue        # 集群列表
│   │   ├── Layout.vue             # 布局组件
│   │   └── Login.vue              # 登录页面
│   ├── App.vue           # 根组件
│   ├── main.js           # 入口文件
│   └── style.css         # 全局样式
├── public/               # 公共资源
├── package.json          # 依赖配置
└── vite.config.js        # Vite 配置
```

### 核心功能模块

1. **认证授权**
   - 用户登录/登出
   - JWT Token 管理
   - 权限控制（基于角色的访问控制 RBAC）

2. **系统管理**
   - 用户管理：增删改查、状态切换、角色分配
   - 角色管理：角色创建、删除
   - 权限管理：权限树形结构、角色权限分配

3. **Kubernetes 集群管理**
   - 集群添加/删除
   - 集群连接测试
   - 集群资源查看（节点、命名空间、Pod）

4. **权限控制系统**
   - 前端权限指令 `v-permission`
   - 菜单权限控制
   - 按钮级权限控制
   - 动态路由生成

### 特色功能

1. **权限控制**
   - 使用自定义指令 `v-permission` 实现元素级别的权限控制
   - 基于用户角色动态显示/隐藏菜单和按钮
   - 支持菜单和按钮两种权限类型

2. **动态路由**
   - 根据后端返回的菜单数据动态生成路由
   - 支持路由懒加载

3. **响应式设计**
   - 侧边栏可折叠
   - 适配不同屏幕尺寸

4. **用户体验**
   - 加载状态提示
   - 操作确认对话框
   - 成功/失败消息提示
   - 页面过渡动画

5. **K8s 资源展示**
   - 节点状态监控
   - Pod 状态实时显示（带颜色标识）
   - 命名空间管理
   - 容器重启次数统计