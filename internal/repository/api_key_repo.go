package repository

import (
	"github.com/peon-union/media-kernel/internal/model"
	"gorm.io/gorm"
)

// APIKeyRepository API Key 仓储。
type APIKeyRepository struct {
	db *gorm.DB
}

// NewAPIKeyRepository 创建 APIKeyRepository。
func NewAPIKeyRepository(db *gorm.DB) *APIKeyRepository {
	return &APIKeyRepository{db: db}
}

// Create 创建 API Key 记录。
func (r *APIKeyRepository) Create(ak *model.APIKey) error {
	return r.db.Create(ak).Error
}

// FindByKeyHash 根据 KeyHash 查找 API Key。
func (r *APIKeyRepository) FindByKeyHash(keyHash string) (*model.APIKey, error) {
	var ak model.APIKey
	err := r.db.Where("key_hash = ?", keyHash).First(&ak).Error
	if err != nil {
		return nil, err
	}
	return &ak, nil
}

// FindByUserID 根据用户 ID 查找所有 API Key。
func (r *APIKeyRepository) FindByUserID(userID uint) ([]model.APIKey, error) {
	var keys []model.APIKey
	err := r.db.Where("user_id = ?", userID).Find(&keys).Error
	return keys, err
}

// UpdateLastUsedAt 更新 API Key 的最后使用时间。
func (r *APIKeyRepository) UpdateLastUsedAt(id uint, lastUsedAt interface{}) error {
	return r.db.Model(&model.APIKey{}).Where("id = ?", id).Update("last_used_at", lastUsedAt).Error
}

// Delete 删除 API Key。
func (r *APIKeyRepository) Delete(id uint) error {
	return r.db.Delete(&model.APIKey{}, id).Error
}
