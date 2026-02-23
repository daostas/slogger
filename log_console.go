package slogger

import (
	"fmt"
	"os"
)

// log Логирует данные из args, используя: level - уровень логирование, prefix - префикс, установленный в логере
func (Logger) log(level logLevel, prefix string, args ...interface{}) {
	fmt.Println(getLogString(level, prefix, args...))
}

// Info Логирование данных на уровне [INFO]
func (l *Logger) Info(args ...interface{}) {
	l.log(INFO, l.Prefix, args...)
}

// Err Логирование данных на уровне [ERROR]
func (l *Logger) Err(args ...interface{}) {
	l.log(ERROR, l.Prefix, args...)
}

// Fatal Логирование данных на уровне [FATAL], c завершением работы приложения
func (l *Logger) Fatal(args ...interface{}) {
	l.log(FATAL, l.Prefix, args...)
	os.Exit(1)
}

// Line Выводит линию в консоли
func (l *Logger) Line() {
	fmt.Println("------------------------------------------------------------------------------------------------------")
}
