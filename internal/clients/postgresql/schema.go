package postgresql

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/pkg/errors"
)

// SchemaParams holds parameters for schema operations.
type SchemaParams struct {
	Name        string
	Owner       string
	IfNotExists bool
	DropCascade bool
}

// SchemaObservation holds observed state of a schema.
type SchemaObservation struct {
	OID    int64
	Owner  string
	Exists bool
}

// ObserveSchema gets the current state of a schema.
func (c *Client) ObserveSchema(ctx context.Context, name string) (*SchemaObservation, error) {
	query := `
		SELECT
			n.oid,
			r.rolname as owner
		FROM pg_namespace n
		JOIN pg_roles r ON n.nspowner = r.oid
		WHERE n.nspname = $1
	`

	obs := &SchemaObservation{}
	err := c.db.QueryRowContext(ctx, query, name).Scan(
		&obs.OID,
		&obs.Owner,
	)
	if err == sql.ErrNoRows {
		return &SchemaObservation{Exists: false}, nil
	}
	if err != nil {
		return nil, errors.Wrap(err, "failed to observe schema")
	}

	obs.Exists = true
	return obs, nil
}

// CreateSchema creates a new schema.
func (c *Client) CreateSchema(ctx context.Context, params *SchemaParams) error {
	query := "CREATE SCHEMA"
	if params.IfNotExists {
		query += " IF NOT EXISTS"
	}
	query += fmt.Sprintf(" %s", QuoteIdentifier(params.Name))

	if params.Owner != "" {
		query += fmt.Sprintf(" AUTHORIZATION %s", QuoteIdentifier(params.Owner))
	}

	_, err := c.db.ExecContext(ctx, query)
	return errors.Wrap(err, "failed to create schema")
}

// UpdateSchema updates an existing schema.
func (c *Client) UpdateSchema(ctx context.Context, params *SchemaParams) error {
	if params.Owner != "" {
		query := fmt.Sprintf(
			"ALTER SCHEMA %s OWNER TO %s",
			QuoteIdentifier(params.Name),
			QuoteIdentifier(params.Owner),
		)
		if _, err := c.db.ExecContext(ctx, query); err != nil {
			return errors.Wrap(err, "failed to change schema owner")
		}
	}
	return nil
}

// DeleteSchema drops a schema.
func (c *Client) DeleteSchema(ctx context.Context, name string, cascade bool) error {
	query := fmt.Sprintf("DROP SCHEMA IF EXISTS %s", QuoteIdentifier(name))
	if cascade {
		query += " CASCADE"
	}

	_, err := c.db.ExecContext(ctx, query)
	return errors.Wrap(err, "failed to drop schema")
}
