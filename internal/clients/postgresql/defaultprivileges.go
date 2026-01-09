package postgresql

import (
	"context"
	"fmt"
	"strings"

	"github.com/pkg/errors"
)

// DefaultPrivilegesObjectType represents the type of object for default privileges.
type DefaultPrivilegesObjectType string

const (
	// DefaultPrivilegesObjectTypeTables for tables.
	DefaultPrivilegesObjectTypeTables DefaultPrivilegesObjectType = "TABLES"
	// DefaultPrivilegesObjectTypeSequences for sequences.
	DefaultPrivilegesObjectTypeSequences DefaultPrivilegesObjectType = "SEQUENCES"
	// DefaultPrivilegesObjectTypeFunctions for functions.
	DefaultPrivilegesObjectTypeFunctions DefaultPrivilegesObjectType = "FUNCTIONS"
	// DefaultPrivilegesObjectTypeTypes for types.
	DefaultPrivilegesObjectTypeTypes DefaultPrivilegesObjectType = "TYPES"
	// DefaultPrivilegesObjectTypeSchemas for schemas.
	DefaultPrivilegesObjectTypeSchemas DefaultPrivilegesObjectType = "SCHEMAS"
)

// DefaultPrivilegesParams holds parameters for default privileges operations.
type DefaultPrivilegesParams struct {
	Owner           string
	Schema          string
	Roles           []string
	ObjectType      DefaultPrivilegesObjectType
	Privileges      []string
	WithGrantOption bool
}

// GrantDefaultPrivileges sets default privileges.
func (c *Client) GrantDefaultPrivileges(ctx context.Context, params *DefaultPrivilegesParams) error {
	privList := strings.Join(params.Privileges, ", ")
	roleList := quoteIdentifiers(params.Roles)

	var query string
	if params.Owner != "" {
		query = fmt.Sprintf("ALTER DEFAULT PRIVILEGES FOR ROLE %s", QuoteIdentifier(params.Owner))
	} else {
		query = "ALTER DEFAULT PRIVILEGES"
	}

	if params.Schema != "" {
		query += fmt.Sprintf(" IN SCHEMA %s", QuoteIdentifier(params.Schema))
	}

	query += fmt.Sprintf(" GRANT %s ON %s TO %s",
		privList,
		string(params.ObjectType),
		roleList,
	)

	if params.WithGrantOption {
		query += " WITH GRANT OPTION"
	}

	_, err := c.db.ExecContext(ctx, query)
	return errors.Wrap(err, "failed to set default privileges")
}

// RevokeDefaultPrivileges revokes default privileges.
func (c *Client) RevokeDefaultPrivileges(ctx context.Context, params *DefaultPrivilegesParams) error {
	privList := strings.Join(params.Privileges, ", ")
	roleList := quoteIdentifiers(params.Roles)

	var query string
	if params.Owner != "" {
		query = fmt.Sprintf("ALTER DEFAULT PRIVILEGES FOR ROLE %s", QuoteIdentifier(params.Owner))
	} else {
		query = "ALTER DEFAULT PRIVILEGES"
	}

	if params.Schema != "" {
		query += fmt.Sprintf(" IN SCHEMA %s", QuoteIdentifier(params.Schema))
	}

	query += fmt.Sprintf(" REVOKE %s ON %s FROM %s",
		privList,
		string(params.ObjectType),
		roleList,
	)

	_, err := c.db.ExecContext(ctx, query)
	return errors.Wrap(err, "failed to revoke default privileges")
}

// ObserveDefaultPrivileges checks if default privileges exist.
// Note: This is complex as PostgreSQL stores default privileges in pg_default_acl
// with a specific ACL format.
func (c *Client) ObserveDefaultPrivileges(ctx context.Context, params *DefaultPrivilegesParams) (bool, error) {
	// Map object type to pg_default_acl defaclobjtype
	objTypeMap := map[DefaultPrivilegesObjectType]string{
		DefaultPrivilegesObjectTypeTables:    "r",
		DefaultPrivilegesObjectTypeSequences: "S",
		DefaultPrivilegesObjectTypeFunctions: "f",
		DefaultPrivilegesObjectTypeTypes:     "T",
		DefaultPrivilegesObjectTypeSchemas:   "n",
	}

	objType, ok := objTypeMap[params.ObjectType]
	if !ok {
		return false, errors.Errorf("unknown object type: %s", params.ObjectType)
	}

	query := `
		SELECT COUNT(*) > 0
		FROM pg_default_acl d
		LEFT JOIN pg_namespace n ON d.defaclnamespace = n.oid
		LEFT JOIN pg_roles r ON d.defaclrole = r.oid
		WHERE d.defaclobjtype = $1
	`
	args := []interface{}{objType}

	if params.Owner != "" {
		query += " AND r.rolname = $" + fmt.Sprintf("%d", len(args)+1)
		args = append(args, params.Owner)
	}

	if params.Schema != "" {
		query += " AND n.nspname = $" + fmt.Sprintf("%d", len(args)+1)
		args = append(args, params.Schema)
	}

	var exists bool
	err := c.db.QueryRowContext(ctx, query, args...).Scan(&exists)
	if err != nil {
		return false, errors.Wrap(err, "failed to observe default privileges")
	}

	return exists, nil
}
