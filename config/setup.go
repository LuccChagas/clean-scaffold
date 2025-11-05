package config

import (
	"errors"
	"log"
	"os"

	"github.com/LuccChagas/clean-scaffold/validation"
	"github.com/joho/godotenv"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

type BaseConfig struct {
	log  *zap.Logger
	test string
}

// Global zap logger instance
var Logger *zap.Logger

// InitLogger initializes the zap logger based on environment
func InitLogger(environment string) (*zap.Logger, error) {
	var config zap.Config

	if environment == "prod" {
		// Production configuration - JSON format, info level
		config = zap.Config{
			Level:            zap.NewAtomicLevelAt(zapcore.InfoLevel),
			Encoding:         "json",
			OutputPaths:      []string{"stdout"},
			ErrorOutputPaths: []string{"stderr"},
			EncoderConfig: zapcore.EncoderConfig{
				TimeKey:        "timestamp",
				LevelKey:       "level",
				NameKey:        "logger",
				CallerKey:      "caller",
				MessageKey:     "msg",
				StacktraceKey:  "stacktrace",
				LineEnding:     zapcore.DefaultLineEnding,
				EncodeLevel:    zapcore.LowercaseLevelEncoder,
				EncodeTime:     zapcore.ISO8601TimeEncoder,
				EncodeDuration: zapcore.SecondsDurationEncoder,
				EncodeCaller:   zapcore.ShortCallerEncoder,
			},
		}
	} else {
		// Development configuration - console format, debug level
		config = zap.Config{
			Level:            zap.NewAtomicLevelAt(zapcore.DebugLevel),
			Encoding:         "console",
			OutputPaths:      []string{"stdout"},
			ErrorOutputPaths: []string{"stderr"},
			EncoderConfig: zapcore.EncoderConfig{
				TimeKey:        "T",
				LevelKey:       "L",
				NameKey:        "N",
				CallerKey:      "C",
				MessageKey:     "M",
				StacktraceKey:  "S",
				LineEnding:     zapcore.DefaultLineEnding,
				EncodeLevel:    zapcore.CapitalColorLevelEncoder,
				EncodeTime:     zapcore.ISO8601TimeEncoder,
				EncodeDuration: zapcore.StringDurationEncoder,
				EncodeCaller:   zapcore.ShortCallerEncoder,
			},
		}
	}

	logger, err := config.Build()
	if err != nil {
		return nil, err
	}

	// Set as global logger
	Logger = logger

	return logger, nil
}

const (
	LOCAL = "/.env"
	PROD  = "/.env.prod"
)

type EnvTypes struct {
	Environment string `json:"local" validate:"required,oneof=local prod"`
}

func SetupEnv() (string, error) {
	env := EnvTypes{
		Environment: os.Args[1],
	}

	err := validation.Validate(env)
	if err != nil {
		err = errors.New("wrong environment") // tratar melhor resposta
		return "Invalid: ", err
	}

	curDir, err := os.Getwd()
	if err != nil {
		log.Println(err)
	}

	switch env.Environment {
	case "local":
		if err := godotenv.Load(curDir + LOCAL); err != nil {
			log.Fatalln("can't load env file from current directory: " + curDir)
		}

	case "prod":
		if err := godotenv.Load(curDir + PROD); err != nil {
			log.Fatalln("can't load env file from current directory: " + curDir)
		}

	default:
		err = errors.New("wrong environment") // tratar melhor resposta
		return "Invalid: ", err
	}

	return env.Environment, nil
}
