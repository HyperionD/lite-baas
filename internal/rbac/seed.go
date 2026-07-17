package rbac

import (
	"database/sql"
	"log"

	"golang.org/x/crypto/bcrypt"
)

// systemPermissions 系统预置权限列表
var systemPermissions = []struct {
	Code        string
	Name        string
	Description string
	Module      string
}{
	{"collection:read", "查看数据表", "查看集合列表和数据", "开发"},
	{"collection:write", "管理数据表", "创建、编辑、删除集合", "开发"},
	{"page:read", "查看应用页面", "查看应用页面列表", "开发"},
	{"page:write", "管理应用页面", "创建、编辑、发布应用页面", "开发"},
	{"workflow:read", "查看流程定义", "查看流程定义列表", "开发"},
	{"workflow:write", "管理流程定义", "创建、编辑、发布流程", "开发"},
	{"instance:read", "查看流程实例", "查看流程实例列表和详情", "开发"},
	{"instance:write", "管理流程实例", "启动、取消流程实例", "开发"},
	{"task:read", "查看我的待办", "查看待审批的任务列表", "开发"},
	{"task:approve", "审批流程任务", "审批或驳回流程任务", "开发"},
	{"menu:read", "查看菜单管理", "查看菜单列表", "开发"},
	{"menu:write", "管理菜单", "创建、编辑、删除菜单", "开发"},
	{"datasource:read", "查看数据源", "查看外部数据源列表", "开发"},
	{"datasource:write", "管理数据源", "创建、编辑、测试外部数据源", "开发"},
	{"user:read", "查看用户", "查看用户列表和详情", "系统管理"},
	{"user:write", "管理用户", "创建、编辑用户", "系统管理"},
	{"role:read", "查看角色", "查看角色列表和详情", "系统管理"},
	{"role:write", "管理角色", "创建、编辑角色基本信息", "系统管理"},
	{"role:permission", "分配角色权限", "为角色分配模块级和对象级权限", "系统管理"},
	{"org:read", "查看组织", "查看组织列表和详情", "系统管理"},
	{"org:write", "管理组织", "创建、编辑、删除组织", "系统管理"},
	{"announcement:read", "查看公告", "查看系统公告列表", "系统管理"},
	{"announcement:write", "管理公告", "创建、编辑、删除系统公告", "系统管理"},
}

// Seed 预置种子数据：系统权限、admin 角色、admin 用户。
func Seed(db *sql.DB) {
	// 检查是否已初始化
	var count int64
	if err := db.QueryRow("SELECT COUNT(*) FROM " + TableUsers).Scan(&count); err != nil {
		log.Printf("[database] 种子数据（检查用户数）失败: %v", err)
		return
	}
	if count > 0 {
		// 已初始化，仅检查并补充权限（升级场景）
		seedPermissionsIfEmpty(db)
		return
	}

	log.Println("[database] 正在初始化种子数据...")

	seedPermissionsIfEmpty(db)

	// 预置 admin 角色
	adminRoleID := seedAdminRole(db)

	// 为 admin 角色分配所有权限
	seedAdminPermissions(db, adminRoleID)

	// 预置管理员用户
	hash, err := bcrypt.GenerateFromPassword([]byte("admin123"), bcrypt.DefaultCost)
	if err != nil {
		log.Printf("[database] 种子数据（密码哈希）失败: %v", err)
		return
	}

	result, err := db.Exec(
		"INSERT INTO "+TableUsers+" (username, password_hash, display_name, email, status, created_at, updated_at) VALUES (?, ?, ?, ?, ?, datetime('now'), datetime('now'))",
		"admin", string(hash), "系统管理员", "admin@lite-baas.local", "active",
	)
	if err != nil {
		log.Printf("[database] 种子数据（管理员用户）写入失败: %v", err)
		return
	}
	adminUserID, _ := result.LastInsertId()

	// admin 用户关联 admin 角色
	_, err = db.Exec("INSERT OR IGNORE INTO user_roles (user_id, role_id) VALUES (?, ?)", adminUserID, adminRoleID)
	if err != nil {
		log.Printf("[database] 种子数据（用户角色关联）写入失败: %v", err)
		return
	}

	log.Println("[database] 种子数据初始化完成")
}

func seedPermissionsIfEmpty(db *sql.DB) {
	var permCount int
	db.QueryRow("SELECT COUNT(*) FROM permissions").Scan(&permCount)
	if permCount > 0 {
		return
	}

	for _, p := range systemPermissions {
		_, err := db.Exec(
			"INSERT INTO permissions (code, name, description, module, is_system) VALUES (?, ?, ?, ?, 1)",
			p.Code, p.Name, p.Description, p.Module,
		)
		if err != nil {
			log.Printf("[database] 权限种子写入失败 (%s): %v", p.Code, err)
		}
	}
	log.Println("[database] 系统权限种子已初始化")
}

func seedAdminRole(db *sql.DB) int64 {
	result, err := db.Exec(
		"INSERT INTO roles (name, slug, description, is_system, created_at, updated_at) VALUES (?, ?, ?, ?, datetime('now'), datetime('now'))",
		"系统管理员", "admin", "系统预置管理员角色，拥有所有权限", 1,
	)
	if err != nil {
		log.Printf("[database] admin 角色创建失败: %v", err)
		return 0
	}
	id, _ := result.LastInsertId()
	return id
}

func seedAdminPermissions(db *sql.DB, roleID int64) {
	for _, p := range systemPermissions {
		_, err := db.Exec(
			"INSERT OR IGNORE INTO role_permissions (role_id, permission_code) VALUES (?, ?)",
			roleID, p.Code,
		)
		if err != nil {
			log.Printf("[database] admin 权限分配失败 (%s): %v", p.Code, err)
		}
	}
}
