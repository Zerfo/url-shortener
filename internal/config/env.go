package config

import (
	"errors"
	"fmt"
	"os"
)

const (
	EnvEnvironment = "ENVIRONMENT"
)

func AssertEnvs() (err error) {
	return errors.Join(
		assertEnvs(EnvEnvironment, "local"),
	)
}

func assertEnvs(key string, example string) (err error) {
	value := os.Getenv(key)

	if value == "" || value == "<no value>" {
		err = fmt.Errorf("missing environment variable: %s (e.g. %s)", key, example)
		return err
	}

	return nil
}
