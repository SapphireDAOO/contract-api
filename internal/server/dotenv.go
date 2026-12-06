package server

import (
	"fmt"
	"os"

	"github.com/joho/godotenv"
)

const apiEnvFile = ".env.api"

func loadEnv() error {
	if _, ok := os.LookupEnv("PRODUCTION"); ok {
		return nil
	}
	if err := godotenv.Load(); err != nil {
		return fmt.Errorf("%w: %w", ErrLoadEnv, err)
	}
	if _, err := os.Stat(apiEnvFile); err != nil {
		return nil
	}
	if err := godotenv.Load(apiEnvFile); err != nil {
		return fmt.Errorf("%w: %w", ErrLoadEnv, err)
	}
	return nil
}
