package logger

import (
	"io"
	"os"
	"path/filepath"
	"time"

	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
)

// InitLogger pakai zerolog configuration
func InitLogger() {
	zerolog.SetGlobalLevel(zerolog.InfoLevel)
	env := os.Getenv("APP_ENV")
	logOutput := os.Getenv("LOG_OUTPUT")
	var writers []io.Writer
	if logOutput == "file" {
		logDir := "/app/logs"
		if err := os.MkdirAll(logDir, 0755); err != nil {
			log.Fatal().Err(err).Msg("Failed to create log directory")
		}
		logFile, err := os.OpenFile(
			filepath.Join(logDir, "app.log"),
			os.O_CREATE|os.O_WRONLY|os.O_APPEND,
			0644,
		)
		if err != nil {
			log.Fatal().Err(err).Msg("Failed to open log file")
		}
		writers = append(writers, logFile)
	}

	if env == "production" {
		if len(writers) == 0 {
			writers = append(writers, os.Stdout)
		}
		log.Logger = zerolog.New(zerolog.MultiLevelWriter(writers...)).With().
			Timestamp().
			Str("service", "simpleapi").
			Str("version", "1.0.0").
			Str("environment", env).
			Str("host", getHostname()).
			Caller().
			Logger()
	} else {
		consoleWriter := zerolog.ConsoleWriter{
			Out:        os.Stdout,
			TimeFormat: time.RFC3339,
			NoColor:    false,
		}
		if len(writers) == 0 {
			log.Logger = log.Output(consoleWriter).With().
				Timestamp().
				Caller().
				Logger()
		} else {
			writers = append(writers, consoleWriter)
			log.Logger = zerolog.New(zerolog.MultiLevelWriter(writers...)).With().
				Timestamp().
				Str("service", "simpleapi").
				Caller().
				Logger()
		}
	}
}

func getHostname() string {
	hostname, err := os.Hostname()
	if err != nil {
		return "unknown"
	}
	return hostname
}

func GetLogger() *zerolog.Logger {
	return &log.Logger
}

const (
	DebugLevel = "debug"
	InfoLevel  = "info"
	WarnLevel  = "warn"
	ErrorLevel = "error"
	FatalLevel = "fatal"
)
