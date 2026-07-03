package main

import (
	"log"

	"lite-baas/internal/config"
	"lite-baas/internal/database"
	"lite-baas/internal/handler"
	"lite-baas/internal/repository"
	"lite-baas/internal/router"
)

func main() {
	// 加载配置
	cfg := config.Load()

	// 初始化数据库
	if err := database.Init(cfg); err != nil {
		log.Fatalf("[main] 数据库初始化失败: %v", err)
	}
	db := database.DB

	// 初始化 repository 层
	projectRepo := repository.NewProjectRepo(db)
	collectionRepo := repository.NewCollectionRepo(db)
	fieldRepo := repository.NewFieldRepo(db)
	userRepo := repository.NewUserRepo(db)
	roleRepo := repository.NewRoleRepo(db)
	orgRepo := repository.NewOrgRepo(db)
	permRepo := repository.NewPermissionRepo(db)
	uprRepo := repository.NewUserProjectRoleRepo(db)

	_ = permRepo // 权限仓库预留给后续使用

	// 初始化 handler 层
	projectH := handler.NewProjectHandler(db, projectRepo, collectionRepo)
	collectionH := handler.NewCollectionHandler(db, collectionRepo, fieldRepo)
	fieldH := handler.NewFieldHandler(db, collectionRepo, fieldRepo)
	dataH := handler.NewDataHandler(db, projectRepo, collectionRepo)
	authH := handler.NewAuthHandler(userRepo, uprRepo, cfg)
	userH := handler.NewUserHandler(userRepo, uprRepo)
	roleH := handler.NewRoleHandler(roleRepo)
	orgH := handler.NewOrgHandler(orgRepo)

	// 设置路由（含静态数据 API 和 RBAC 中间件）
	r := router.Setup(&router.Handlers{
		Project:    projectH,
		Collection: collectionH,
		Field:      fieldH,
		Data:       dataH,
		Auth:       authH,
		User:       userH,
		Role:       roleH,
		Org:        orgH,
	}, cfg, userRepo, projectRepo)

	// 启动服务
	addr := ":" + cfg.Port
	log.Printf("[main] lite-baas 服务启动在 %s", addr)
	log.Printf("[main] 数据库路径: %s", cfg.DBPath)
	if err := r.Run(addr); err != nil {
		log.Fatalf("[main] 服务启动失败: %v", err)
	}
}
