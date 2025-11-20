// internal/app/logging.go
package app

import (
	"os"
	"time"

	"github.com/natefinch/lumberjack/v3"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

// InitLogging configures the global Zap logger.
func InitLogging(level string) {
	if level == "" {
		level = "INFO"
	}
	logLevel, err := zapcore.ParseLevel(level)
	if err != nil {
		logLevel = zapcore.InfoLevel
	}

	// Create a console encoder
	consoleEncoderCfg := zap.NewProductionEncoderConfig()
	consoleEncoderCfg.TimeKey = "timestamp"
	consoleEncoderCfg.EncodeTime = zapcore.ISO8601TimeEncoder
	consoleEncoder := zapcore.NewConsoleEncoder(consoleEncoderCfg)
	consoleOut := zapcore.AddSync(os.Stdout)

	// Create a file encoder with Lumberjack for rotation
	_ = os.Mkdir("logs", 0755) // Ensure logs directory exists
	roller, err := lumberjack.NewRoller("logs/app.log",
		5*1024*1024, // maxSize is in bytes (5 MB) for NewRoller
		&lumberjack.Options{
			MaxBackups: 3,
			MaxAge:     28 * time.Hour * 24, // MaxAge is a time.Duration
			Compress:   true,
		},
	)
	if err != nil {
		// Handle error (e.g., log it and exit, or fall back to console only)
		zap.L().Fatal("Failed to create lumberjack roller", zap.Error(err))
	}
	fileWriter := zapcore.AddSync(roller)

	// Create a core that writes to both console and file
	core := zapcore.NewTee(
		zapcore.NewCore(consoleEncoder, consoleOut, logLevel),
		zapcore.NewCore(consoleEncoder, fileWriter, logLevel),
	)

	// Build the logger and replace the global logger
	logger := zap.New(core, zap.AddCaller(), zap.AddStacktrace(zapcore.ErrorLevel))
	zap.ReplaceGlobals(logger)
}
