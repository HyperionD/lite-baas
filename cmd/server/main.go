package main

import (
	"log"

	"lite-baas/internal/appdev"
	"lite-baas/internal/baas"
	"lite-baas/internal/datasource"
	"lite-baas/internal/rbac"
	"lite-baas/internal/router"
	"lite-baas/internal/workflow"

	_ "github.com/go-sql-driver/mysql"
	_ "github.com/lib/pq"
	_ "github.com/mattn/go-sqlite3"
	_ "gitee.com/chunanyong/dm"
)

func main() {
	cfg := baas.Load()
	db, err := baas.OpenDB(cfg)
	if err != nil {
		log.Fatalf("[main] 数据库初始化失败: %v", err)
	}

	// 按模块迁移（系统表无跨模块外键，顺序仅按可读性）
	if err := baas.Migrate(db); err != nil {
		log.Fatalf("[main] baas 迁移失败: %v", err)
	}
	if err := rbac.Migrate(db); err != nil {
		log.Fatalf("[main] rbac 迁移失败: %v", err)
	}
	if err := appdev.Migrate(db); err != nil {
		log.Fatalf("[main] appdev 迁移失败: %v", err)
	}
	if err := workflow.Migrate(db); err != nil {
		log.Fatalf("[main] workflow 迁移失败: %v", err)
	}
	if err := datasource.Migrate(db); err != nil {
		log.Fatalf("[main] datasource 迁移失败: %v", err)
	}
	rbac.Seed(db)

	// 多数据源管理器（外部数据源连接池）
	dsManager := datasource.NewManager(cfg.JWTSecret, db)
	dsRepo := dsManager.Repo()
	dsHandler := datasource.NewDataSourceHandler(dsRepo, dsManager)

	// baas 数据平台
	collectionRepo := baas.NewCollectionRepo(db)
	fieldRepo := baas.NewFieldRepo(db)
	collectionH := baas.NewCollectionHandler(db, collectionRepo, fieldRepo, dsManager)
	fieldH := baas.NewFieldHandler(db, collectionRepo, fieldRepo, dsManager)
	dataH := baas.NewDataHandler(db, collectionRepo, dsManager)

	// rbac
	userRepo := rbac.NewUserRepo(db)
	roleRepo := rbac.NewRoleRepo(db)
	orgRepo := rbac.NewOrgRepo(db)
	permRepo := rbac.NewPermissionRepo(db)
	userRoleRepo := rbac.NewUserRoleRepo(db)
	authH := rbac.NewAuthHandler(userRepo, permRepo, userRoleRepo, cfg)
	userH := rbac.NewUserHandler(userRepo, userRoleRepo, roleRepo)
	roleH := rbac.NewRoleHandler(roleRepo)
	orgH := rbac.NewOrgHandler(orgRepo)
	permH := rbac.NewPermissionHandler(permRepo, roleRepo)

	// appdev（页面构建/菜单）
	pageRepo := appdev.NewPageRepo(db)
	menuRepo := appdev.NewMenuRepo(db)
	pageH := appdev.NewPageHandler(db, pageRepo)
	menuH := appdev.NewMenuHandler(menuRepo)

	// workflow
	defRepo := workflow.NewWorkflowDefRepo(db)
	instanceRepo := workflow.NewWorkflowInstanceRepo(db)
	taskRepo := workflow.NewWorkflowTaskRepo(db)
	licenseMgr := baas.NewCommunityManager()
	engine := workflow.NewWorkflowEngine(db, defRepo, instanceRepo, taskRepo, licenseMgr)
	// userRepo 作为 workflow.UserQuerier 传入（rbac.UserRepo.DisplayName 满足接口）
	workflowH := workflow.NewWorkflowHandler(db, defRepo, instanceRepo, taskRepo, userRepo, engine, licenseMgr)

	licenseH := baas.NewLicenseHandler(licenseMgr)

	announcementH := baas.NewAnnouncementHandler(db)

	r := router.Setup(&router.Handlers{
		Collection: collectionH, Field: fieldH, Data: dataH,
		DataSource: dsHandler,
		Auth: authH, User: userH, Role: roleH, Org: orgH,
		Page: pageH, Menu: menuH, Workflow: workflowH,
		License: licenseH, Announcement: announcementH,
		Permission: permH,
	}, cfg, userRepo, permRepo)
	addr := ":" + cfg.Port
	log.Printf("[main] lite-baas 服务启动在 %s", addr)
	if err := r.Run(addr); err != nil {
		log.Fatalf("[main] 服务启动失败: %v", err)
	}
}
