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
		// 已初始化，补充升级场景的权限和角色
		seedPermissionsIfEmpty(db)
		seedAdminRoleIfMissing(db)
		seedAdminUserRoleIfMissing(db)
		seedSystemMenusIfEmpty(db)
		updateMenuIcons(db)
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

	// 预置系统菜单（仅当 menus 表为空时）
	seedSystemMenusIfEmpty(db)

	// 无论是否为新建库，都尝试迁移现有菜单图标为 Tabler Icons
	updateMenuIcons(db)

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

// seedAdminRoleIfMissing 检查并创建 admin 角色（升级场景）。
func seedAdminRoleIfMissing(db *sql.DB) {
	var roleID int64
	err := db.QueryRow("SELECT id FROM "+TableRoles+" WHERE slug = 'admin'").Scan(&roleID)
	if err == nil {
		// 角色已存在，检查是否已有权限绑定
		var permCount int
		db.QueryRow("SELECT COUNT(*) FROM role_permissions WHERE role_id = ?", roleID).Scan(&permCount)
		if permCount > 0 {
			return // 已初始化，跳过
		}
		// 角色存在但无权限（旧数据），补充所有权限
		seedAdminPermissions(db, roleID)
		return
	}
	// 角色不存在，创建
	roleID = seedAdminRole(db)
	if roleID > 0 {
		seedAdminPermissions(db, roleID)
	}
}

// seedAdminUserRoleIfMissing 检查并将 admin 用户关联到 admin 角色（升级场景）。
func seedAdminUserRoleIfMissing(db *sql.DB) {
	// 查找 admin 用户
	var userID uint64
	err := db.QueryRow("SELECT id FROM "+TableUsers+" WHERE username = 'admin'").Scan(&userID)
	if err != nil {
		return // admin 用户不存在，不做处理
	}

	// 查找 admin 角色
	var roleID uint64
	err = db.QueryRow("SELECT id FROM "+TableRoles+" WHERE slug = 'admin'").Scan(&roleID)
	if err != nil {
		return // admin 角色不存在
	}

	// 关联用户和角色
	_, err = db.Exec("INSERT OR IGNORE INTO user_roles (user_id, role_id) VALUES (?, ?)", userID, roleID)
	if err != nil {
		log.Printf("[database] admin 用户角色关联失败: %v", err)
	}
}

// systemMenus 系统预置菜单列表
var systemMenus = []struct {
	Name           string
	Path           string
	Icon           string
	ParentSortOrder int
	SortOrder      int
	IsHeader       bool
	PermissionCode string
}{
	{"开发", "", "", 0, 10, true, ""},
	{"数据表管理", "/collections", "IconDatabase", 10, 11, false, "collection:read"},
	{"应用开发", "/pages", "IconCode", 10, 12, false, "page:read"},
	{"流程管理", "/workflows", "IconRoute", 10, 13, false, "workflow:read"},
	{"流程实例", "/workflow-instances", "IconListDetails", 10, 14, false, "instance:read"},
	{"我的待办", "/workflow-tasks", "IconBell", 10, 15, false, "task:read"},
	{"菜单管理", "/menus", "IconMenuDeep", 10, 16, false, "menu:read"},
	{"数据源管理", "/datasources", "IconPlugConnected", 10, 17, false, "datasource:read"},
	{"系统管理", "", "", 0, 20, true, ""},
	{"用户管理", "/users", "IconUsers", 20, 21, false, "user:read"},
	{"角色管理", "/roles", "IconShieldLock", 20, 22, false, "role:read"},
	{"组织管理", "/orgs", "IconBuildingCommunity", 20, 23, false, "org:read"},
	{"公告管理", "/announcements", "IconNews", 20, 24, false, "announcement:read"},
}

func seedSystemMenusIfEmpty(db *sql.DB) {
	var count int
	if err := db.QueryRow("SELECT COUNT(*) FROM menus").Scan(&count); err != nil {
		log.Printf("[database] 检查菜单种子数据失败: %v", err)
		return
	}
	if count > 0 {
		return
	}

	// 先插入 header 再插入子菜单
	// 记录 header 的 id 映射
	headerIDs := make(map[int]int64) // sort_order → id
	for _, m := range systemMenus {
		if !m.IsHeader {
			continue
		}
		result, err := db.Exec(
			"INSERT INTO menus (name, path, icon, parent_id, sort_order, is_header, permission_code, created_at, updated_at) VALUES (?, '', '', NULL, ?, 1, '', datetime('now'), datetime('now'))",
			m.Name, m.SortOrder,
		)
		if err != nil {
			log.Printf("[database] 菜单 header 写入失败 (%s): %v", m.Name, err)
			continue
		}
		id, _ := result.LastInsertId()
		headerIDs[m.SortOrder] = id
	}

	// 插入子菜单
	for _, m := range systemMenus {
		if m.IsHeader {
			continue
		}
		parentID := headerIDs[m.ParentSortOrder]
		_, err := db.Exec(
			"INSERT INTO menus (name, path, icon, parent_id, sort_order, is_header, permission_code, created_at, updated_at) VALUES (?, ?, ?, ?, ?, 0, ?, datetime('now'), datetime('now'))",
			m.Name, m.Path, m.Icon, parentID, m.SortOrder, m.PermissionCode,
		)
		if err != nil {
			log.Printf("[database] 菜单种子写入失败 (%s): %v", m.Name, err)
		}
	}
	log.Println("[database] 系统菜单种子已初始化")
}

// updateMenuIcons 将现有菜单图标从 Element Plus 名称迁移到 Tabler Icons。
// 仅当数据库中仍有旧图标名时执行。
func updateMenuIcons(db *sql.DB) {
	// 按旧图标名批量迁移
	iconUpdates := map[string]string{
		"Collection":   "IconDatabase",
		"Document":     "IconFile",
		"Share":        "IconRoute",
		"Grid":         "IconGridDots",
		"Bell":         "IconBell",
		"Menu":         "IconMenuDeep",
		"Connection":   "IconPlugConnected",
		"User":         "IconUsers",
		"Setting":      "IconSettings",
		"DataBoard":    "IconGauge",
		"FolderOpened": "IconFolder",
		"HomeFilled":   "IconHome",
		"Tools":        "IconTool",
		"TrendCharts":  "IconChartLine",
		"Monitor":      "IconDeviceDesktop",
		"Key":          "IconKey",
		"Lock":         "IconLock",
		"EditPen":      "IconEdit",
		"Star":         "IconStar",
		"Link":         "IconLink",
		"Clock":        "IconClock",
	}

	for oldIcon, newIcon := range iconUpdates {
		_, err := db.Exec("UPDATE menus SET icon = ? WHERE icon = ?", newIcon, oldIcon)
		if err != nil {
			log.Printf("[database] 菜单图标迁移失败 (%s -> %s): %v", oldIcon, newIcon, err)
		}
	}

	// 按菜单名覆盖特定图标的精确值（处理旧图标名冲突的情况）
	nameUpdates := map[string]string{
		"应用开发": "IconCode",
		"组织管理": "IconBuildingCommunity",
		"公告管理": "IconNews",
	}
	for name, icon := range nameUpdates {
		_, err := db.Exec("UPDATE menus SET icon = ? WHERE name = ?", icon, name)
		if err != nil {
			log.Printf("[database] 菜单图标按名更新失败 (%s -> %s): %v", name, icon, err)
		}
	}
}
