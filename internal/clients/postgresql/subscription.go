package postgresql

import (
	"context"
	"database/sql"
	"fmt"
	"strings"

	"github.com/pkg/errors"
)

// SubscriptionParams holds parameters for subscription operations.
type SubscriptionParams struct {
	Name              string
	Owner             string
	ConnectionString  string
	Publications      []string
	Enabled           bool
	CreateSlot        bool
	SlotName          string
	CopyData          bool
	SynchronousCommit string
	Connect           bool
	Binary            bool
	Streaming         string
	TwoPhase          bool
	DisableOnError    bool
	DropCascade       bool
}

// SubscriptionObservation holds observed state of a subscription.
type SubscriptionObservation struct {
	OID          int64
	Owner        string
	Enabled      bool
	SlotName     string
	Publications []string
	ReceivedLSN  string
	LatestEndLSN string
	State        string
	Exists       bool
}

// ObserveSubscription gets the current state of a subscription.
func (c *Client) ObserveSubscription(ctx context.Context, name string) (*SubscriptionObservation, error) {
	query := `
		SELECT
			s.oid,
			r.rolname as owner,
			s.subenabled,
			s.subslotname,
			s.subpublications
		FROM pg_subscription s
		JOIN pg_roles r ON s.subowner = r.oid
		WHERE s.subname = $1
	`

	obs := &SubscriptionObservation{}
	var publications string
	err := c.db.QueryRowContext(ctx, query, name).Scan(
		&obs.OID,
		&obs.Owner,
		&obs.Enabled,
		&obs.SlotName,
		&publications,
	)
	if err == sql.ErrNoRows {
		return &SubscriptionObservation{Exists: false}, nil
	}
	if err != nil {
		return nil, errors.Wrap(err, "failed to observe subscription")
	}

	// Parse publications array
	publications = strings.Trim(publications, "{}")
	if publications != "" {
		obs.Publications = strings.Split(publications, ",")
	}

	// Get replication status
	statusQuery := `
		SELECT
			COALESCE(received_lsn::text, ''),
			COALESCE(latest_end_lsn::text, '')
		FROM pg_stat_subscription
		WHERE subname = $1
	`
	c.db.QueryRowContext(ctx, statusQuery, name).Scan(&obs.ReceivedLSN, &obs.LatestEndLSN)

	// Determine state
	if obs.Enabled {
		obs.State = "enabled"
	} else {
		obs.State = "disabled"
	}

	obs.Exists = true
	return obs, nil
}

// CreateSubscription creates a new subscription.
func (c *Client) CreateSubscription(ctx context.Context, params *SubscriptionParams) error {
	// Quote publication names
	quotedPubs := make([]string, len(params.Publications))
	for i, p := range params.Publications {
		quotedPubs[i] = QuoteIdentifier(p)
	}

	query := fmt.Sprintf(
		"CREATE SUBSCRIPTION %s CONNECTION %s PUBLICATION %s",
		QuoteIdentifier(params.Name),
		QuoteLiteral(params.ConnectionString),
		strings.Join(quotedPubs, ", "),
	)

	// Build WITH clause
	var withOptions []string

	if !params.Enabled {
		withOptions = append(withOptions, "enabled = false")
	}
	if !params.CreateSlot {
		withOptions = append(withOptions, "create_slot = false")
	}
	if params.SlotName != "" {
		withOptions = append(withOptions, fmt.Sprintf("slot_name = %s", QuoteLiteral(params.SlotName)))
	}
	if !params.CopyData {
		withOptions = append(withOptions, "copy_data = false")
	}
	if params.SynchronousCommit != "" && params.SynchronousCommit != "off" {
		withOptions = append(withOptions, fmt.Sprintf("synchronous_commit = %s", QuoteLiteral(params.SynchronousCommit)))
	}
	if !params.Connect {
		withOptions = append(withOptions, "connect = false")
	}
	if params.Binary {
		withOptions = append(withOptions, "binary = true")
	}
	if params.Streaming != "" && params.Streaming != "off" {
		withOptions = append(withOptions, fmt.Sprintf("streaming = %s", params.Streaming))
	}
	if params.TwoPhase {
		withOptions = append(withOptions, "two_phase = true")
	}
	if params.DisableOnError {
		withOptions = append(withOptions, "disable_on_error = true")
	}

	if len(withOptions) > 0 {
		query += " WITH (" + strings.Join(withOptions, ", ") + ")"
	}

	_, err := c.db.ExecContext(ctx, query)
	if err != nil {
		return errors.Wrap(err, "failed to create subscription")
	}

	// Set owner if specified
	if params.Owner != "" {
		ownerQuery := fmt.Sprintf(
			"ALTER SUBSCRIPTION %s OWNER TO %s",
			QuoteIdentifier(params.Name),
			QuoteIdentifier(params.Owner),
		)
		if _, err := c.db.ExecContext(ctx, ownerQuery); err != nil {
			return errors.Wrap(err, "failed to set subscription owner")
		}
	}

	return nil
}

// UpdateSubscription updates an existing subscription.
func (c *Client) UpdateSubscription(ctx context.Context, params *SubscriptionParams) error {
	// Update enabled state
	var enableQuery string
	if params.Enabled {
		enableQuery = fmt.Sprintf("ALTER SUBSCRIPTION %s ENABLE", QuoteIdentifier(params.Name))
	} else {
		enableQuery = fmt.Sprintf("ALTER SUBSCRIPTION %s DISABLE", QuoteIdentifier(params.Name))
	}
	if _, err := c.db.ExecContext(ctx, enableQuery); err != nil {
		return errors.Wrap(err, "failed to update subscription enabled state")
	}

	// Update connection if provided
	if params.ConnectionString != "" {
		connQuery := fmt.Sprintf(
			"ALTER SUBSCRIPTION %s CONNECTION %s",
			QuoteIdentifier(params.Name),
			QuoteLiteral(params.ConnectionString),
		)
		if _, err := c.db.ExecContext(ctx, connQuery); err != nil {
			return errors.Wrap(err, "failed to update subscription connection")
		}
	}

	// Update publications
	if len(params.Publications) > 0 {
		quotedPubs := make([]string, len(params.Publications))
		for i, p := range params.Publications {
			quotedPubs[i] = QuoteIdentifier(p)
		}
		pubQuery := fmt.Sprintf(
			"ALTER SUBSCRIPTION %s SET PUBLICATION %s",
			QuoteIdentifier(params.Name),
			strings.Join(quotedPubs, ", "),
		)
		if _, err := c.db.ExecContext(ctx, pubQuery); err != nil {
			return errors.Wrap(err, "failed to update subscription publications")
		}
	}

	// Update owner if specified
	if params.Owner != "" {
		ownerQuery := fmt.Sprintf(
			"ALTER SUBSCRIPTION %s OWNER TO %s",
			QuoteIdentifier(params.Name),
			QuoteIdentifier(params.Owner),
		)
		if _, err := c.db.ExecContext(ctx, ownerQuery); err != nil {
			return errors.Wrap(err, "failed to set subscription owner")
		}
	}

	return nil
}

// DeleteSubscription drops a subscription.
func (c *Client) DeleteSubscription(ctx context.Context, name string, cascade bool) error {
	// First disable the subscription
	disableQuery := fmt.Sprintf("ALTER SUBSCRIPTION %s DISABLE", QuoteIdentifier(name))
	c.db.ExecContext(ctx, disableQuery) // Ignore errors

	// Drop the subscription
	query := fmt.Sprintf("DROP SUBSCRIPTION IF EXISTS %s", QuoteIdentifier(name))
	if cascade {
		query += " CASCADE"
	}

	_, err := c.db.ExecContext(ctx, query)
	return errors.Wrap(err, "failed to drop subscription")
}
