package postgresql

import (
	"context"
	"database/sql"
	"fmt"
	"strings"

	"github.com/pkg/errors"
)

// PublicationTable represents a table in a publication.
type PublicationTable struct {
	Schema  string
	Name    string
	Columns []string
	Where   string
}

// PublicationParams holds parameters for publication operations.
type PublicationParams struct {
	Name                    string
	Owner                   string
	AllTables               bool
	Tables                  []PublicationTable
	PublishInsert           bool
	PublishUpdate           bool
	PublishDelete           bool
	PublishTruncate         bool
	PublishViaPartitionRoot bool
	DropCascade             bool
}

// PublicationObservation holds observed state of a publication.
type PublicationObservation struct {
	OID        int64
	Owner      string
	AllTables  bool
	Insert     bool
	Update     bool
	Delete     bool
	Truncate   bool
	TableCount int
	Exists     bool
}

// ObservePublication gets the current state of a publication.
func (c *Client) ObservePublication(ctx context.Context, name string) (*PublicationObservation, error) {
	query := `
		SELECT
			p.oid,
			r.rolname as owner,
			p.puballtables,
			p.pubinsert,
			p.pubupdate,
			p.pubdelete,
			p.pubtruncate
		FROM pg_publication p
		JOIN pg_roles r ON p.pubowner = r.oid
		WHERE p.pubname = $1
	`

	obs := &PublicationObservation{}
	err := c.db.QueryRowContext(ctx, query, name).Scan(
		&obs.OID,
		&obs.Owner,
		&obs.AllTables,
		&obs.Insert,
		&obs.Update,
		&obs.Delete,
		&obs.Truncate,
	)
	if err == sql.ErrNoRows {
		return &PublicationObservation{Exists: false}, nil
	}
	if err != nil {
		return nil, errors.Wrap(err, "failed to observe publication")
	}

	// Count tables in publication
	countQuery := `
		SELECT COUNT(*)
		FROM pg_publication_tables
		WHERE pubname = $1
	`
	c.db.QueryRowContext(ctx, countQuery, name).Scan(&obs.TableCount)

	obs.Exists = true
	return obs, nil
}

// CreatePublication creates a new publication.
func (c *Client) CreatePublication(ctx context.Context, params *PublicationParams) error {
	query := fmt.Sprintf("CREATE PUBLICATION %s", QuoteIdentifier(params.Name))

	if params.AllTables {
		query += " FOR ALL TABLES"
	} else if len(params.Tables) > 0 {
		tableSpecs := make([]string, len(params.Tables))
		for i, t := range params.Tables {
			spec := fmt.Sprintf("%s.%s", QuoteIdentifier(t.Schema), QuoteIdentifier(t.Name))
			if len(t.Columns) > 0 {
				spec += fmt.Sprintf(" (%s)", quoteIdentifiers(t.Columns))
			}
			if t.Where != "" {
				spec += fmt.Sprintf(" WHERE (%s)", t.Where)
			}
			tableSpecs[i] = spec
		}
		query += " FOR TABLE " + strings.Join(tableSpecs, ", ")
	}

	// Build WITH clause
	var withOptions []string
	withOptions = append(withOptions, fmt.Sprintf("publish = '%s'", buildPublishString(params)))
	if params.PublishViaPartitionRoot {
		withOptions = append(withOptions, "publish_via_partition_root = true")
	}

	if len(withOptions) > 0 {
		query += " WITH (" + strings.Join(withOptions, ", ") + ")"
	}

	_, err := c.db.ExecContext(ctx, query)
	if err != nil {
		return errors.Wrap(err, "failed to create publication")
	}

	// Set owner if specified
	if params.Owner != "" {
		ownerQuery := fmt.Sprintf(
			"ALTER PUBLICATION %s OWNER TO %s",
			QuoteIdentifier(params.Name),
			QuoteIdentifier(params.Owner),
		)
		if _, err := c.db.ExecContext(ctx, ownerQuery); err != nil {
			return errors.Wrap(err, "failed to set publication owner")
		}
	}

	return nil
}

// UpdatePublication updates an existing publication.
func (c *Client) UpdatePublication(ctx context.Context, params *PublicationParams) error {
	// Update publish operations
	publishStr := buildPublishString(params)
	query := fmt.Sprintf(
		"ALTER PUBLICATION %s SET (publish = '%s')",
		QuoteIdentifier(params.Name),
		publishStr,
	)
	if _, err := c.db.ExecContext(ctx, query); err != nil {
		return errors.Wrap(err, "failed to update publication publish options")
	}

	// Update tables if not all tables
	if !params.AllTables && len(params.Tables) > 0 {
		tableSpecs := make([]string, len(params.Tables))
		for i, t := range params.Tables {
			spec := fmt.Sprintf("%s.%s", QuoteIdentifier(t.Schema), QuoteIdentifier(t.Name))
			if len(t.Columns) > 0 {
				spec += fmt.Sprintf(" (%s)", quoteIdentifiers(t.Columns))
			}
			if t.Where != "" {
				spec += fmt.Sprintf(" WHERE (%s)", t.Where)
			}
			tableSpecs[i] = spec
		}
		setTablesQuery := fmt.Sprintf(
			"ALTER PUBLICATION %s SET TABLE %s",
			QuoteIdentifier(params.Name),
			strings.Join(tableSpecs, ", "),
		)
		if _, err := c.db.ExecContext(ctx, setTablesQuery); err != nil {
			return errors.Wrap(err, "failed to update publication tables")
		}
	}

	// Update owner if specified
	if params.Owner != "" {
		ownerQuery := fmt.Sprintf(
			"ALTER PUBLICATION %s OWNER TO %s",
			QuoteIdentifier(params.Name),
			QuoteIdentifier(params.Owner),
		)
		if _, err := c.db.ExecContext(ctx, ownerQuery); err != nil {
			return errors.Wrap(err, "failed to set publication owner")
		}
	}

	return nil
}

// DeletePublication drops a publication.
func (c *Client) DeletePublication(ctx context.Context, name string, cascade bool) error {
	query := fmt.Sprintf("DROP PUBLICATION IF EXISTS %s", QuoteIdentifier(name))
	if cascade {
		query += " CASCADE"
	}

	_, err := c.db.ExecContext(ctx, query)
	return errors.Wrap(err, "failed to drop publication")
}

// buildPublishString creates the publish parameter string.
func buildPublishString(params *PublicationParams) string {
	var ops []string
	if params.PublishInsert {
		ops = append(ops, "insert")
	}
	if params.PublishUpdate {
		ops = append(ops, "update")
	}
	if params.PublishDelete {
		ops = append(ops, "delete")
	}
	if params.PublishTruncate {
		ops = append(ops, "truncate")
	}
	if len(ops) == 0 {
		return "insert, update, delete"
	}
	return strings.Join(ops, ", ")
}
