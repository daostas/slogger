package slogger

import (
	"fmt"
	"os"
	"path/filepath"
)

func (l Logger) getFilePathByLogLevel(level logLevel) string {
	switch level {
	case INFO:
		return l.Config.InfoFile
	case ERROR:
		return l.Config.ErrorFile
	case FATAL:
		return l.Config.FatalFile
	}
	return ""
}

// logInFile Логирует данные из args, используя: level - уровень логирование, prefix - префикс, установленный в логере
func (l Logger) logInFile(level logLevel, prefix string, args ...interface{}) {

	dir := l.Config.Directory
	fileName := l.getFilePathByLogLevel(level)
	path := filepath.Join(dir, fileName)

	_ = os.MkdirAll(dir, 0755)

	f, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		fmt.Println("log error:", err)
		return
	}
	defer f.Close()

	msg := getLogString(level, prefix, args...)

	_, _ = f.WriteString(msg + "\n")

	if l.Config.WriteInGeneralFile {
		logInGeneral(dir, l.Config.GeneralFile, msg)
	}
	if l.Config.WriteInConsoleWhenLogInFile {
		fmt.Println(msg)
	}
}

func logInGeneral(dir, fileName, msg string) {
	path := filepath.Join(dir, fileName)

	_ = os.MkdirAll(dir, 0755)

	f, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		fmt.Println("log error:", err)
		return
	}
	defer f.Close()
	_, _ = f.WriteString(msg + "\n")
}

// InfoFl Логирование данных на уровне [INFO]
func (l *Logger) InfoFl(args ...interface{}) {
	l.logInFile(INFO, l.Prefix, args...)
}

// ErrorFl Логирование данных на уровне [ERROR]
func (l *Logger) ErrorFl(args ...interface{}) {
	l.logInFile(ERROR, l.Prefix, args...)
}

// FatalFl Логирование данных на уровне [FATAL], c завершением работы приложения
func (l *Logger) FatalFl(args ...interface{}) {
	l.logInFile(FATAL, l.Prefix, args...)
	os.Exit(1)
}
