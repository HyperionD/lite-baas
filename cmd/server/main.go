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
	cfg := config.Load()

	if err := database.Init(cfg); err != nil {
		log.Fatalf("[main] 数据库初始化失败: %v", err)
	}
	db := database.DB

	collectionRepo := repository.NewCollectionRepo(db)
	fieldRepo := repository.NewFieldRepo(db)
	userRepo := repository.NewUserRepo(db)
	roleRepo := repository.NewRoleRepo(db)
	orgRepo := repository.NewOrgRepo(db)
	pageRepo := repository.NewPageRepo(db)
	menuRepo := repository.NewMenuRepo(db)

	collectionH := handler.NewCollectionHandler(db, collectionRepo, fieldRepo)
	fieldH := handler.NewFieldHandler(db, collectionRepo, fieldRepo)
	dataH := handler.NewDataHandler(db, collectionRepo)
	authH := handler.NewAuthHandler(userRepo, cfg)
	userH := handler.NewUserHandler(userRepo)
	roleH := handler.NewRoleHandler(roleRepo)
	orgH := handler.NewOrgHandler(orgRepo)
	pageH := handler.NewPageHandler(db, pageRepo)
	menuH := handler.NewMenuHandler(menuRepo)

	r := router.Setup(&router.Handlers{
		Collection: collectionH,
		Field:      fieldH,
		Data:       dataH,
		Auth:       authH,
		User:       userH,
		Role:       roleH,
		Org:        orgH,
		Page:       pageH,
		Menu:       menuH,
	}, cfg, userRepo)

	addr := ":" + cfg.Port
	log.Printf("[main] lite-baas 服务启动在 %s", addr)
	log.Printf("[main] 数据库路径: %s", cfg.DBPath)
	if err := r.Run(addr); err != nil {
		log.Fatalf("[main] 服务启动失败: %v", err)
	}
}
