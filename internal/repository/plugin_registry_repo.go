package repository

import (
	"github.com/peon-union/media-kernel/internal/model"
	"gorm.io/gorm"
)

// PluginRegistryRepository 插件注册表仓储。
type PluginRegistryRepository struct {
	db *gorm.DB
}

// NewPluginRegistryRepository 创建 PluginRegistryRepository。
func NewPluginRegistryRepository(db *gorm.DB) *PluginRegistryRepository {
	return &PluginRegistryRepository{db: db}
}

// Upsert 创建或更新插件注册记录。
// 采用"先查询后更新或创建"的通用方式，避免使用数据库方言特性。
func (r *PluginRegistryRepository) Upsert(pr *model.PluginRegistry) error {
	var existing model.PluginRegistry
	result := r.db.Where("name = ?", pr.Name).First(&existing)

	if result.Error != nil {
		if result.Error == gorm.ErrRecordNotFound {
			// 不存在则创建
			return r.db.Create(pr).Error
		}
		return result.Error
	}

	// 存在则更新
	existing.Enabled = pr.Enabled
	existing.ManifestVersion = pr.ManifestVersion
	existing.LoadedAt = pr.LoadedAt
	return r.db.Save(&existing).Error
}

// FindAll 查找所有插件注册记录。
func (r *PluginRegistryRepository) FindAll() ([]model.PluginRegistry, error) {
	var plugins []model.PluginRegistry
	err := r.db.Find(&plugins).Error
	return plugins, err
}

// FindByName 根据名称查找插件注册记录。
func (r *PluginRegistryRepository) FindByName(name string) (*model.PluginRegistry, error) {
	var pr model.PluginRegistry
	err := r.db.Where("name = ?", name).First(&pr).Error
	if err != nil {
		return nil, err
	}
	return &pr, nil
}

// SetEnabled 设置插件启用状态。
func (r *PluginRegistryRepository) SetEnabled(name string, enabled bool) error {
	return r.db.Model(&model.PluginRegistry{}).Where("name = ?", name).Update("enabled", enabled).Error
}
