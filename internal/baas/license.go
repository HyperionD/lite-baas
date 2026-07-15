package baas

import (
	"fmt"
	"time"

	appErr "lite-baas/pkg/errors"
)

// Edition 授权版本。
type Edition string

const (
	EditionCommunity  Edition = "community"
	EditionEnterprise Edition = "enterprise"
)

// Feature 功能特性标识。
type Feature string

const (
	FeatureWorkflow           Feature = "workflow"
	FeatureWorkflowScript     Feature = "workflow_script"
	FeatureWorkflowTimer      Feature = "workflow_timer"
	FeatureWorkflowSubprocess Feature = "workflow_subprocess"
)

// Info 授权信息。
type Info struct {
	Valid        bool       `json:"valid"`
	Edition      Edition    `json:"edition"`
	Features     []Feature  `json:"features"`
	ExpiresAt    *time.Time `json:"expires_at,omitempty"`
	MaxInstances int        `json:"max_instances"`
	LicensedTo   string     `json:"licensed_to,omitempty"`
}

// Manager 授权管理器接口。
type Manager interface {
	CheckFeature(feature Feature) error
	GetInfo() *Info
	Activate(key string) (*Info, error)
}

// communityFeatures 社区版支持的功能。
var communityFeatures = []Feature{FeatureWorkflow}

// CommunityManager 社区版 Manager Stub。
type CommunityManager struct{}

func NewCommunityManager() *CommunityManager {
	return &CommunityManager{}
}

func (m *CommunityManager) CheckFeature(feature Feature) error {
	for _, f := range communityFeatures {
		if f == feature {
			return nil
		}
	}
	return appErr.Forbidden(fmt.Sprintf("功能 %s 需要企业版授权", feature))
}

func (m *CommunityManager) GetInfo() *Info {
	return &Info{
		Valid:        true,
		Edition:      EditionCommunity,
		Features:     communityFeatures,
		MaxInstances: 0,
	}
}

func (m *CommunityManager) Activate(key string) (*Info, error) {
	return nil, appErr.BadRequest("社区版不支持授权激活")
}
