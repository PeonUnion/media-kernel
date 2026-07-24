package log

import "context"

// Logger 是系统统一的日志抽象接口。
// 所有插件必须通过此接口记录日志，严禁直接打印至 stdout。
type Logger interface {
	// Debug 记录调试级别日志。
	Debug(msg string, fields ...Field)
	// Info 记录信息级别日志。
	Info(msg string, fields ...Field)
	// Warn 记录警告级别日志。
	Warn(msg string, fields ...Field)
	// Error 记录错误级别日志。
	Error(msg string, fields ...Field)

	// With 返回一个添加了指定字段的子 Logger。
	With(fields ...Field) Logger
	// WithContext 返回一个携带上下文信息的子 Logger。
	WithContext(ctx context.Context) Logger
}

// Field 表示一个结构化日志字段。
type Field struct {
	Key   string
	Value interface{}
}

// Any 创建一个任意类型的日志字段。
func Any(key string, value interface{}) Field {
	return Field{Key: key, Value: value}
}

// String 创建一个字符串类型的日志字段。
func String(key, value string) Field {
	return Field{Key: key, Value: value}
}

// Int 创建一个整数类型的日志字段。
func Int(key string, value int) Field {
	return Field{Key: key, Value: value}
}

// Int64 创建一个 int64 类型的日志字段。
func Int64(key string, value int64) Field {
	return Field{Key: key, Value: value}
}

// Uint 创建一个 uint 类型的日志字段。
func Uint(key string, value uint) Field {
	return Field{Key: key, Value: value}
}

// Bool 创建一个布尔类型的日志字段。
func Bool(key string, value bool) Field {
	return Field{Key: key, Value: value}
}

// ErrorField 创建一个错误类型的日志字段（避免与接口名冲突）。
func ErrorField(err error) Field {
	return Field{Key: "error", Value: err}
}
