# provider-postgresql

A feature-rich Crossplane provider for managing PostgreSQL database resources.

## Overview

`provider-postgresql` is a Crossplane provider that enables declarative management of PostgreSQL database objects using Kubernetes Custom Resources. Unlike generic SQL providers, this is specifically designed for PostgreSQL, supporting advanced features like schema-level grants, default privileges, row-level security, and logical replication.

## Features

- **Database Management**: Create and manage databases with full configuration options (encoding, collation, templates, connection limits)
- **Role Management**: Comprehensive role/user management with all PostgreSQL options (login, privileges, password expiration, connection limits, role membership)
- **Schema Management**: Create and manage schemas with ownership control
- **Grant Management**: Fine-grained privilege management including:
  - Database-level grants (CONNECT, CREATE, TEMPORARY)
  - Schema-level grants (USAGE, CREATE)
  - Table-level grants (SELECT, INSERT, UPDATE, DELETE, TRUNCATE, REFERENCES, TRIGGER)
  - Column-level grants
  - Sequence-level grants (USAGE, SELECT, UPDATE)
  - Function-level grants (EXECUTE)
  - Type-level grants (USAGE)
- **Default Privileges**: Configure privileges for future objects using ALTER DEFAULT PRIVILEGES
- **Extension Management**: Install and manage PostgreSQL extensions
- **Logical Replication**:
  - Publications for publishing changes
  - Subscriptions for subscribing to changes
- **Row-Level Security**: Configure RLS policies for fine-grained access control

## Supported Resources

| Resource | API Version | Description |
|----------|-------------|-------------|
| ProviderConfig | v1alpha1 | Connection configuration |
| Database | v1alpha1 | PostgreSQL database |
| Role | v1alpha1 | PostgreSQL role/user |
| Schema | v1alpha1 | PostgreSQL schema |
| Grant | v1alpha1 | Privilege grants |
| DefaultPrivileges | v1alpha1 | Default privileges |
| Extension | v1alpha1 | PostgreSQL extension |
| Publication | v1alpha1 | Logical replication publication |
| Subscription | v1alpha1 | Logical replication subscription |
| RowLevelSecurity | v1alpha1 | Row-level security policies |

## Requirements

- PostgreSQL 14 or later
- Kubernetes 1.21+
- Crossplane 1.14+

## Installation

### Install the Provider

```bash
kubectl crossplane install provider crossplane/provider-postgresql:latest
```

### Configure the Provider

1. Create a secret with PostgreSQL credentials:

```yaml
apiVersion: v1
kind: Secret
metadata:
  name: postgresql-creds
  namespace: crossplane-system
type: Opaque
stringData:
  host: "your-postgresql-host"
  port: "5432"
  username: "postgres"
  password: "your-password"
```

2. Create a ProviderConfig:

```yaml
apiVersion: postgresql.crossplane.io/v1alpha1
kind: ProviderConfig
metadata:
  name: default
spec:
  credentials:
    source: PostgreSQLConnectionSecret
    connectionSecretRef:
      namespace: crossplane-system
      name: postgresql-creds
  sslMode: require
```

## Quick Start

### Create a Database

```yaml
apiVersion: postgresql.crossplane.io/v1alpha1
kind: Database
metadata:
  name: myapp
spec:
  forProvider:
    name: myapp_production
    encoding: UTF8
  providerConfigRef:
    name: default
```

### Create a Role

```yaml
apiVersion: postgresql.crossplane.io/v1alpha1
kind: Role
metadata:
  name: myapp-user
spec:
  forProvider:
    name: myapp_user
    login: true
    passwordSecretRef:
      namespace: default
      name: myapp-password
      key: password
  providerConfigRef:
    name: default
```

### Grant Schema Privileges

```yaml
apiVersion: postgresql.crossplane.io/v1alpha1
kind: Grant
metadata:
  name: myapp-schema-grant
spec:
  forProvider:
    role: myapp_user
    database: myapp_production
    privileges:
      schema:
        name: public
        privileges:
          - USAGE
          - CREATE
  providerConfigRef:
    name: default
```

## Examples

See the [examples](./examples) directory for comprehensive examples:

- [providerconfig.yaml](./examples/providerconfig.yaml) - Provider configuration
- [database.yaml](./examples/database.yaml) - Database examples
- [role.yaml](./examples/role.yaml) - Role/user examples
- [schema.yaml](./examples/schema.yaml) - Schema examples
- [grant.yaml](./examples/grant.yaml) - Various grant examples
- [defaultprivileges.yaml](./examples/defaultprivileges.yaml) - Default privileges
- [extension.yaml](./examples/extension.yaml) - Extension management
- [publication.yaml](./examples/publication.yaml) - Logical replication publications
- [subscription.yaml](./examples/subscription.yaml) - Logical replication subscriptions
- [rowlevelsecurity.yaml](./examples/rowlevelsecurity.yaml) - Row-level security policies
- [complete-setup.yaml](./examples/complete-setup.yaml) - Complete multi-tenant SaaS setup

## Development

### Prerequisites

- Go 1.22+
- Docker
- kubectl
- A Kubernetes cluster (kind, minikube, or remote)

### Building

```bash
# Build the provider
make build

# Run tests
make test

# Generate CRDs
make manifests

# Build Docker image
make docker-build
```

### Running Locally

```bash
# Run the provider locally (requires kubeconfig)
make run
```

## Comparison with provider-sql

| Feature | provider-sql | provider-postgresql |
|---------|--------------|---------------------|
| Database | Yes | Yes |
| Role | Yes | Yes (enhanced) |
| Schema | No | Yes |
| Grant (database) | Yes | Yes |
| Grant (schema) | No | Yes |
| Grant (table) | Yes | Yes (enhanced) |
| Grant (column) | No | Yes |
| Grant (sequence) | No | Yes |
| Grant (function) | No | Yes |
| Grant (type) | No | Yes |
| Default Privileges | No | Yes |
| Extension | Yes | Yes (enhanced) |
| Publication | No | Yes |
| Subscription | No | Yes |
| Row-Level Security | No | Yes |
| PostgreSQL-specific | Limited | Full |

## Security

- All credentials are stored in Kubernetes Secrets
- SQL injection prevention using parameterized queries and proper identifier quoting
- SSL/TLS connection support with configurable SSL modes
- No credentials are logged or exposed in resource status

## License

Apache 2.0 - See [LICENSE](./LICENSE) for more information.

## Contributing

Contributions are welcome! Please read our [contributing guidelines](./CONTRIBUTING.md) before submitting pull requests.
