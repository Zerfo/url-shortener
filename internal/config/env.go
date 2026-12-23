package config

import (
	"errors"
	"fmt"
	"os"
)

const (
	EnvEnvironment      = "ENVIRONMENT"
	EnvSQLDSNMaster     = "SQL_DSN_MASTER"
	EnvSQLDSNSlave      = "SQL_DSN_SLAVE"
	EnvListenerGRPCPort = "LISTENER_GRPC_PORT"
	EnvListenerHTTPPort = "LISTENER_HTTP_PORT"
)

func AssertEnvs() (err error) {
	return errors.Join(
		assertEnvs(EnvEnvironment, "local"),

		assertEnvs(EnvSQLDSNMaster, "postgresql://admin:admin@localhost:5000/url-shortener?sslmode=disable&pool_max_conns=5&application_name=url_shortener"),
		assertEnvs(EnvSQLDSNSlave, "postgresql://admin:admin@localhost:5002/url-shortener?sslmode=disable&pool_max_conns=5&application_name=url_shortener"),

		assertEnvs(EnvListenerGRPCPort, "5001"),
		assertEnvs(EnvListenerHTTPPort, "5002"),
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
