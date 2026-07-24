package repository

import (
	"github.com/peon-union/media-kernel/internal/model"
	"gorm.io/gorm"
)

// MediaFileRepository 媒体文件仓储。
type MediaFileRepository struct {
	db *gorm.DB
}

// NewMediaFileRepository 创建 MediaFileRepository。
func NewMediaFileRepository(db *gorm.DB) *MediaFileRepository {
	return &MediaFileRepository{db: db}
}

// Create 创建媒体文件记录。
func (r *MediaFileRepository) Create(mf *model.MediaFile) error {
	return r.db.Create(mf).Error
}

// FindByID 根据 ID（UUID）查找媒体文件。
func (r *MediaFileRepository) FindByID(id string) (*model.MediaFile, error) {
	var mf model.MediaFile
	err := r.db.Where("id = ?", id).First(&mf).Error
	if err != nil {
		return nil, err
	}
	return &mf, nil
}

// FindByPluginChannel 根据插件渠道查找媒体文件。
func (r *MediaFileRepository) FindByPluginChannel(channel string, page, pageSize int) ([]model.MediaFile, int64, error) {
	var files []model.MediaFile
	var total int64

	query := r.db.Model(&model.MediaFile{}).Where("plugin_channel = ?", channel)

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	offset := (page - 1) * pageSize
	err := query.Order("created_at desc").Offset(offset).Limit(pageSize).Find(&files).Error
	return files, total, err
}

// Delete 根据 ID 删除媒体文件记录。
func (r *MediaFileRepository) Delete(id string) error {
	return r.db.Delete(&model.MediaFile{}, "id = ?", id).Error
}

// Count 统计总数（可选按渠道过滤）。
func (r *MediaFileRepository) Count(channel string) (int64, error) {
	var count int64
	query := r.db.Model(&model.MediaFile{})
	if channel != "" {
		query = query.Where("plugin_channel = ?", channel)
	}
	err := query.Count(&count).Error
	return count, err
}
