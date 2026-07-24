package model

import "time"

// PluginRegistry 记录已加载插件的状态，用于恢复和审计。
type PluginRegistry struct {
	Name            string    `gorm:"type:varchar(255);primaryKey" json:"name"`
	Enabled         bool      `gorm:"default:true;not null" json:"enabled"`
	ManifestVersion string    `gorm:"type:varchar(32)" json:"manifest_version,omitempty"`
	LoadedAt        time.Time `json:"loaded_at,omitempty"`
	CreatedAt       time.Time `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt       time.Time `gorm:"autoUpdateTime" json:"updated_at"`
}

// TableName 显式指定表名
func (PluginRegistry) TableName() string {
	return "plugin_registries"
}
