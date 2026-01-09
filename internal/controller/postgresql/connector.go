// Package postgresql contains controllers for PostgreSQL resources.
package postgresql

import (
	"context"
	"strconv"
	"strings"

	"github.com/crossplane/crossplane-runtime/pkg/resource"
	"github.com/pkg/errors"
	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/types"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/crossplane-contrib/provider-postgresql/apis/v1alpha1"
	"github.com/crossplane-contrib/provider-postgresql/internal/clients/postgresql"
)

// Error strings.
const (
	errGetProviderConfig = "cannot get ProviderConfig"
	errGetCredentials    = "cannot get credentials secret"
	errNewClient         = "cannot create PostgreSQL client"
	errMissingHost       = "connection secret missing 'host' key"
	errMissingUsername   = "connection secret missing 'username' key"
	errMissingPassword   = "connection secret missing 'password' key"
)

// Connector creates PostgreSQL clients from managed resources.
type Connector struct {
	kube client.Client
}

// NewConnector creates a new Connector.
func NewConnector(kube client.Client) *Connector {
	return &Connector{kube: kube}
}

// Connect creates a PostgreSQL client for the given managed resource.
func (c *Connector) Connect(ctx context.Context, mg resource.Managed) (*postgresql.Client, error) {
	// Get ProviderConfig reference
	pcRef := mg.GetProviderConfigReference()
	if pcRef == nil {
		return nil, errors.New("no providerConfigRef specified")
	}

	// Get ProviderConfig
	pc := &v1alpha1.ProviderConfig{}
	if err := c.kube.Get(ctx, types.NamespacedName{Name: pcRef.Name}, pc); err != nil {
		return nil, errors.Wrap(err, errGetProviderConfig)
	}

	// Get credentials secret
	if pc.Spec.Credentials.ConnectionSecretRef == nil {
		return nil, errors.New("providerConfig has no connectionSecretRef")
	}

	secret := &corev1.Secret{}
	secretRef := pc.Spec.Credentials.ConnectionSecretRef
	if err := c.kube.Get(ctx, types.NamespacedName{
		Namespace: secretRef.Namespace,
		Name:      secretRef.Name,
	}, secret); err != nil {
		return nil, errors.Wrap(err, errGetCredentials)
	}

	// Build config from secret
	config, err := buildConfig(secret, pc)
	if err != nil {
		return nil, err
	}

	// Create client
	client, err := postgresql.NewClient(config)
	if err != nil {
		return nil, errors.Wrap(err, errNewClient)
	}

	return client, nil
}

// ConnectToDatabase creates a PostgreSQL client connected to a specific database.
func (c *Connector) ConnectToDatabase(ctx context.Context, mg resource.Managed, database string) (*postgresql.Client, error) {
	// Get base client first
	client, err := c.Connect(ctx, mg)
	if err != nil {
		return nil, err
	}
	defer client.Close()

	// Create new client for specific database
	return client.WithDatabase(database)
}

// buildConfig builds a PostgreSQL config from a secret and ProviderConfig.
func buildConfig(secret *corev1.Secret, pc *v1alpha1.ProviderConfig) (*postgresql.Config, error) {
	host := strings.TrimSpace(string(secret.Data["host"]))
	if host == "" {
		return nil, errors.New(errMissingHost)
	}

	username := strings.TrimSpace(string(secret.Data["username"]))
	if username == "" {
		return nil, errors.New(errMissingUsername)
	}

	password := string(secret.Data["password"])
	if password == "" {
		return nil, errors.New(errMissingPassword)
	}

	port := 5432
	if portStr := strings.TrimSpace(string(secret.Data["port"])); portStr != "" {
		var err error
		port, err = strconv.Atoi(portStr)
		if err != nil {
			return nil, errors.Wrap(err, "invalid port number")
		}
	}

	database := pc.Spec.DefaultDatabase
	if database == "" {
		database = "postgres"
	}
	// Allow secret to override default database
	if dbFromSecret := strings.TrimSpace(string(secret.Data["database"])); dbFromSecret != "" {
		database = dbFromSecret
	}

	sslMode := pc.Spec.SSLMode
	if sslMode == "" {
		sslMode = "require"
	}

	return &postgresql.Config{
		Host:            host,
		Port:            port,
		User:            username,
		Password:        password,
		Database:        database,
		SSLMode:         sslMode,
		ConnectTimeout:  pc.Spec.ConnectTimeout,
		ApplicationName: "provider-postgresql",
	}, nil
}
