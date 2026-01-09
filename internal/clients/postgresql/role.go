package postgresql

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"time"

	"github.com/lib/pq"
	"github.com/pkg/errors"
)

// RoleParams holds parameters for role operations.
type RoleParams struct {
	Name                    string
	Password                string
	Login                   *bool
	Superuser               *bool
	CreateDb                *bool
	CreateRole              *bool
	Inherit                 *bool
	Replication             *bool
	BypassRls               *bool
	ConnectionLimit         *int
	ValidUntil              string
	Roles                   []string
	InRoles                 []string
	ConfigurationParameters map[string]string
}

// RoleObservation holds observed state of a role.
type RoleObservation struct {
	OID             int64
	Login           bool
	Superuser       bool
	CreateDb        bool
	CreateRole      bool
	Inherit         bool
	Replication     bool
	BypassRls       bool
	ConnectionLimit int
	ValidUntil      string
	MemberOf        []string
	Exists          bool
}

// ObserveRole gets the current state of a role.
func (c *Client) ObserveRole(ctx context.Context, name string) (*RoleObservation, error) {
	query := `
		SELECT
			r.oid,
			r.rolcanlogin,
			r.rolsuper,
			r.rolcreatedb,
			r.rolcreaterole,
			r.rolinherit,
			r.rolreplication,
			r.rolbypassrls,
			r.rolconnlimit,
			COALESCE(r.rolvaliduntil::text, '')
		FROM pg_roles r
		WHERE r.rolname = $1
	`

	obs := &RoleObservation{}
	err := c.db.QueryRowContext(ctx, query, name).Scan(
		&obs.OID,
		&obs.Login,
		&obs.Superuser,
		&obs.CreateDb,
		&obs.CreateRole,
		&obs.Inherit,
		&obs.Replication,
		&obs.BypassRls,
		&obs.ConnectionLimit,
		&obs.ValidUntil,
	)
	if err == sql.ErrNoRows {
		return &RoleObservation{Exists: false}, nil
	}
	if err != nil {
		return nil, errors.Wrap(err, "failed to observe role")
	}

	// Get role memberships
	memberQuery := `
		SELECT r.rolname
		FROM pg_auth_members m
		JOIN pg_roles r ON m.roleid = r.oid
		WHERE m.member = (SELECT oid FROM pg_roles WHERE rolname = $1)
	`
	rows, err := c.db.QueryContext(ctx, memberQuery, name)
	if err != nil {
		return nil, errors.Wrap(err, "failed to query role memberships")
	}
	defer rows.Close()

	for rows.Next() {
		var rolename string
		if err := rows.Scan(&rolename); err != nil {
			return nil, errors.Wrap(err, "failed to scan role membership")
		}
		obs.MemberOf = append(obs.MemberOf, rolename)
	}

	obs.Exists = true
	return obs, nil
}

// CreateRole creates a new role.
func (c *Client) CreateRole(ctx context.Context, params *RoleParams) error {
	var options []string

	if params.Login != nil && *params.Login {
		options = append(options, "LOGIN")
	} else {
		options = append(options, "NOLOGIN")
	}

	if params.Superuser != nil && *params.Superuser {
		options = append(options, "SUPERUSER")
	} else {
		options = append(options, "NOSUPERUSER")
	}

	if params.CreateDb != nil && *params.CreateDb {
		options = append(options, "CREATEDB")
	} else {
		options = append(options, "NOCREATEDB")
	}

	if params.CreateRole != nil && *params.CreateRole {
		options = append(options, "CREATEROLE")
	} else {
		options = append(options, "NOCREATEROLE")
	}

	if params.Inherit != nil && *params.Inherit {
		options = append(options, "INHERIT")
	} else {
		options = append(options, "NOINHERIT")
	}

	if params.Replication != nil && *params.Replication {
		options = append(options, "REPLICATION")
	} else {
		options = append(options, "NOREPLICATION")
	}

	if params.BypassRls != nil && *params.BypassRls {
		options = append(options, "BYPASSRLS")
	} else {
		options = append(options, "NOBYPASSRLS")
	}

	if params.ConnectionLimit != nil {
		options = append(options, fmt.Sprintf("CONNECTION LIMIT %d", *params.ConnectionLimit))
	}

	if params.Password != "" {
		options = append(options, fmt.Sprintf("PASSWORD %s", QuoteLiteral(params.Password)))
	}

	if params.ValidUntil != "" {
		// Parse and validate the timestamp
		_, err := time.Parse(time.RFC3339, params.ValidUntil)
		if err != nil {
			return errors.Wrap(err, "invalid validUntil format, expected RFC3339")
		}
		options = append(options, fmt.Sprintf("VALID UNTIL %s", QuoteLiteral(params.ValidUntil)))
	}

	if len(params.InRoles) > 0 {
		quotedRoles := make([]string, len(params.InRoles))
		for i, r := range params.InRoles {
			quotedRoles[i] = QuoteIdentifier(r)
		}
		options = append(options, fmt.Sprintf("IN ROLE %s", strings.Join(quotedRoles, ", ")))
	}

	if len(params.Roles) > 0 {
		quotedRoles := make([]string, len(params.Roles))
		for i, r := range params.Roles {
			quotedRoles[i] = QuoteIdentifier(r)
		}
		options = append(options, fmt.Sprintf("ROLE %s", strings.Join(quotedRoles, ", ")))
	}

	query := fmt.Sprintf("CREATE ROLE %s %s", QuoteIdentifier(params.Name), strings.Join(options, " "))
	if _, err := c.db.ExecContext(ctx, query); err != nil {
		return errors.Wrap(err, "failed to create role")
	}

	// Apply configuration parameters
	for key, value := range params.ConfigurationParameters {
		configQuery := fmt.Sprintf(
			"ALTER ROLE %s SET %s = %s",
			QuoteIdentifier(params.Name),
			pq.QuoteIdentifier(key),
			QuoteLiteral(value),
		)
		if _, err := c.db.ExecContext(ctx, configQuery); err != nil {
			return errors.Wrapf(err, "failed to set configuration parameter %s", key)
		}
	}

	return nil
}

// UpdateRole updates an existing role.
func (c *Client) UpdateRole(ctx context.Context, params *RoleParams) error {
	var options []string

	if params.Login != nil {
		if *params.Login {
			options = append(options, "LOGIN")
		} else {
			options = append(options, "NOLOGIN")
		}
	}

	if params.Superuser != nil {
		if *params.Superuser {
			options = append(options, "SUPERUSER")
		} else {
			options = append(options, "NOSUPERUSER")
		}
	}

	if params.CreateDb != nil {
		if *params.CreateDb {
			options = append(options, "CREATEDB")
		} else {
			options = append(options, "NOCREATEDB")
		}
	}

	if params.CreateRole != nil {
		if *params.CreateRole {
			options = append(options, "CREATEROLE")
		} else {
			options = append(options, "NOCREATEROLE")
		}
	}

	if params.Inherit != nil {
		if *params.Inherit {
			options = append(options, "INHERIT")
		} else {
			options = append(options, "NOINHERIT")
		}
	}

	if params.Replication != nil {
		if *params.Replication {
			options = append(options, "REPLICATION")
		} else {
			options = append(options, "NOREPLICATION")
		}
	}

	if params.BypassRls != nil {
		if *params.BypassRls {
			options = append(options, "BYPASSRLS")
		} else {
			options = append(options, "NOBYPASSRLS")
		}
	}

	if params.ConnectionLimit != nil {
		options = append(options, fmt.Sprintf("CONNECTION LIMIT %d", *params.ConnectionLimit))
	}

	if params.Password != "" {
		options = append(options, fmt.Sprintf("PASSWORD %s", QuoteLiteral(params.Password)))
	}

	if params.ValidUntil != "" {
		_, err := time.Parse(time.RFC3339, params.ValidUntil)
		if err != nil {
			return errors.Wrap(err, "invalid validUntil format, expected RFC3339")
		}
		options = append(options, fmt.Sprintf("VALID UNTIL %s", QuoteLiteral(params.ValidUntil)))
	}

	if len(options) > 0 {
		query := fmt.Sprintf("ALTER ROLE %s %s", QuoteIdentifier(params.Name), strings.Join(options, " "))
		if _, err := c.db.ExecContext(ctx, query); err != nil {
			return errors.Wrap(err, "failed to alter role")
		}
	}

	// Handle role memberships - this needs to compare current vs desired
	// For now, we'll add new memberships
	for _, role := range params.InRoles {
		grantQuery := fmt.Sprintf(
			"GRANT %s TO %s",
			QuoteIdentifier(role),
			QuoteIdentifier(params.Name),
		)
		if _, err := c.db.ExecContext(ctx, grantQuery); err != nil {
			// Ignore "already a member" errors
			if !strings.Contains(err.Error(), "already a member") {
				return errors.Wrapf(err, "failed to grant role %s", role)
			}
		}
	}

	// Apply configuration parameters
	for key, value := range params.ConfigurationParameters {
		configQuery := fmt.Sprintf(
			"ALTER ROLE %s SET %s = %s",
			QuoteIdentifier(params.Name),
			pq.QuoteIdentifier(key),
			QuoteLiteral(value),
		)
		if _, err := c.db.ExecContext(ctx, configQuery); err != nil {
			return errors.Wrapf(err, "failed to set configuration parameter %s", key)
		}
	}

	return nil
}

// DeleteRole drops a role.
func (c *Client) DeleteRole(ctx context.Context, name string) error {
	// First, reassign owned objects and drop owned objects
	// This prevents "role cannot be dropped because some objects depend on it"
	reassignQuery := fmt.Sprintf(
		"REASSIGN OWNED BY %s TO postgres",
		QuoteIdentifier(name),
	)
	// Ignore errors from reassign - role might not own anything
	c.db.ExecContext(ctx, reassignQuery)

	dropOwnedQuery := fmt.Sprintf(
		"DROP OWNED BY %s",
		QuoteIdentifier(name),
	)
	// Ignore errors from drop owned
	c.db.ExecContext(ctx, dropOwnedQuery)

	query := fmt.Sprintf("DROP ROLE IF EXISTS %s", QuoteIdentifier(name))
	_, err := c.db.ExecContext(ctx, query)
	return errors.Wrap(err, "failed to drop role")
}
