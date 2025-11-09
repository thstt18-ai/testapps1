package logger

import (
	"os"
	"time"

	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
)

func Init(level string) zerolog.Logger {
	zerolog.TimeFieldFormat = time.RFC3339Nano
	
	logLevel := zerolog.InfoLevel
	switch level {
	case "debug":
		logLevel = zerolog.DebugLevel
	case "info":
		logLevel = zerolog.InfoLevel
	case "warn":
		logLevel = zerolog.WarnLevel
	case "error":
		logLevel = zerolog.ErrorLevel
	}
	
	zerolog.SetGlobalLevel(logLevel)
	
	logger := zerolog.New(os.Stdout).With().
		Timestamp().
		Caller().
		Logger()
	
	log.Logger = logger
	
	return logger
}
