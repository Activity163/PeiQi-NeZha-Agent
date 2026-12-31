package logger

import (
	"errors"
	"fmt"
	"strings"
	"sync"
	"testing"
)

type recordingTestLogger struct {
	mu            sync.Mutex
	infoCalls     int
	warningCalls  int
	errorCalls    int
	errorfCalls   int
	infoMessages  []string
	errorMessages []string
	sinkErr       error
}

func (l *recordingTestLogger) Error(v ...interface{}) error {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.errorCalls++
	return l.sinkErr
}

func (l *recordingTestLogger) Warning(v ...interface{}) error {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.warningCalls++
	return l.sinkErr
}

func (l *recordingTestLogger) Info(v ...interface{}) error {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.infoCalls++
	return l.sinkErr
}

func (l *recordingTestLogger) Errorf(format string, a ...interface{}) error {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.errorfCalls++
	l.errorMessages = append(l.errorMessages, fmt.Sprintf(format, a...))
	return l.sinkErr
}

func (l *recordingTestLogger) Warningf(format string, a ...interface{}) error {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.warningCalls++
	return l.sinkErr
}

func (l *recordingTestLogger) Infof(format string, a ...interface{}) error {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.infoCalls++
	l.infoMessages = append(l.infoMessages, fmt.Sprintf(format, a...))
	return l.sinkErr
}

func (l *recordingTestLogger) snapshot() (infoCalls, errorfCalls, errorCalls int, infoMessages, errorMessages []string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.infoCalls, l.errorfCalls, l.errorCalls, append([]string(nil), l.infoMessages...), append([]string(nil), l.errorMessages...)
}

func TestServiceLoggerWithDebugOffSuppressesInfo(t *testing.T) {
	mock := &recordingTestLogger{}
	log := NewServiceLogger(false, mock)

	log.Println("debug line")
	log.Printf("debug value %d", 7)

	infoCalls, errorfCalls, errorCalls, _, _ := mock.snapshot()
	if infoCalls != 0 {
		t.Fatalf("info calls = %d, want 0 while debug is off", infoCalls)
	}
	if errorfCalls != 0 || errorCalls != 0 {
		t.Fatalf("error calls = %d/%d, want 0", errorCalls, errorfCalls)
	}
}

func TestServiceLoggerWithDebugOffAlwaysEmitsErrors(t *testing.T) {
	sinkErr := errors.New("mock logger sink failure")
	mock := &recordingTestLogger{sinkErr: sinkErr}
	log := NewServiceLogger(false, mock)

	errFromError := log.Error("disk exploded")
	errFromErrorf := log.Errorf("retry %d %s", 3, "times")

	infoCalls, errorfCalls, errorCalls, _, messages := mock.snapshot()
	if infoCalls != 0 {
		t.Fatalf("info calls = %d, want 0 while debug is off", infoCalls)
	}
	if errorfCalls != 2 || errorCalls != 0 {
		t.Fatalf("underlying Errorf calls = %d, Error calls = %d; want 2 and 0", errorfCalls, errorCalls)
	}
	if !errors.Is(errFromError, sinkErr) {
		t.Fatalf("Error() returned %v, want underlying %v", errFromError, sinkErr)
	}
	if !errors.Is(errFromErrorf, sinkErr) {
		t.Fatalf("Errorf() returned %v, want underlying %v", errFromErrorf, sinkErr)
	}
	if len(messages) != 2 {
		t.Fatalf("recorded error messages = %d, want 2", len(messages))
	}
	if !strings.Contains(messages[0], "disk exploded") || !strings.HasPrefix(messages[0], "NEZHA@") {
		t.Fatalf("Error message = %q, want NEZHA prefix and payload", messages[0])
	}
	if !strings.Contains(messages[1], "retry 3 times") || !strings.HasPrefix(messages[1], "NEZHA@") {
		t.Fatalf("Errorf message = %q, want NEZHA prefix and formatted payload", messages[1])
	}
}

func TestServiceLoggerWithDebugOnEmitsInfoAgain(t *testing.T) {
	mock := &recordingTestLogger{}
	log := NewServiceLogger(true, mock)

	log.Printf("verbose %s", "enabled")

	infoCalls, _, _, infoMessages, _ := mock.snapshot()
	if infoCalls != 1 || len(infoMessages) != 1 || !strings.Contains(infoMessages[0], "verbose enabled") || !strings.HasPrefix(infoMessages[0], "NEZHA@") {
		t.Fatalf("info calls = %d, messages = %q; want one enabled debug line", infoCalls, infoMessages)
	}
}
