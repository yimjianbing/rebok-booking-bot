package config

import (
	"fmt"
	"net"
	"net/url"
)

const (
	defaultDBHost = "aws-1-ap-southeast-1.pooler.supabase.com"
	defaultDBPort = "5432"
	defaultDBName = "postgres"
	dbSearchPath  = "public,internal,enum"
)

func (e *Env) buildDatabaseURL() (string, error) {
	password := e.DBPassword
	if password == "" {
		return "", fmt.Errorf("DB_PASSWORD is required")
	}

	projectRef := e.ProjectRef

	user := e.DBUser
	if user == "" {
		if projectRef == "" {
			return "", fmt.Errorf("PROJECT_REF is required (used to derive the DB user postgres.<ref>), or set DB_USER explicitly")
		}
		user = "postgres." + projectRef
	}

	host := orDefault(e.DBHost, defaultDBHost)
	port := orDefault(e.DBPort, defaultDBPort)
	dbname := orDefault(e.DBName, defaultDBName)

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
