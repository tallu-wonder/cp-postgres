// Package postgresql provides a PostgreSQL client for managing database resources.
package postgresql

import (
	"context"
	"database/sql"
	"fmt"
	"strings"

	"github.com/lib/pq"
	"github.com/pkg/errors"
)

// Client provides methods for managing PostgreSQL resources.
type Client struct {
	db     *sql.DB
	config *Config
}

// Config holds the PostgreSQL connection configuration.
type Config struct {
	Host            string
	Port            int
	User            string
	Password        string
	Database        string
	SSLMode         string
	ConnectTimeout  int
	ApplicationName string
}

// NewClient creates a new PostgreSQL client.
func NewClient(config *Config) (*Client, error) {
	if config.Port == 0 {
		config.Port = 5432
	}
	if config.SSLMode == "" {
		config.SSLMode = "require"
	}
	if config.ApplicationName == "" {
		config.ApplicationName = "provider-postgresql"
	}
	if config.Database == "" {
		config.Database = "postgres"
	}

	connStr := fmt.Sprintf(
		"host=%s port=%d user=%s password=%s dbname=%s sslmode=%s application_name=%s",
		config.Host,
		config.Port,
		config.User,
		config.Password,
		config.Database,
		config.SSLMode,
		config.ApplicationName,
	)

	if config.ConnectTimeout > 0 {
		connStr += fmt.Sprintf(" connect_timeout=%d", config.ConnectTimeout)
	}

	db, err := sql.Open("postgres", connStr)
	if err != nil {
		return nil, errors.Wrap(err, "failed to open database connection")
	}

	// Set reasonable connection pool limits
	db.SetMaxOpenConns(5)
	db.SetMaxIdleConns(2)

	// Test the connection
	if err := db.Ping(); err != nil {
		db.Close()
		return nil, errors.Wrap(err, "failed to ping database")
	}

	return &Client{
		db:     db,
		config: config,
	}, nil
}

// Close closes the database connection.
func (c *Client) Close() error {
	if c.db != nil {
		return c.db.Close()
	}
	return nil
}

// DB returns the underlying database connection for advanced operations.
func (c *Client) DB() *sql.DB {
	return c.db
}

// WithDatabase returns a new client connected to a different database.
func (c *Client) WithDatabase(database string) (*Client, error) {
	newConfig := *c.config
	newConfig.Database = database
	return NewClient(&newConfig)
}

// QuoteIdentifier safely quotes an identifier to prevent SQL injection.
func QuoteIdentifier(name string) string {
	return pq.QuoteIdentifier(name)
}

// QuoteLiteral safely quotes a string literal to prevent SQL injection.
func QuoteLiteral(str string) string {
	return pq.QuoteLiteral(str)
}

// ExecContext executes a query without returning any rows.
func (c *Client) ExecContext(ctx context.Context, query string, args ...interface{}) (sql.Result, error) {
	return c.db.ExecContext(ctx, query, args...)
}

// QueryContext executes a query that returns rows.
func (c *Client) QueryContext(ctx context.Context, query string, args ...interface{}) (*sql.Rows, error) {
	return c.db.QueryContext(ctx, query, args...)
}

// QueryRowContext executes a query that returns at most one row.
func (c *Client) QueryRowContext(ctx context.Context, query string, args ...interface{}) *sql.Row {
	return c.db.QueryRowContext(ctx, query, args...)
}

// DatabaseParams holds parameters for database operations.
type DatabaseParams struct {
	Name             string
	Owner            string
	Encoding         string
	LcCollate        string
	LcCtype          string
	Tablespace       string
	Template         string
	ConnectionLimit  *int
	IsTemplate       *bool
	AllowConnections *bool
}

// DatabaseObservation holds observed state of a database.
type DatabaseObservation struct {
	OID              int64
	Size             int64
	Owner            string
	Encoding         string
	LcCollate        string
	LcCtype          string
	Tablespace       string
	ConnectionLimit  int
	IsTemplate       bool
	AllowConnections bool
	Exists           bool
}

// ObserveDatabase gets the current state of a database.
func (c *Client) ObserveDatabase(ctx context.Context, name string) (*DatabaseObservation, error) {
	query := `
		SELECT
			d.oid,
			pg_database_size(d.datname) as size,
			r.rolname as owner,
			pg_encoding_to_char(d.encoding) as encoding,
			d.datcollate,
			d.datctype,
			t.spcname as tablespace,
			d.datconnlimit,
			d.datistemplate,
			d.datallowconn
		FROM pg_database d
		JOIN pg_roles r ON d.datdba = r.oid
		JOIN pg_tablespace t ON d.dattablespace = t.oid
		WHERE d.datname = $1
	`

	obs := &DatabaseObservation{}
	err := c.db.QueryRowContext(ctx, query, name).Scan(
		&obs.OID,
		&obs.Size,
		&obs.Owner,
		&obs.Encoding,
		&obs.LcCollate,
		&obs.LcCtype,
		&obs.Tablespace,
		&obs.ConnectionLimit,
		&obs.IsTemplate,
		&obs.AllowConnections,
	)
	if err == sql.ErrNoRows {
		return &DatabaseObservation{Exists: false}, nil
	}
	if err != nil {
		return nil, errors.Wrap(err, "failed to observe database")
	}

	obs.Exists = true
	return obs, nil
}

// CreateDatabase creates a new database.
func (c *Client) CreateDatabase(ctx context.Context, params *DatabaseParams) error {
	var clauses []string

	if params.Owner != "" {
		clauses = append(clauses, fmt.Sprintf("OWNER = %s", QuoteIdentifier(params.Owner)))
	}
	if params.Template != "" {
		clauses = append(clauses, fmt.Sprintf("TEMPLATE = %s", QuoteIdentifier(params.Template)))
	}
	if params.Encoding != "" {
		clauses = append(clauses, fmt.Sprintf("ENCODING = %s", QuoteLiteral(params.Encoding)))
	}
	if params.LcCollate != "" {
		clauses = append(clauses, fmt.Sprintf("LC_COLLATE = %s", QuoteLiteral(params.LcCollate)))
	}
	if params.LcCtype != "" {
		clauses = append(clauses, fmt.Sprintf("LC_CTYPE = %s", QuoteLiteral(params.LcCtype)))
	}
	if params.Tablespace != "" {
		clauses = append(clauses, fmt.Sprintf("TABLESPACE = %s", QuoteIdentifier(params.Tablespace)))
	}
	if params.ConnectionLimit != nil {
		clauses = append(clauses, fmt.Sprintf("CONNECTION LIMIT = %d", *params.ConnectionLimit))
	}
	if params.IsTemplate != nil {
		clauses = append(clauses, fmt.Sprintf("IS_TEMPLATE = %t", *params.IsTemplate))
	}
	if params.AllowConnections != nil {
		clauses = append(clauses, fmt.Sprintf("ALLOW_CONNECTIONS = %t", *params.AllowConnections))
	}

	query := fmt.Sprintf("CREATE DATABASE %s", QuoteIdentifier(params.Name))
	if len(clauses) > 0 {
		query += " WITH " + strings.Join(clauses, " ")
	}

	_, err := c.db.ExecContext(ctx, query)
	return errors.Wrap(err, "failed to create database")
}

// UpdateDatabase updates an existing database.
func (c *Client) UpdateDatabase(ctx context.Context, params *DatabaseParams) error {
	var queries []string

	if params.Owner != "" {
		queries = append(queries, fmt.Sprintf(
			"ALTER DATABASE %s OWNER TO %s",
			QuoteIdentifier(params.Name),
			QuoteIdentifier(params.Owner),
		))
	}
	if params.ConnectionLimit != nil {
		queries = append(queries, fmt.Sprintf(
			"ALTER DATABASE %s CONNECTION LIMIT %d",
			QuoteIdentifier(params.Name),
			*params.ConnectionLimit,
		))
	}
	if params.IsTemplate != nil {
		queries = append(queries, fmt.Sprintf(
			"ALTER DATABASE %s IS_TEMPLATE %t",
			QuoteIdentifier(params.Name),
			*params.IsTemplate,
		))
	}
	if params.AllowConnections != nil {
		queries = append(queries, fmt.Sprintf(
			"ALTER DATABASE %s ALLOW_CONNECTIONS %t",
			QuoteIdentifier(params.Name),
			*params.AllowConnections,
		))
	}
	if params.Tablespace != "" {
		queries = append(queries, fmt.Sprintf(
			"ALTER DATABASE %s SET TABLESPACE %s",
			QuoteIdentifier(params.Name),
			QuoteIdentifier(params.Tablespace),
		))
	}

	for _, query := range queries {
		if _, err := c.db.ExecContext(ctx, query); err != nil {
			return errors.Wrapf(err, "failed to execute: %s", query)
		}
	}

	return nil
}

// DeleteDatabase drops a database.
func (c *Client) DeleteDatabase(ctx context.Context, name string) error {
	// First terminate all connections to the database
	terminateQuery := fmt.Sprintf(`
		SELECT pg_terminate_backend(pid)
		FROM pg_stat_activity
		WHERE datname = %s AND pid <> pg_backend_pid()
	`, QuoteLiteral(name))
	if _, err := c.db.ExecContext(ctx, terminateQuery); err != nil {
		return errors.Wrap(err, "failed to terminate database connections")
	}

	query := fmt.Sprintf("DROP DATABASE IF EXISTS %s", QuoteIdentifier(name))
	_, err := c.db.ExecContext(ctx, query)
	return errors.Wrap(err, "failed to drop database")
}
