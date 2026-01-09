package postgresql

import (
	"context"
	"fmt"
	"strings"

	"github.com/pkg/errors"
)

// GrantType represents the type of grant.
type GrantType string

const (
	// GrantTypeDatabase represents database-level privileges.
	GrantTypeDatabase GrantType = "DATABASE"
	// GrantTypeSchema represents schema-level privileges.
	GrantTypeSchema GrantType = "SCHEMA"
	// GrantTypeTable represents table-level privileges.
	GrantTypeTable GrantType = "TABLE"
	// GrantTypeSequence represents sequence-level privileges.
	GrantTypeSequence GrantType = "SEQUENCE"
	// GrantTypeFunction represents function-level privileges.
	GrantTypeFunction GrantType = "FUNCTION"
	// GrantTypeType represents type-level privileges.
	GrantTypeType GrantType = "TYPE"
)

// DatabaseGrantParams holds parameters for database-level grants.
type DatabaseGrantParams struct {
	Database        string
	Roles           []string
	Privileges      []string
	WithGrantOption bool
}

// SchemaGrantParams holds parameters for schema-level grants.
type SchemaGrantParams struct {
	Schema          string
	Roles           []string
	Privileges      []string
	WithGrantOption bool
}

// TableGrantParams holds parameters for table-level grants.
type TableGrantParams struct {
	Schema          string
	Tables          []string
	AllTables       bool
	Roles           []string
	Privileges      []string
	WithGrantOption bool
}

// SequenceGrantParams holds parameters for sequence-level grants.
type SequenceGrantParams struct {
	Schema          string
	Sequences       []string
	AllSequences    bool
	Roles           []string
	Privileges      []string
	WithGrantOption bool
}

// FunctionGrantParams holds parameters for function-level grants.
type FunctionGrantParams struct {
	Schema          string
	Functions       []FunctionRef
	AllFunctions    bool
	Roles           []string
	Privileges      []string
	WithGrantOption bool
}

// FunctionRef identifies a function.
type FunctionRef struct {
	Name     string
	ArgTypes []string
}

// TypeGrantParams holds parameters for type-level grants.
type TypeGrantParams struct {
	Schema          string
	Types           []string
	AllTypes        bool
	Roles           []string
	Privileges      []string
	WithGrantOption bool
}

// ColumnGrantParams holds parameters for column-level grants.
type ColumnGrantParams struct {
	Schema          string
	Table           string
	Columns         []string
	Roles           []string
	Privileges      []string
	WithGrantOption bool
}

// GrantDatabasePrivileges grants database-level privileges.
func (c *Client) GrantDatabasePrivileges(ctx context.Context, params *DatabaseGrantParams) error {
	privList := strings.Join(params.Privileges, ", ")
	roleList := quoteIdentifiers(params.Roles)

	query := fmt.Sprintf(
		"GRANT %s ON DATABASE %s TO %s",
		privList,
		QuoteIdentifier(params.Database),
		roleList,
	)

	if params.WithGrantOption {
		query += " WITH GRANT OPTION"
	}

	_, err := c.db.ExecContext(ctx, query)
	return errors.Wrap(err, "failed to grant database privileges")
}

// RevokeDatabasePrivileges revokes database-level privileges.
func (c *Client) RevokeDatabasePrivileges(ctx context.Context, params *DatabaseGrantParams) error {
	privList := strings.Join(params.Privileges, ", ")
	roleList := quoteIdentifiers(params.Roles)

	query := fmt.Sprintf(
		"REVOKE %s ON DATABASE %s FROM %s",
		privList,
		QuoteIdentifier(params.Database),
		roleList,
	)

	_, err := c.db.ExecContext(ctx, query)
	return errors.Wrap(err, "failed to revoke database privileges")
}

// GrantSchemaPrivileges grants schema-level privileges.
func (c *Client) GrantSchemaPrivileges(ctx context.Context, params *SchemaGrantParams) error {
	privList := strings.Join(params.Privileges, ", ")
	roleList := quoteIdentifiers(params.Roles)

	query := fmt.Sprintf(
		"GRANT %s ON SCHEMA %s TO %s",
		privList,
		QuoteIdentifier(params.Schema),
		roleList,
	)

	if params.WithGrantOption {
		query += " WITH GRANT OPTION"
	}

	_, err := c.db.ExecContext(ctx, query)
	return errors.Wrap(err, "failed to grant schema privileges")
}

// RevokeSchemaPrivileges revokes schema-level privileges.
func (c *Client) RevokeSchemaPrivileges(ctx context.Context, params *SchemaGrantParams) error {
	privList := strings.Join(params.Privileges, ", ")
	roleList := quoteIdentifiers(params.Roles)

	query := fmt.Sprintf(
		"REVOKE %s ON SCHEMA %s FROM %s",
		privList,
		QuoteIdentifier(params.Schema),
		roleList,
	)

	_, err := c.db.ExecContext(ctx, query)
	return errors.Wrap(err, "failed to revoke schema privileges")
}

// GrantTablePrivileges grants table-level privileges.
func (c *Client) GrantTablePrivileges(ctx context.Context, params *TableGrantParams) error {
	privList := strings.Join(params.Privileges, ", ")
	roleList := quoteIdentifiers(params.Roles)

	var tableSpec string
	if params.AllTables {
		tableSpec = fmt.Sprintf("ALL TABLES IN SCHEMA %s", QuoteIdentifier(params.Schema))
	} else {
		quotedTables := make([]string, len(params.Tables))
		for i, t := range params.Tables {
			quotedTables[i] = fmt.Sprintf("%s.%s", QuoteIdentifier(params.Schema), QuoteIdentifier(t))
		}
		tableSpec = strings.Join(quotedTables, ", ")
	}

	query := fmt.Sprintf(
		"GRANT %s ON %s TO %s",
		privList,
		tableSpec,
		roleList,
	)

	if params.WithGrantOption {
		query += " WITH GRANT OPTION"
	}

	_, err := c.db.ExecContext(ctx, query)
	return errors.Wrap(err, "failed to grant table privileges")
}

// RevokeTablePrivileges revokes table-level privileges.
func (c *Client) RevokeTablePrivileges(ctx context.Context, params *TableGrantParams) error {
	privList := strings.Join(params.Privileges, ", ")
	roleList := quoteIdentifiers(params.Roles)

	var tableSpec string
	if params.AllTables {
		tableSpec = fmt.Sprintf("ALL TABLES IN SCHEMA %s", QuoteIdentifier(params.Schema))
	} else {
		quotedTables := make([]string, len(params.Tables))
		for i, t := range params.Tables {
			quotedTables[i] = fmt.Sprintf("%s.%s", QuoteIdentifier(params.Schema), QuoteIdentifier(t))
		}
		tableSpec = strings.Join(quotedTables, ", ")
	}

	query := fmt.Sprintf(
		"REVOKE %s ON %s FROM %s",
		privList,
		tableSpec,
		roleList,
	)

	_, err := c.db.ExecContext(ctx, query)
	return errors.Wrap(err, "failed to revoke table privileges")
}

// GrantSequencePrivileges grants sequence-level privileges.
func (c *Client) GrantSequencePrivileges(ctx context.Context, params *SequenceGrantParams) error {
	privList := strings.Join(params.Privileges, ", ")
	roleList := quoteIdentifiers(params.Roles)

	var seqSpec string
	if params.AllSequences {
		seqSpec = fmt.Sprintf("ALL SEQUENCES IN SCHEMA %s", QuoteIdentifier(params.Schema))
	} else {
		quotedSeqs := make([]string, len(params.Sequences))
		for i, s := range params.Sequences {
			quotedSeqs[i] = fmt.Sprintf("%s.%s", QuoteIdentifier(params.Schema), QuoteIdentifier(s))
		}
		seqSpec = strings.Join(quotedSeqs, ", ")
	}

	query := fmt.Sprintf(
		"GRANT %s ON %s TO %s",
		privList,
		seqSpec,
		roleList,
	)

	if params.WithGrantOption {
		query += " WITH GRANT OPTION"
	}

	_, err := c.db.ExecContext(ctx, query)
	return errors.Wrap(err, "failed to grant sequence privileges")
}

// RevokeSequencePrivileges revokes sequence-level privileges.
func (c *Client) RevokeSequencePrivileges(ctx context.Context, params *SequenceGrantParams) error {
	privList := strings.Join(params.Privileges, ", ")
	roleList := quoteIdentifiers(params.Roles)

	var seqSpec string
	if params.AllSequences {
		seqSpec = fmt.Sprintf("ALL SEQUENCES IN SCHEMA %s", QuoteIdentifier(params.Schema))
	} else {
		quotedSeqs := make([]string, len(params.Sequences))
		for i, s := range params.Sequences {
			quotedSeqs[i] = fmt.Sprintf("%s.%s", QuoteIdentifier(params.Schema), QuoteIdentifier(s))
		}
		seqSpec = strings.Join(quotedSeqs, ", ")
	}

	query := fmt.Sprintf(
		"REVOKE %s ON %s FROM %s",
		privList,
		seqSpec,
		roleList,
	)

	_, err := c.db.ExecContext(ctx, query)
	return errors.Wrap(err, "failed to revoke sequence privileges")
}

// GrantFunctionPrivileges grants function-level privileges.
func (c *Client) GrantFunctionPrivileges(ctx context.Context, params *FunctionGrantParams) error {
	privList := strings.Join(params.Privileges, ", ")
	roleList := quoteIdentifiers(params.Roles)

	var funcSpec string
	if params.AllFunctions {
		funcSpec = fmt.Sprintf("ALL FUNCTIONS IN SCHEMA %s", QuoteIdentifier(params.Schema))
	} else {
		quotedFuncs := make([]string, len(params.Functions))
		for i, f := range params.Functions {
			argStr := strings.Join(f.ArgTypes, ", ")
			quotedFuncs[i] = fmt.Sprintf("%s.%s(%s)",
				QuoteIdentifier(params.Schema),
				QuoteIdentifier(f.Name),
				argStr,
			)
		}
		funcSpec = strings.Join(quotedFuncs, ", ")
	}

	query := fmt.Sprintf(
		"GRANT %s ON %s TO %s",
		privList,
		funcSpec,
		roleList,
	)

	if params.WithGrantOption {
		query += " WITH GRANT OPTION"
	}

	_, err := c.db.ExecContext(ctx, query)
	return errors.Wrap(err, "failed to grant function privileges")
}

// RevokeFunctionPrivileges revokes function-level privileges.
func (c *Client) RevokeFunctionPrivileges(ctx context.Context, params *FunctionGrantParams) error {
	privList := strings.Join(params.Privileges, ", ")
	roleList := quoteIdentifiers(params.Roles)

	var funcSpec string
	if params.AllFunctions {
		funcSpec = fmt.Sprintf("ALL FUNCTIONS IN SCHEMA %s", QuoteIdentifier(params.Schema))
	} else {
		quotedFuncs := make([]string, len(params.Functions))
		for i, f := range params.Functions {
			argStr := strings.Join(f.ArgTypes, ", ")
			quotedFuncs[i] = fmt.Sprintf("%s.%s(%s)",
				QuoteIdentifier(params.Schema),
				QuoteIdentifier(f.Name),
				argStr,
			)
		}
		funcSpec = strings.Join(quotedFuncs, ", ")
	}

	query := fmt.Sprintf(
		"REVOKE %s ON %s FROM %s",
		privList,
		funcSpec,
		roleList,
	)

	_, err := c.db.ExecContext(ctx, query)
	return errors.Wrap(err, "failed to revoke function privileges")
}

// GrantTypePrivileges grants type-level privileges.
func (c *Client) GrantTypePrivileges(ctx context.Context, params *TypeGrantParams) error {
	roleList := quoteIdentifiers(params.Roles)

	// For types, we need to grant each type individually
	for _, typeName := range params.Types {
		for _, priv := range params.Privileges {
			typeSpec := fmt.Sprintf("%s.%s", QuoteIdentifier(params.Schema), QuoteIdentifier(typeName))

			query := fmt.Sprintf(
				"GRANT %s ON TYPE %s TO %s",
				priv,
				typeSpec,
				roleList,
			)

			if params.WithGrantOption {
				query += " WITH GRANT OPTION"
			}

			if _, err := c.db.ExecContext(ctx, query); err != nil {
				return errors.Wrapf(err, "failed to grant %s on type %s", priv, typeName)
			}
		}
	}

	return nil
}

// RevokeTypePrivileges revokes type-level privileges.
func (c *Client) RevokeTypePrivileges(ctx context.Context, params *TypeGrantParams) error {
	roleList := quoteIdentifiers(params.Roles)

	for _, typeName := range params.Types {
		for _, priv := range params.Privileges {
			typeSpec := fmt.Sprintf("%s.%s", QuoteIdentifier(params.Schema), QuoteIdentifier(typeName))

			query := fmt.Sprintf(
				"REVOKE %s ON TYPE %s FROM %s",
				priv,
				typeSpec,
				roleList,
			)

			if _, err := c.db.ExecContext(ctx, query); err != nil {
				return errors.Wrapf(err, "failed to revoke %s on type %s", priv, typeName)
			}
		}
	}

	return nil
}

// GrantColumnPrivileges grants column-level privileges.
func (c *Client) GrantColumnPrivileges(ctx context.Context, params *ColumnGrantParams) error {
	roleList := quoteIdentifiers(params.Roles)
	columnList := quoteIdentifiers(params.Columns)

	for _, priv := range params.Privileges {
		query := fmt.Sprintf(
			"GRANT %s (%s) ON %s.%s TO %s",
			priv,
			columnList,
			QuoteIdentifier(params.Schema),
			QuoteIdentifier(params.Table),
			roleList,
		)

		if params.WithGrantOption {
			query += " WITH GRANT OPTION"
		}

		if _, err := c.db.ExecContext(ctx, query); err != nil {
			return errors.Wrapf(err, "failed to grant %s on columns", priv)
		}
	}

	return nil
}

// RevokeColumnPrivileges revokes column-level privileges.
func (c *Client) RevokeColumnPrivileges(ctx context.Context, params *ColumnGrantParams) error {
	roleList := quoteIdentifiers(params.Roles)
	columnList := quoteIdentifiers(params.Columns)

	for _, priv := range params.Privileges {
		query := fmt.Sprintf(
			"REVOKE %s (%s) ON %s.%s FROM %s",
			priv,
			columnList,
			QuoteIdentifier(params.Schema),
			QuoteIdentifier(params.Table),
			roleList,
		)

		if _, err := c.db.ExecContext(ctx, query); err != nil {
			return errors.Wrapf(err, "failed to revoke %s on columns", priv)
		}
	}

	return nil
}

// quoteIdentifiers quotes and joins a list of identifiers.
func quoteIdentifiers(names []string) string {
	quoted := make([]string, len(names))
	for i, n := range names {
		quoted[i] = QuoteIdentifier(n)
	}
	return strings.Join(quoted, ", ")
}

// HasDatabasePrivilege checks if a role has a specific database privilege.
func (c *Client) HasDatabasePrivilege(ctx context.Context, role, database, privilege string) (bool, error) {
	query := `SELECT has_database_privilege($1, $2, $3)`
	var has bool
	err := c.db.QueryRowContext(ctx, query, role, database, privilege).Scan(&has)
	if err != nil {
		return false, errors.Wrap(err, "failed to check database privilege")
	}
	return has, nil
}

// HasSchemaPrivilege checks if a role has a specific schema privilege.
func (c *Client) HasSchemaPrivilege(ctx context.Context, role, schema, privilege string) (bool, error) {
	query := `SELECT has_schema_privilege($1, $2, $3)`
	var has bool
	err := c.db.QueryRowContext(ctx, query, role, schema, privilege).Scan(&has)
	if err != nil {
		return false, errors.Wrap(err, "failed to check schema privilege")
	}
	return has, nil
}

// HasTablePrivilege checks if a role has a specific table privilege.
func (c *Client) HasTablePrivilege(ctx context.Context, role, table, privilege string) (bool, error) {
	query := `SELECT has_table_privilege($1, $2, $3)`
	var has bool
	err := c.db.QueryRowContext(ctx, query, role, table, privilege).Scan(&has)
	if err != nil {
		return false, errors.Wrap(err, "failed to check table privilege")
	}
	return has, nil
}
