package logs

type LogsManager interface {
	// Simple log recording methods
	RecordLogDebug(msg string, keyAndValues ...any) error
	RecordLogInfo(msg string, keyAndValues ...any) error
	RecordLogWarn(msg string, keyAndValues ...any) error
	RecordLogError(msg string, err error, keyAndValues ...any) error

	// Lifecycle
	Close() error
}
