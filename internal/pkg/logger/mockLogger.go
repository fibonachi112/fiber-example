package logger

import "fmt"

type MockLogger struct {
	InfoLogs  []string // логи
	ErrorLogs []string
}

func (m *MockLogger) Info(msg string, args ...any) {
	m.InfoLogs = append(m.InfoLogs, msg)
	fmt.Println(msg)
}

func (m *MockLogger) Error(msg string, err error, args ...any) {
	m.ErrorLogs = append(m.ErrorLogs, fmt.Sprintf("msg: %s, err: %s", msg, err.Error()))
	fmt.Println(err)
}

func NewMockLogger() *MockLogger {
	return &MockLogger{}
}
