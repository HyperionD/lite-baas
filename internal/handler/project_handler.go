package handler

import (
	"fmt"
	"strconv"

	"lite-baas/internal/models"
	"lite-baas/internal/repository"
	appErr "lite-baas/pkg/errors"
	"lite-baas/pkg/pagination"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// ProjectHandler 项目管理 HTTP 处理器，包含业务逻辑。
type ProjectHandler struct {
	repo           *repository.ProjectRepo
	collectionRepo *repository.CollectionRepo
	db             *gorm.DB
}

// NewProjectHandler 创建 ProjectHandler 实例。
func NewProjectHandler(db *gorm.DB, repo *repository.ProjectRepo, cr *repository.CollectionRepo) *ProjectHandler {
	return &ProjectHandler{
		repo:           repo,
		collectionRepo: cr,
		db:             db,
	}
}

// Create 创建项目 POST /api/v1/projects
func (h *ProjectHandler) Create(c *gin.Context) {
	var req models.CreateProjectReq
	if err := c.ShouldBindJSON(&req); err != nil {
		RespondError(c, err)
		return
	}

	p := &models.Project{
		Name:        req.Name,
		Slug:        req.Slug,
		Description: req.Description,
		Status:      "active",
	}
	if err := h.repo.Create(p); err != nil {
		RespondError(c, appErr.Conflict("项目名或 slug 已存在"))
		return
	}
	Created(c, p)
}

// List 列出所有项目 GET /api/v1/projects
func (h *ProjectHandler) List(c *gin.Context) {
	p := pagination.FromQuery(c)
	projects, total, err := h.repo.FindAll(p.Page, p.PageSize)
	if err != nil {
		RespondError(c, appErr.Internal("获取项目列表失败"))
		return
	}
	meta := pagination.Meta{Total: total, Page: p.Page, PageSize: p.PageSize}
	SuccessWithMeta(c, projects, meta)
}

// Get 获取单个项目 GET /api/v1/projects/:pid
func (h *ProjectHandler) Get(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("pid"), 10, 64)
	if err != nil {
		RespondError(c, err)
		return
	}
	project, err := h.repo.FindByID(uint(id))
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			RespondError(c, appErr.NotFound("项目"))
		} else {
			RespondError(c, appErr.Internal("获取项目失败"))
		}
		return
	}
	Success(c, project)
}

// Update 更新项目 PUT /api/v1/projects/:pid
func (h *ProjectHandler) Update(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("pid"), 10, 64)
	if err != nil {
		RespondError(c, err)
		return
	}

	// 先查找项目
	project, err := h.repo.FindByID(uint(id))
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			RespondError(c, appErr.NotFound("项目"))
		} else {
			RespondError(c, appErr.Internal("获取项目失败"))
		}
		return
	}

	var req models.UpdateProjectReq
	if err := c.ShouldBindJSON(&req); err != nil {
		RespondError(c, err)
		return
	}

	// 应用部分更新
	if req.Name != nil {
		project.Name = *req.Name
	}
	if req.Slug != nil {
		project.Slug = *req.Slug
	}
	if req.Description != nil {
		project.Description = *req.Description
	}
	if req.Status != nil {
		project.Status = *req.Status
	}

	if err := h.repo.Update(project); err != nil {
		RespondError(c, appErr.Conflict("项目名或 slug 已存在"))
		return
	}
	Success(c, project)
}

// Delete 删除项目及关联的所有数据表和物理表 DELETE /api/v1/projects/:pid
func (h *ProjectHandler) Delete(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("pid"), 10, 64)
	if err != nil {
		RespondError(c, err)
		return
	}

	// 确认项目存在
	if _, err := h.repo.FindByID(uint(id)); err != nil {
		if err == gorm.ErrRecordNotFound {
			RespondError(c, appErr.NotFound("项目"))
		} else {
			RespondError(c, appErr.Internal("获取项目失败"))
		}
		return
	}

	// 查找该项目下所有数据表
	collections, err := h.collectionRepo.FindAll(uint(id))
	if err != nil {
		RespondError(c, appErr.Internal("获取数据表列表失败"))
		return
	}

	// 级联删除：删物理表 → 删字段/集合记录
	for _, col := range collections {
		h.db.Exec(fmt.Sprintf("DROP TABLE IF EXISTS %s", col.DbTableName))
	}

	// 事务中删除所有字段记录、集合记录和项目记录
	err = h.db.Transaction(func(tx *gorm.DB) error {
		for _, col := range collections {
			if err := tx.Where("collection_id = ?", col.ID).Delete(&models.Field{}).Error; err != nil {
				return err
			}
		}
		if err := tx.Where("project_id = ?", id).Delete(&models.Collection{}).Error; err != nil {
			return err
		}
		if err := tx.Delete(&models.Project{}, id).Error; err != nil {
			return err
		}
		return nil
	})
	if err != nil {
		RespondError(c, appErr.Internal("删除项目失败"))
		return
	}

	NoContent(c)
}
