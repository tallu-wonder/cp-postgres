package postgresql

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/pkg/errors"
)

// RLSPolicyCommand represents the command type for a policy.
type RLSPolicyCommand string

const (
	// RLSPolicyCommandAll applies to all commands.
	RLSPolicyCommandAll RLSPolicyCommand = "ALL"
	// RLSPolicyCommandSelect applies to SELECT commands.
	RLSPolicyCommandSelect RLSPolicyCommand = "SELECT"
	// RLSPolicyCommandInsert applies to INSERT commands.
	RLSPolicyCommandInsert RLSPolicyCommand = "INSERT"
	// RLSPolicyCommandUpdate applies to UPDATE commands.
	RLSPolicyCommandUpdate RLSPolicyCommand = "UPDATE"
	// RLSPolicyCommandDelete applies to DELETE commands.
	RLSPolicyCommandDelete RLSPolicyCommand = "DELETE"
)

// RLSPolicy represents a row-level security policy.
type RLSPolicy struct {
	Name       string
	Command    RLSPolicyCommand
	Roles      []string
	Using      string
	WithCheck  string
	Permissive bool
}

// RLSParams holds parameters for RLS operations.
type RLSParams struct {
	Schema                string
	Table                 string
	Enabled               bool
	ForceRowLevelSecurity bool
	Policies              []RLSPolicy
}

// RLSPolicyObservation holds observed state of an RLS policy.
type RLSPolicyObservation struct {
	Name       string
	Command    string
	Permissive bool
	Roles      []string
}

// RLSObservation holds observed state of RLS on a table.
type RLSObservation struct {
	Enabled               bool
	ForceRowLevelSecurity bool
	Policies              []RLSPolicyObservation
	Exists                bool
}

// ObserveRLS gets the current state of RLS on a table.
func (c *Client) ObserveRLS(ctx context.Context, schema, table string) (*RLSObservation, error) {
	// Check if table exists and RLS status
	tableQuery := `
		SELECT
			c.relrowsecurity,
			c.relforcerowsecurity
		FROM pg_class c
		JOIN pg_namespace n ON c.relnamespace = n.oid
		WHERE n.nspname = $1 AND c.relname = $2
	`

	obs := &RLSObservation{}
	err := c.db.QueryRowContext(ctx, tableQuery, schema, table).Scan(
		&obs.Enabled,
		&obs.ForceRowLevelSecurity,
	)
	if err == sql.ErrNoRows {
		return &RLSObservation{Exists: false}, nil
	}
	if err != nil {
		return nil, errors.Wrap(err, "failed to observe table RLS status")
	}

	// Get policies
	policyQuery := `
		SELECT
			p.polname,
			CASE p.polcmd
				WHEN '*' THEN 'ALL'
				WHEN 'r' THEN 'SELECT'
				WHEN 'a' THEN 'INSERT'
				WHEN 'w' THEN 'UPDATE'
				WHEN 'd' THEN 'DELETE'
				ELSE 'UNKNOWN'
			END as command,
			p.polpermissive,
			COALESCE(ARRAY_AGG(r.rolname) FILTER (WHERE r.rolname IS NOT NULL), ARRAY[]::text[]) as roles
		FROM pg_policy p
		JOIN pg_class c ON p.polrelid = c.oid
		JOIN pg_namespace n ON c.relnamespace = n.oid
		LEFT JOIN pg_roles r ON r.oid = ANY(p.polroles)
		WHERE n.nspname = $1 AND c.relname = $2
		GROUP BY p.polname, p.polcmd, p.polpermissive
	`

	rows, err := c.db.QueryContext(ctx, policyQuery, schema, table)
	if err != nil {
		return nil, errors.Wrap(err, "failed to query RLS policies")
	}
	defer rows.Close()

	for rows.Next() {
		var policy RLSPolicyObservation
		var roles []string
		if err := rows.Scan(&policy.Name, &policy.Command, &policy.Permissive, &roles); err != nil {
			return nil, errors.Wrap(err, "failed to scan policy")
		}
		policy.Roles = roles
		obs.Policies = append(obs.Policies, policy)
	}

	obs.Exists = true
	return obs, nil
}

// EnableRLS enables row-level security on a table.
func (c *Client) EnableRLS(ctx context.Context, schema, table string, force bool) error {
	query := fmt.Sprintf(
		"ALTER TABLE %s.%s ENABLE ROW LEVEL SECURITY",
		QuoteIdentifier(schema),
		QuoteIdentifier(table),
	)
	if _, err := c.db.ExecContext(ctx, query); err != nil {
		return errors.Wrap(err, "failed to enable RLS")
	}

	if force {
		forceQuery := fmt.Sprintf(
			"ALTER TABLE %s.%s FORCE ROW LEVEL SECURITY",
			QuoteIdentifier(schema),
			QuoteIdentifier(table),
		)
		if _, err := c.db.ExecContext(ctx, forceQuery); err != nil {
			return errors.Wrap(err, "failed to force RLS")
		}
	}

	return nil
}

// DisableRLS disables row-level security on a table.
func (c *Client) DisableRLS(ctx context.Context, schema, table string) error {
	// First remove force if set
	noForceQuery := fmt.Sprintf(
		"ALTER TABLE %s.%s NO FORCE ROW LEVEL SECURITY",
		QuoteIdentifier(schema),
		QuoteIdentifier(table),
	)
	c.db.ExecContext(ctx, noForceQuery) // Ignore errors

	query := fmt.Sprintf(
		"ALTER TABLE %s.%s DISABLE ROW LEVEL SECURITY",
		QuoteIdentifier(schema),
		QuoteIdentifier(table),
	)
	_, err := c.db.ExecContext(ctx, query)
	return errors.Wrap(err, "failed to disable RLS")
}

// CreateRLSPolicy creates a row-level security policy.
func (c *Client) CreateRLSPolicy(ctx context.Context, schema, table string, policy *RLSPolicy) error {
	query := fmt.Sprintf(
		"CREATE POLICY %s ON %s.%s",
		QuoteIdentifier(policy.Name),
		QuoteIdentifier(schema),
		QuoteIdentifier(table),
	)

	// Add AS clause
	if policy.Permissive {
		query += " AS PERMISSIVE"
	} else {
		query += " AS RESTRICTIVE"
	}

	// Add FOR clause
	if policy.Command != "" && policy.Command != RLSPolicyCommandAll {
		query += fmt.Sprintf(" FOR %s", policy.Command)
	}

	// Add TO clause
	if len(policy.Roles) > 0 {
		query += fmt.Sprintf(" TO %s", quoteIdentifiers(policy.Roles))
	} else {
		query += " TO PUBLIC"
	}

	// Add USING clause
	if policy.Using != "" {
		query += fmt.Sprintf(" USING (%s)", policy.Using)
	}

	// Add WITH CHECK clause
	if policy.WithCheck != "" {
		query += fmt.Sprintf(" WITH CHECK (%s)", policy.WithCheck)
	}

	_, err := c.db.ExecContext(ctx, query)
	return errors.Wrap(err, "failed to create RLS policy")
}

// UpdateRLSPolicy updates an existing policy by dropping and recreating it.
func (c *Client) UpdateRLSPolicy(ctx context.Context, schema, table string, policy *RLSPolicy) error {
	// Drop existing policy
	if err := c.DeleteRLSPolicy(ctx, schema, table, policy.Name); err != nil {
		return errors.Wrap(err, "failed to drop existing policy")
	}

	// Create new policy
	return c.CreateRLSPolicy(ctx, schema, table, policy)
}

// DeleteRLSPolicy drops a row-level security policy.
func (c *Client) DeleteRLSPolicy(ctx context.Context, schema, table, policyName string) error {
	query := fmt.Sprintf(
		"DROP POLICY IF EXISTS %s ON %s.%s",
		QuoteIdentifier(policyName),
		QuoteIdentifier(schema),
		QuoteIdentifier(table),
	)
	_, err := c.db.ExecContext(ctx, query)
	return errors.Wrap(err, "failed to drop RLS policy")
}

// ApplyRLS applies the complete RLS configuration to a table.
func (c *Client) ApplyRLS(ctx context.Context, params *RLSParams) error {
	tableSpec := fmt.Sprintf("%s.%s", QuoteIdentifier(params.Schema), QuoteIdentifier(params.Table))

	// Enable/disable RLS
	if params.Enabled {
		if err := c.EnableRLS(ctx, params.Schema, params.Table, params.ForceRowLevelSecurity); err != nil {
			return err
		}
	} else {
		if err := c.DisableRLS(ctx, params.Schema, params.Table); err != nil {
			return err
		}
	}

	// Get current policies
	obs, err := c.ObserveRLS(ctx, params.Schema, params.Table)
	if err != nil {
		return errors.Wrap(err, "failed to observe current RLS state")
	}

	// Build map of desired policies
	desiredPolicies := make(map[string]*RLSPolicy)
	for i := range params.Policies {
		desiredPolicies[params.Policies[i].Name] = &params.Policies[i]
	}

	// Build map of existing policies
	existingPolicies := make(map[string]bool)
	for _, p := range obs.Policies {
		existingPolicies[p.Name] = true
	}

	// Delete policies that shouldn't exist
	for _, p := range obs.Policies {
		if _, desired := desiredPolicies[p.Name]; !desired {
			if err := c.DeleteRLSPolicy(ctx, params.Schema, params.Table, p.Name); err != nil {
				return errors.Wrapf(err, "failed to delete policy %s", p.Name)
			}
		}
	}

	// Create or update policies
	for _, policy := range params.Policies {
		if existingPolicies[policy.Name] {
			// Update existing policy
			if err := c.UpdateRLSPolicy(ctx, params.Schema, params.Table, &policy); err != nil {
				return errors.Wrapf(err, "failed to update policy %s", policy.Name)
			}
		} else {
			// Create new policy
			if err := c.CreateRLSPolicy(ctx, params.Schema, params.Table, &policy); err != nil {
				return errors.Wrapf(err, "failed to create policy %s", policy.Name)
			}
		}
	}

	_ = tableSpec // Suppress unused variable warning
	return nil
}
