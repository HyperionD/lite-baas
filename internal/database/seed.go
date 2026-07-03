package database

import (
	"log"

	"lite-baas/internal/models"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

// seedData 预置种子数据：权限、角色、管理员用户。
func seedData(db *gorm.DB) {
	// 检查是否已初始化（权限表有数据则跳过）
	var count int64
	db.Model(&models.Permission{}).Count(&count)
	if count > 0 {
		return
	}

	log.Println("[database] 正在初始化种子数据...")

	// 预置权限（13 条）
	permissions := []models.Permission{
		{Code: "project:read", Name: "查看项目", Resource: "project", Action: "read", Description: "查看项目列表和详情"},
		{Code: "project:create", Name: "创建项目", Resource: "project", Action: "create", Description: "创建新项目"},
		{Code: "project:update", Name: "更新项目", Resource: "project", Action: "update", Description: "修改项目信息"},
		{Code: "project:delete", Name: "删除项目", Resource: "project", Action: "delete", Description: "删除项目及所有关联数据"},
		{Code: "collection:read", Name: "查看数据表", Resource: "collection", Action: "read", Description: "查看数据表定义和字段"},
		{Code: "collection:create", Name: "创建数据表", Resource: "collection", Action: "create", Description: "创建新的数据表"},
		{Code: "collection:update", Name: "更新数据表", Resource: "collection", Action: "update", Description: "修改数据表和字段定义"},
		{Code: "collection:delete", Name: "删除数据表", Resource: "collection", Action: "delete", Description: "删除数据表及所有记录"},
		{Code: "data:read", Name: "读取数据", Resource: "data", Action: "read", Description: "查询和读取数据记录"},
		{Code: "data:create", Name: "创建数据", Resource: "data", Action: "create", Description: "新增数据记录"},
		{Code: "data:update", Name: "更新数据", Resource: "data", Action: "update", Description: "修改数据记录"},
		{Code: "data:delete", Name: "删除数据", Resource: "data", Action: "delete", Description: "删除数据记录（软删除）"},
		{Code: "rbac:manage", Name: "RBAC管理", Resource: "rbac", Action: "manage", Description: "管理用户、角色和组织机构"},
	}

	if err := db.Create(&permissions).Error; err != nil {
		log.Printf("[database] 种子数据（权限）写入失败: %v", err)
		return
	}

	// 预置管理员角色（拥有全部权限）
	adminRole := models.Role{
		Name:        "管理员",
		Slug:        "admin",
		Description: "系统管理员，拥有所有权限",
		IsSystem:    true,
	}
	if err := db.Create(&adminRole).Error; err != nil {
		log.Printf("[database] 种子数据（管理员角色）写入失败: %v", err)
		return
	}
	for _, p := range permissions {
		db.Create(&models.RolePermission{RoleID: adminRole.ID, PermissionID: p.ID})
	}

	// 预置观察者角色（只读权限）
	viewerRole := models.Role{
		Name:        "观察者",
		Slug:        "viewer",
		Description: "只读观察者，可查看项目和数据库内容",
		IsSystem:    true,
	}
	if err := db.Create(&viewerRole).Error; err != nil {
		log.Printf("[database] 种子数据（观察者角色）写入失败: %v", err)
		return
	}
	// 仅关联只读权限
	readCodes := map[string]bool{"project:read": true, "collection:read": true, "data:read": true}
	for _, p := range permissions {
		if readCodes[p.Code] {
			db.Create(&models.RolePermission{RoleID: viewerRole.ID, PermissionID: p.ID})
		}
	}

	// 预置管理员用户
	hash, err := bcrypt.GenerateFromPassword([]byte("admin123"), bcrypt.DefaultCost)
	if err != nil {
		log.Printf("[database] 种子数据（密码哈希）失败: %v", err)
		return
	}
	adminUser := models.User{
		Username:     "admin",
		PasswordHash: string(hash),
		DisplayName:  "系统管理员",
		Email:        "admin@lite-baas.local",
		Status:       "active",
	}
	if err := db.Create(&adminUser).Error; err != nil {
		log.Printf("[database] 种子数据（管理员用户）写入失败: %v", err)
		return
	}

	// 为管理员绑定全局管理员角色
	db.Create(&models.UserProjectRole{
		UserID: adminUser.ID,
		RoleID: adminRole.ID,
	})

	log.Println("[database] 种子数据初始化完成")
}
