package api

import (
	"gin-ops/internal/middleware"
	userHandler "gin-ops/internal/user/handler"
	logger "gin-ops/pkg"
	"net/http"

	"github.com/gin-gonic/gin"
)

func SetupRouter() *gin.Engine {
	r := gin.New()
	r.Use(logger.GinLogger(), logger.GinRecovery(true))

	r.RedirectTrailingSlash = false
	// Health check
	r.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok"})
	})

	// 静态文件服务 - 托管前端构建产物
	r.Static("/assets", "./web/dist/assets")
	r.StaticFile("/favicon.ico", "./web/dist/favicon.ico")

	// API v1 routes
	v1 := r.Group("/api/v1")
	{
		uHandler := userHandler.NewUserHandler()
		rHandler := userHandler.NewRoleHandler()

		// 公开路由（不需要登录）
		auth := v1.Group("/auth")
		/*
			/api/v1/auth/register - 注册（公开）
			/api/v1/auth/login - 登录（公开）
		*/
		{
			auth.POST("/register", uHandler.Register)
			auth.POST("/login", uHandler.Login)
			auth.GET("/captcha", uHandler.GetCaptcha)
		}

		// 需要认证的路由
		protected := v1.Group("")
		protected.Use(middleware.JWTAuth())
		// protected.Use(middleware.PermissionMiddleware())
		/*
			/api/v1/user/info - 获取当前用户信息（需要登录）
			/api/v1/users - 用户列表（需要登录）
			/api/v1/users/:id - 更新/删除用户（需要登录）
		*/
		{
			// ======================
			// 用户模块
			// ======================
			protected.GET("/user/info", uHandler.GetUserInfo)
			protected.GET("/user/menus", uHandler.GetUserMenus)
			protected.POST("/user/change-password", uHandler.ChangePassword)
			protected.GET("/users", uHandler.ListUsers)
			protected.PUT("/users/:id", uHandler.UpdateUser)
			protected.DELETE("/users/:id", uHandler.DeleteUser)

			// 用户状态修改
			protected.PUT("/users/:id/status", uHandler.UpdateUserStatus)
			// 分配角色
			protected.POST("/users/:id/roles", rHandler.AssignRole)
			// 删除角色
			protected.DELETE("/users/:id/roles", rHandler.RemoveUserRole)
			// 获取单个角色
			protected.GET("/users/:id/roles", rHandler.GetUserRoles)

			// ======================
			// 角色模块
			// ======================
			protected.GET("/roles", rHandler.ListRoles)
			// 创建
			protected.POST("/roles", rHandler.CreateRole)
			// 删除
			protected.DELETE("/roles/:id", rHandler.DeleteRole)
			// 获取用户权限
			protected.GET("/roles/:id/permissions", rHandler.GetRolePermissions)
			// 分配权限
			protected.POST("/roles/:id/permissions", rHandler.AssignPermissions)

			// ======================
			// 权限模块
			// ======================
			// 获取所有权限
			protected.GET("/permissions", rHandler.ListPermissions)
			// 创建权限
			protected.POST("/permissions", rHandler.CreatePermission)
			// 删创权限
			protected.DELETE("/permissions/:id", rHandler.DeletePermission)
			// 更新权限
			protected.PUT("/permissions/:id", rHandler.UpdatePermission)

		}
	}

	// SPA 回退：非 API 路由返回 index.html（前端路由接管）
	r.NoRoute(func(c *gin.Context) {
		path := c.Request.URL.Path
		// API 路由返回 404 JSON
		if len(path) >= 4 && path[:4] == "/api" {
			c.JSON(http.StatusNotFound, gin.H{
				"msg": "404",
			})
			return
		}
		// 其他路由返回 index.html（SPA）
		c.File("./web/dist/index.html")
	})

	return r
}
