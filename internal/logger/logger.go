package logger

import "go.uber.org/zap"

// Log is the global logger used throughout the app.
var Log *zap.Logger

// Init creates a production Zap logger.
// Production logger outputs JSON — perfect for log aggregation tools.
func Init() error {
	var err error
	Log, err = zap.NewProduction()
	return err
}

// Sync flushes any buffered log entries — call this on shutdown.
func Sync() {
	if Log != nil {
		_ = Log.Sync()
	}
}
