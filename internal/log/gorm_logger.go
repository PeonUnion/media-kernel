package log

import (
	"context"
	"time"

	"gorm.io/gorm/logger"
	"gorm.io/gorm/utils"
)

// gormLogger 实现 gorm.io/gorm/logger.Interface，将 GORM SQL 日志重定向至系统日志门面。
type gormLogger struct {
	base          Logger
	slowThreshold time.Duration
}

// NewGORMLogger 创建 GORM 日志适配器。
// 日志级别映射：Slow -> Warn，Error -> Error，Info/Warn -> Debug
func NewGORMLogger(base Logger, slowThreshold time.Duration) logger.Interface {
	return &gormLogger{
		base:          base.With(String("component", "gorm")),
		slowThreshold: slowThreshold,
	}
}

func (l *gormLogger) LogMode(level logger.LogLevel) logger.Interface {
	// GORM 的 LogMode 主要用于设置级别，但在我们的设计中由系统日志级别控制
	return l
}

func (l *gormLogger) Info(ctx context.Context, msg string, data ...interface{}) {
	l.base.WithContext(ctx).Debug(msg, Any("data", data))
}

func (l *gormLogger) Warn(ctx context.Context, msg string, data ...interface{}) {
	l.base.WithContext(ctx).Warn(msg, Any("data", data))
}

func (l *gormLogger) Error(ctx context.Context, msg string, data ...interface{}) {
	l.base.WithContext(ctx).Error(msg, Any("data", data))
}

func (l *gormLogger) Trace(ctx context.Context, begin time.Time, fc func() (sql string, rowsAffected int64), err error) {
	elapsed := time.Since(begin)
	sql, rows := fc()

	fields := []Field{
		String("sql", sql),
		Int64("rows", rows),
		String("elapsed", elapsed.String()),
		String("file_with_line", utils.FileWithLineNum()),
	}

	switch {
	case err != nil:
		if err.Error() == "record not found" {
			l.base.WithContext(ctx).Debug("记录未找到（正常）", fields...)
		} else {
			l.base.WithContext(ctx).Error("数据库查询错误", append(fields, ErrorField(err))...)
		}
	case elapsed > l.slowThreshold && l.slowThreshold > 0:
		fields = append(fields, Bool("slow", true))
		l.base.WithContext(ctx).Warn("慢查询", fields...)
	default:
		l.base.WithContext(ctx).Debug("数据库查询", fields...)
	}
}
