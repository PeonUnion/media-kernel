package log

import (
	"context"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

// zapLogger 是 Logger 接口基于 zap 的实现。
type zapLogger struct {
	logger *zap.Logger
	sugar  *zap.SugaredLogger
	level  zap.AtomicLevel
}

// NewZapLogger 基于 zap 创建 Logger 实例。
// 强制使用 JSON 编码（符合架构契约 v2.5 规范），忽略传入的 encoding 参数。
func NewZapLogger(level string, encoding string, outputPaths []string) (Logger, error) {
	zapLevel, err := zapcore.ParseLevel(level)
	if err != nil {
		zapLevel = zapcore.InfoLevel
	}

	atomicLevel := zap.NewAtomicLevelAt(zapLevel)

	cfg := zap.Config{
		Level:            atomicLevel,
		Encoding:         "json", // 强制 JSON 格式
		OutputPaths:      outputPaths,
		ErrorOutputPaths: []string{"stderr"},
		EncoderConfig: zapcore.EncoderConfig{
			TimeKey:        "timestamp",
			LevelKey:       "level",
			NameKey:        "logger",
			CallerKey:      "caller",
			FunctionKey:    zapcore.OmitKey,
			MessageKey:     "message",
			StacktraceKey:  "stacktrace",
			LineEnding:     zapcore.DefaultLineEnding,
			EncodeLevel:    zapcore.CapitalLevelEncoder,
			EncodeTime:     zapcore.ISO8601TimeEncoder,
			EncodeDuration: zapcore.SecondsDurationEncoder,
			EncodeCaller:   zapcore.ShortCallerEncoder,
		},
	}

	z, err := cfg.Build(zap.AddCallerSkip(1))
	if err != nil {
		return nil, err
	}

	return &zapLogger{
		logger: z,
		sugar:  z.Sugar(),
		level:  atomicLevel,
	}, nil
}

// toZapFields 将自定义 Field 转换为 zap.Field 切片。
func toZapFields(fields []Field) []zap.Field {
	zapFields := make([]zap.Field, 0, len(fields))
	for _, f := range fields {
		zapFields = append(zapFields, zap.Any(f.Key, f.Value))
	}
	return zapFields
}

func (l *zapLogger) Debug(msg string, fields ...Field) {
	l.logger.Debug(msg, toZapFields(fields)...)
}

func (l *zapLogger) Info(msg string, fields ...Field) {
	l.logger.Info(msg, toZapFields(fields)...)
}

func (l *zapLogger) Warn(msg string, fields ...Field) {
	l.logger.Warn(msg, toZapFields(fields)...)
}

func (l *zapLogger) Error(msg string, fields ...Field) {
	l.logger.Error(msg, toZapFields(fields)...)
}

func (l *zapLogger) With(fields ...Field) Logger {
	return &zapLogger{
		logger: l.logger.With(toZapFields(fields)...),
		sugar:  l.sugar.With(toZapFieldInterfaces(fields)...),
		level:  l.level,
	}
}

// toZapFieldInterfaces 将自定义 Field 转换为 []interface{} 用于 SugaredLogger。
func toZapFieldInterfaces(fields []Field) []interface{} {
	result := make([]interface{}, 0, len(fields)*2)
	for _, f := range fields {
		result = append(result, f.Key, f.Value)
	}
	return result
}

func (l *zapLogger) WithContext(ctx context.Context) Logger {
	// 从 context 中提取 trace_id 等
	var fields []Field
	if traceID, ok := ctx.Value("trace_id").(string); ok {
		fields = append(fields, String("trace_id", traceID))
	}
	if len(fields) > 0 {
		return l.With(fields...)
	}
	return l
}

// Sync 刷新缓冲区的日志，确保在进程退出前调用。
func (l *zapLogger) Sync() error {
	return l.logger.Sync()
}
