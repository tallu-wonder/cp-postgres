package v1alpha1

import (
	xpv1 "github.com/crossplane/crossplane-runtime/apis/common/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// ProviderConfigSpec defines the configuration for the PostgreSQL provider.
type ProviderConfigSpec struct {
	// Credentials specifies how to authenticate to the PostgreSQL server.
	Credentials ProviderCredentials `json:"credentials"`

	// SSLMode specifies the SSL connection mode.
	// Valid values are: disable, allow, prefer, require, verify-ca, verify-full.
	// Defaults to "require".
	// +kubebuilder:validation:Enum=disable;allow;prefer;require;verify-ca;verify-full
	// +kubebuilder:default=require
	// +optional
	SSLMode string `json:"sslMode,omitempty"`

	// ConnectTimeout specifies the maximum wait for connection in seconds.
	// Zero or not specified means wait indefinitely.
	// +kubebuilder:validation:Minimum=0
	// +kubebuilder:default=10
	// +optional
	ConnectTimeout int `json:"connectTimeout,omitempty"`

	// DefaultDatabase specifies the database to connect to when not specified
	// in the managed resource. Defaults to "postgres".
	// +kubebuilder:default=postgres
	// +optional
	DefaultDatabase string `json:"defaultDatabase,omitempty"`
}

// ProviderCredentials specifies the credentials to authenticate to PostgreSQL.
type ProviderCredentials struct {
	// Source of the credentials.
	// +kubebuilder:validation:Enum=PostgreSQLConnectionSecret
	Source xpv1.CredentialsSource `json:"source"`

	// ConnectionSecretRef references a Kubernetes secret containing the
	// PostgreSQL connection credentials.
	// Required when source is PostgreSQLConnectionSecret.
	// The secret must contain the following keys:
	// - host: PostgreSQL server hostname
	// - port: PostgreSQL server port (optional, defaults to 5432)
	// - username: PostgreSQL username
	// - password: PostgreSQL password
	// - database: Default database (optional, can be overridden by DefaultDatabase)
	// +optional
	ConnectionSecretRef *xpv1.SecretReference `json:"connectionSecretRef,omitempty"`
}

// ProviderConfigStatus represents the status of a ProviderConfig.
type ProviderConfigStatus struct {
	xpv1.ProviderConfigStatus `json:",inline"`
}

// +kubebuilder:object:root=true
// +kubebuilder:subresource:status
// +kubebuilder:storageversion
// +kubebuilder:printcolumn:name="AGE",type="date",JSONPath=".metadata.creationTimestamp"
// +kubebuilder:printcolumn:name="SECRET-NAME",type="string",JSONPath=".spec.credentials.connectionSecretRef.name",priority=1
// +kubebuilder:resource:scope=Cluster,categories={crossplane,provider,postgresql}

// ProviderConfig configures a PostgreSQL provider.
type ProviderConfig struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	Spec   ProviderConfigSpec   `json:"spec"`
	Status ProviderConfigStatus `json:"status,omitempty"`
}

// +kubebuilder:object:root=true

// ProviderConfigList contains a list of ProviderConfig.
type ProviderConfigList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []ProviderConfig `json:"items"`
}

// +kubebuilder:object:root=true
// +kubebuilder:storageversion
// +kubebuilder:printcolumn:name="AGE",type="date",JSONPath=".metadata.creationTimestamp"
// +kubebuilder:resource:scope=Cluster,categories={crossplane,provider,postgresql}

// ProviderConfigUsage indicates that a resource is using a ProviderConfig.
type ProviderConfigUsage struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	xpv1.ProviderConfigUsage `json:",inline"`
}

// +kubebuilder:object:root=true

// ProviderConfigUsageList contains a list of ProviderConfigUsage.
type ProviderConfigUsageList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []ProviderConfigUsage `json:"items"`
}

// GetStoreConfig returns the store config of the ProviderConfig.
func (p *ProviderConfig) GetStoreConfig() *xpv1.Reference {
	return nil
}
