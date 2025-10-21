package slogger

type Logger struct {
	Prefix string
	Config Config
}

type Config struct {
	Directory                   string
	InfoFile                    string
	ErrorFile                   string
	FatalFile                   string
	WriteInGeneralFile          bool
	GeneralFile                 string
	WriteInConsoleWhenLogInFile bool
}

var defaultConfig = Config{
	Directory:                   "logs",
	InfoFile:                    "info.log",
	ErrorFile:                   "error.log",
	FatalFile:                   "fatal.log",
	WriteInGeneralFile:          true,
	GeneralFile:                 "logs.log",
	WriteInConsoleWhenLogInFile: true,
}

// NewLogger Инициализация логгера
func NewLogger(prefix string, config ...Config) Logger {
	cfg := defaultConfig
	if len(config) > 0 {
		cfg = config[0]
	}

	return Logger{
		Prefix: prefix + ":",
		Config: cfg,
	}
}

// AddToPrefix Добавляет новый префикс к существующему
func (l *Logger) AddToPrefix(prefix string) {
	l.Prefix = l.Prefix[:len(l.Prefix)-1] + " " + prefix + ":"
}
