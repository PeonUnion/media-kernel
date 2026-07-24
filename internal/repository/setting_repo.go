package repository

import (
	"github.com/peon-union/media-kernel/internal/model"
	"gorm.io/gorm"
)

// SettingRepository 系统设置仓储。
type SettingRepository struct {
	db *gorm.DB
}

// NewSettingRepository 创建 SettingRepository。
func NewSettingRepository(db *gorm.DB) *SettingRepository {
	return &SettingRepository{db: db}
}

// Get 获取指定键的值，不存在时返回空字符串。
func (r *SettingRepository) Get(key string) (string, error) {
	var s model.SystemSetting
	err := r.db.Where("key = ?", key).First(&s).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return "", nil
		}
		return "", err
	}
	return s.Value, nil
}

// Set 设置指定键的值（不存在则创建，存在则更新）。
func (r *SettingRepository) Set(key, value string) error {
	var s model.SystemSetting
	result := r.db.Where("key = ?", key).First(&s)
	if result.Error != nil {
		if result.Error == gorm.ErrRecordNotFound {
			return r.db.Create(&model.SystemSetting{Key: key, Value: value}).Error
		}
		return result.Error
	}
	return r.db.Model(&s).Update("value", value).Error
}
