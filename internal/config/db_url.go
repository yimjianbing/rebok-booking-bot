package config

import (
	"fmt"
	"net"
	"net/url"
	"os"
)

const (
	defaultDBHost = "aws-1-ap-southeast-1.pooler.supabase.com"
	defaultDBPort = "5432"
	defaultDBName = "postgres"
	dbSearchPath  = "public,internal,enum"
)

func buildDatabaseURL() (string, error) {
	password := os.Getenv("DB_PASSWORD")
	if password == "" {
		return "", fmt.Errorf("DB_PASSWORD is required")
	}

	projectRef := os.Getenv("PROJECT_REF")

	user := os.Getenv("DB_USER")
	if user == "" {
		if projectRef == "" {
			return "", fmt.Errorf("PROJECT_REF is required (used to derive the DB user postgres.<ref>), or set DB_USER explicitly")
		}
		user = "postgres." + projectRef
	}

	host := orDefault(os.Getenv("DB_HOST"), defaultDBHost)
	port := orDefault(os.Getenv("DB_PORT"), defaultDBPort)
	dbname := orDefault(os.Getenv("DB_NAME"), defaultDBName)

	u := url.URL{
		Scheme:   "postgres",
		User:     url.UserPassword(user, password),
		Host:     net.JoinHostPort(host, port),
		Path:     "/" + dbname,
		RawQuery: "sslmode=require&search_path=" + url.QueryEscape(dbSearchPath),
	}
	return u.String(), nil
}


func orDefault(v, def string) string {
	if v == "" {
		return def
	}
	return v
}
