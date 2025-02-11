package registry

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/shopxr-lib/hera-product-configurator-server/lib/httputil"
	"gorm.io/gorm"
	ggormLogger "gorm.io/gorm/logger"
)

type GormLogger struct {
	slowThreshold time.Duration
	debug         bool
	logger        *slog.Logger
}

type GormLoggerOption func(*GormLogger)

func WithSlowThreshold(d time.Duration) GormLoggerOption {
	return func(g *GormLogger) {
		g.slowThreshold = d
	}
}

func WithDebug() GormLoggerOption {
	return func(g *GormLogger) {
		g.debug = true
	}
}

func WithLogger(logger *slog.Logger) GormLoggerOption {
	return func(g *GormLogger) {
		g.logger = logger
	}
}

func NewGormLogger(opts ...GormLoggerOption) GormLogger {
	g := GormLogger{}

	for _, opt := range opts {
		opt(&g)
	}

	return g
}

func (g GormLogger) LogMode(level ggormLogger.LogLevel) ggormLogger.Interface {
	return g
}

func (g GormLogger) Info(ctx context.Context, s string, i ...interface{}) {
	g.getLogger(ctx).Info(s, i...)
}

func (g GormLogger) Warn(ctx context.Context, s string, i ...interface{}) {
	g.getLogger(ctx).Warn(s, i...)
}

func (g GormLogger) Error(ctx context.Context, s string, i ...interface{}) {
	g.getLogger(ctx).Error(s, i...)
}

func (g GormLogger) Trace(ctx context.Context, begin time.Time, fc func() (sql string, rowsAffected int64), err error) {
	elapsed := time.Since(begin)
	sql, rows := fc()

	logAttrs := []slog.Attr{
		slog.String("sql", sql),
		slog.Int64("elapsed", elapsed.Milliseconds()),
		slog.Int64("rows", rows),
	}

	logger := g.getLogger(ctx)

	if err != nil && !(errors.Is(err, gorm.ErrRecordNotFound)) {
		logAttrs = append(logAttrs, slog.String("error", err.Error()))
		logger.LogAttrs(ctx, slog.LevelError, "trace error", logAttrs...)
		return
	}

	if elapsed > g.slowThreshold {
		logger.LogAttrs(ctx, slog.LevelWarn, fmt.Sprintf("Slow SQL (>%d ms)", g.slowThreshold.Milliseconds()), logAttrs...)
		return
	}

	if g.debug {
		logger.LogAttrs(ctx, slog.LevelInfo, "Execute SQL", logAttrs...)
		return
	}
}

func (g GormLogger) getLogger(ctx context.Context) *slog.Logger {
	requestLogger := httputil.LoggerFromContext(ctx)
	if requestLogger != nil {
		return requestLogger
	}

	return g.logger
}
