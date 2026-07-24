package model

import "time"

// MediaFile 记录所有经系统入库的媒体文件元信息。
// source_type 和 source_ref 由系统自动填充，插件不感知。
type MediaFile struct {
	ID            string `gorm:"type:varchar(36);primaryKey" json:"id"` // UUID
	Filename      string `gorm:"type:varchar(512);not null" json:"filename"`
	MIMEType      string `gorm:"type:varchar(128);not null" json:"mime_type"`
	Size          int64  `gorm:"not null" json:"size"`
	PluginChannel string `gorm:"type:varchar(128);index;not null" json:"plugin_channel"`

	// 以下字段由系统自动填充，插件不感知
	SourceType  string `gorm:"type:varchar(16);index;not null" json:"source_type"` // "local" 或 "s3"
	SourceRef   string `gorm:"type:varchar(1024);not null" json:"source_ref"`      // 本地路径或 S3 Key
	StoragePath string `gorm:"type:varchar(1024)" json:"storage_path,omitempty"`   // 本地路径（仅 SourceType="local"）

	Metadata  string    `gorm:"type:text" json:"metadata,omitempty"` // JSON 字符串
	CreatedAt time.Time `gorm:"autoCreateTime" json:"created_at"`
}

// TableName 显式指定表名
func (MediaFile) TableName() string {
	return "media_files"
}
