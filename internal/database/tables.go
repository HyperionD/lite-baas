package database

// 系统表名常量，统一管理避免魔法字符串。
const (
	TableCollections   = "collections"
	TableFields        = "fields"
	TableOrganizations = "organizations"
	TableUsers         = "users"
	TableRoles         = "roles"
	TablePages         = "pages"
	TableMenus         = "menus"
)

// AllTables 返回所有系统表名，用于迁移和清理。
func AllTables() []string {
	return []string{
		TableCollections,
		TableFields,
		TableOrganizations,
		TableUsers,
		TableRoles,
		TablePages,
		TableMenus,
	}
}
