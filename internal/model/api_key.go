package model

import "time"

// APIKey 存储 API Key 的 SHA-256 哈希值。
type APIKey struct {
	ID          uint      `gorm:"primaryKey;autoIncrement" json:"id"`
	KeyHash     string    `gorm:"type:varchar(64);uniqueIndex;not null" json:"-"`
	Description string    `gorm:"type:varchar(255)" json:"description,omitempty"`
	UserID      uint      `gorm:"index;not null" json:"user_id"`
	LastUsedAt  time.Time `json:"last_used_at,omitempty"`
	CreatedAt   time.Time `gorm:"autoCreateTime" json:"created_at"`
}

// TableName 显式指定表名
func (APIKey) TableName() string {
	return "api_keys"
}
