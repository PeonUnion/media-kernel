package model

import "time"

// SystemSetting 系统级键值配置，存储在数据库中。
// 用于 JWT Secret 等无需用户手动配置的敏感项。
type SystemSetting struct {
	Key       string    `gorm:"type:varchar(128);primaryKey" json:"key"`
	Value     string    `gorm:"type:text;not null" json:"-"`
	CreatedAt time.Time `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt time.Time `gorm:"autoUpdateTime" json:"updated_at"`
}

// TableName 显式指定表名
func (SystemSetting) TableName() string {
	return "system_settings"
}
