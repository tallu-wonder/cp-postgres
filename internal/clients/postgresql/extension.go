package postgresql

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/pkg/errors"
)

// ExtensionParams holds parameters for extension operations.
type ExtensionParams struct {
	Name        string
	Schema      string
	Version     string
	Cascade     bool
	DropCascade bool
}

// ExtensionObservation holds observed state of an extension.
type ExtensionObservation struct {
	InstalledVersion string
	DefaultVersion   string
	Schema           string
	Relocatable      bool
	Exists           bool
}

// ObserveExtension gets the current state of an extension.
func (c *Client) ObserveExtension(ctx context.Context, name string) (*ExtensionObservation, error) {
	query := `
		SELECT
			e.extversion as installed_version,
			n.nspname as schema,
			e.extrelocatable as relocatable
		FROM pg_extension e
		JOIN pg_namespace n ON e.extnamespace = n.oid
		WHERE e.extname = $1
	`

	obs := &ExtensionObservation{}
	err := c.db.QueryRowContext(ctx, query, name).Scan(
		&obs.InstalledVersion,
		&obs.Schema,
		&obs.Relocatable,
	)
	if err == sql.ErrNoRows {
		// Check if extension is available
		availQuery := `
			SELECT default_version
			FROM pg_available_extensions
			WHERE name = $1
		`
		if err := c.db.QueryRowContext(ctx, availQuery, name).Scan(&obs.DefaultVersion); err != nil {
			if err == sql.ErrNoRows {
				return nil, errors.Errorf("extension %s is not available", name)
			}
			return nil, errors.Wrap(err, "failed to check extension availability")
		}
		return &ExtensionObservation{Exists: false, DefaultVersion: obs.DefaultVersion}, nil
	}
	if err != nil {
		return nil, errors.Wrap(err, "failed to observe extension")
	}

	// Get default version
	defaultQuery := `
		SELECT default_version
		FROM pg_available_extensions
		WHERE name = $1
	`
	c.db.QueryRowContext(ctx, defaultQuery, name).Scan(&obs.DefaultVersion)

	obs.Exists = true
	return obs, nil
}

// CreateExtension installs an extension.
func (c *Client) CreateExtension(ctx context.Context, params *ExtensionParams) error {
	query := fmt.Sprintf("CREATE EXTENSION IF NOT EXISTS %s", QuoteIdentifier(params.Name))

	if params.Schema != "" {
		query += fmt.Sprintf(" SCHEMA %s", QuoteIdentifier(params.Schema))
	}
	if params.Version != "" {
		query += fmt.Sprintf(" VERSION %s", QuoteLiteral(params.Version))
	}
	if params.Cascade {
		query += " CASCADE"
	}

	_, err := c.db.ExecContext(ctx, query)
	return errors.Wrap(err, "failed to create extension")
}

// UpdateExtension updates an extension to a new version.
func (c *Client) UpdateExtension(ctx context.Context, params *ExtensionParams) error {
	if params.Version != "" {
		query := fmt.Sprintf(
			"ALTER EXTENSION %s UPDATE TO %s",
			QuoteIdentifier(params.Name),
			QuoteLiteral(params.Version),
		)
		if _, err := c.db.ExecContext(ctx, query); err != nil {
			return errors.Wrap(err, "failed to update extension")
		}
	} else {
		query := fmt.Sprintf(
			"ALTER EXTENSION %s UPDATE",
			QuoteIdentifier(params.Name),
		)
		if _, err := c.db.ExecContext(ctx, query); err != nil {
			return errors.Wrap(err, "failed to update extension")
		}
	}

	// Schema relocation if needed
	if params.Schema != "" {
		query := fmt.Sprintf(
			"ALTER EXTENSION %s SET SCHEMA %s",
			QuoteIdentifier(params.Name),
			QuoteIdentifier(params.Schema),
		)
		if _, err := c.db.ExecContext(ctx, query); err != nil {
			// Ignore errors for non-relocatable extensions
			if !isRelocateError(err) {
				return errors.Wrap(err, "failed to change extension schema")
			}
		}
	}

	return nil
}

// DeleteExtension drops an extension.
func (c *Client) DeleteExtension(ctx context.Context, name string, cascade bool) error {
	query := fmt.Sprintf("DROP EXTENSION IF EXISTS %s", QuoteIdentifier(name))
	if cascade {
		query += " CASCADE"
	}

	_, err := c.db.ExecContext(ctx, query)
	return errors.Wrap(err, "failed to drop extension")
}

// isRelocateError checks if an error is due to extension not being relocatable.
func isRelocateError(err error) bool {
	if err == nil {
		return false
	}
	msg := err.Error()
	return contains(msg, "cannot be relocated") || contains(msg, "is not relocatable")
}

// contains checks if a string contains a substring.
func contains(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || len(s) > 0 && containsImpl(s, substr))
}

func containsImpl(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}
