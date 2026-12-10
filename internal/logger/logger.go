package logger

import (
	"context"
	"sync"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

type ctxKey struct{}

var (
	defaultLogger = zap.NewNop().Sugar()
	once          sync.Once
)

func Init(isDev bool, level string) error {
	var initErr error

	once.Do(func() {
		var cfg zap.Config
		if isDev {
			cfg = zap.NewDevelopmentConfig()
			cfg.EncoderConfig.EncodeLevel = zapcore.CapitalColorLevelEncoder
		} else {
			cfg = zap.NewProductionConfig()
		}

		if level != "" {
			parsedLevel, err := zapcore.ParseLevel(level)
			if err != nil {
				initErr = err
				return
			}
			cfg.Level = zap.NewAtomicLevelAt(parsedLevel)
		}

		l, err := cfg.Build()

		if err != nil {
			initErr = err
			return
		}
		defaultLogger = l.Sugar()
	})
	return initErr
}

func Sync() {
	_ = defaultLogger.Sync()
}

func L() *zap.SugaredLogger {
	return defaultLogger
}

func WithContext(ctx context.Context, l *zap.SugaredLogger) context.Context {
	return context.WithValue(ctx, ctxKey{}, l)
}

func FromContext(ctx context.Context) *zap.SugaredLogger {
	if l, ok := ctx.Value(ctxKey{}).(*zap.SugaredLogger); ok {
		return l
	}
	return defaultLogger
}

func Debug(args ...any)                   { defaultLogger.Debug(args...) }
func Debugf(template string, args ...any) { defaultLogger.Debugf(template, args...) }
func Info(args ...any)                    { defaultLogger.Info(args...) }
func Infof(template string, args ...any)  { defaultLogger.Infof(template, args...) }
func Warn(args ...any)                    { defaultLogger.Warn(args...) }
func Warnf(template string, args ...any)  { defaultLogger.Warnf(template, args...) }
func Error(args ...any)                   { defaultLogger.Error(args...) }
func Errorf(template string, args ...any) { defaultLogger.Errorf(template, args...) }
