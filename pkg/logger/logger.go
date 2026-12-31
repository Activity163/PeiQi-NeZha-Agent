package logger

import (
	"fmt"
	"sync"
	"sync/atomic"
	"time"

	"github.com/nezhahq/service"
)

var (
	defaultLogger = NewServiceLogger(true, service.ConsoleLogger)

	loggerOnce sync.Once
)

type ServiceLogger struct {
	enabled atomic.Bool
	logger  service.Logger
}

func InitDefaultLogger(enabled bool, logger service.Logger) {
	loggerOnce.Do(func() {
		defaultLogger.enabled.Store(enabled)
		defaultLogger.logger = logger
	})
}

func SetEnable(enable bool) {
	defaultLogger.SetEnable(enable)
}

func Println(v ...interface{}) {
	defaultLogger.Println(v...)
}

func Printf(format string, v ...interface{}) {
	defaultLogger.Printf(format, v...)
}

func Error(v ...interface{}) error {
	return defaultLogger.Error(v...)
}

func Errorf(format string, v ...interface{}) error {
	return defaultLogger.Errorf(format, v...)
}

func NewServiceLogger(enable bool, logger service.Logger) *ServiceLogger {
	serviceLogger := &ServiceLogger{logger: logger}
	serviceLogger.enabled.Store(enable)
	return serviceLogger
}

func (s *ServiceLogger) SetEnable(enable bool) {
	s.enabled.Store(enable)
}

func (s *ServiceLogger) Println(v ...interface{}) {
	if s.enabled.Load() {
		s.logger.Infof("NEZHA@%s>> %v", time.Now().Format(time.DateTime), fmt.Sprint(v...))
	}
}

func (s *ServiceLogger) Printf(format string, v ...interface{}) {
	if s.enabled.Load() {
		s.logger.Infof("NEZHA@%s>> "+format, append([]interface{}{time.Now().Format(time.DateTime)}, v...)...)
	}
}

// Error is always emitted, even when debug logging is disabled, so failures
// reported by the agent are never silently dropped.
func (s *ServiceLogger) Error(v ...interface{}) error {
	return s.logger.Errorf("NEZHA@%s>> %v", time.Now().Format(time.DateTime), fmt.Sprint(v...))
}

// Errorf is always emitted, even when debug logging is disabled.
func (s *ServiceLogger) Errorf(format string, v ...interface{}) error {
	return s.logger.Errorf("NEZHA@%s>> "+format, append([]interface{}{time.Now().Format(time.DateTime)}, v...)...)
}
