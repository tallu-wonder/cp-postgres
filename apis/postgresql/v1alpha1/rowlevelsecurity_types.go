package v1alpha1

import (
	xpv1 "github.com/crossplane/crossplane-runtime/apis/common/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// RLSPolicyCommand specifies the command type for the policy.
// +kubebuilder:validation:Enum=ALL;SELECT;INSERT;UPDATE;DELETE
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
	// Name is the name of the policy.
	// +kubebuilder:validation:Required
	Name string `json:"name"`

	// Command specifies the command type this policy applies to.
	// +kubebuilder:default=ALL
	// +optional
	Command RLSPolicyCommand `json:"command,omitempty"`

	// Roles is the list of roles to which the policy applies.
	// If empty, the policy applies to all roles.
	// +optional
	Roles []string `json:"roles,omitempty"`

	// Using is a SQL expression that returns a boolean.
	// Rows for which the expression returns true are visible in the table.
	// +optional
	Using string `json:"using,omitempty"`

	// WithCheck is a SQL expression that returns a boolean.
	// New or updated rows must satisfy this expression to be allowed.
	// +optional
	WithCheck string `json:"withCheck,omitempty"`

	// Permissive determines if this policy is permissive (OR'd with other policies)
	// or restrictive (AND'd with other policies).
	// +kubebuilder:default=true
	// +optional
	Permissive *bool `json:"permissive,omitempty"`
}

// RowLevelSecurityParameters defines the desired state of row-level security.
type RowLevelSecurityParameters struct {
	// Database is the name of the database containing the table.
	// +kubebuilder:validation:Required
	Database string `json:"database"`

	// Schema is the name of the schema containing the table.
	// +kubebuilder:default=public
	// +optional
	Schema string `json:"schema,omitempty"`

	// Table is the name of the table to enable RLS on.
	// +kubebuilder:validation:Required
	Table string `json:"table"`

	// Enabled determines if row-level security is enabled on the table.
	// +kubebuilder:default=true
	// +optional
	Enabled *bool `json:"enabled,omitempty"`

	// ForceRowLevelSecurity determines if RLS also applies to the table owner.
	// By default, table owners bypass RLS.
	// +kubebuilder:default=false
	// +optional
	ForceRowLevelSecurity *bool `json:"forceRowLevelSecurity,omitempty"`

	// Policies is the list of RLS policies to create on the table.
	// +optional
	Policies []RLSPolicy `json:"policies,omitempty"`
}

// RLSPolicyObservation represents an observed RLS policy.
type RLSPolicyObservation struct {
	// Name is the name of the policy.
	Name string `json:"name,omitempty"`

	// Command is the command type.
	Command string `json:"command,omitempty"`

	// Permissive indicates if the policy is permissive.
	Permissive bool `json:"permissive,omitempty"`

	// Roles is the list of roles the policy applies to.
	Roles []string `json:"roles,omitempty"`
}

// RowLevelSecurityObservation represents the observed state.
type RowLevelSecurityObservation struct {
	// Enabled indicates if RLS is enabled on the table.
	Enabled bool `json:"enabled,omitempty"`

	// ForceRowLevelSecurity indicates if RLS applies to the table owner.
	ForceRowLevelSecurity bool `json:"forceRowLevelSecurity,omitempty"`

	// Policies is the list of observed policies.
	Policies []RLSPolicyObservation `json:"policies,omitempty"`
}

// RowLevelSecuritySpec defines the desired state of RowLevelSecurity.
type RowLevelSecuritySpec struct {
	xpv1.ResourceSpec `json:",inline"`
	ForProvider       RowLevelSecurityParameters `json:"forProvider"`
}

// RowLevelSecurityStatus represents the observed state of RowLevelSecurity.
type RowLevelSecurityStatus struct {
	xpv1.ResourceStatus `json:",inline"`
	AtProvider          RowLevelSecurityObservation `json:"atProvider,omitempty"`
}

// +kubebuilder:object:root=true
// +kubebuilder:subresource:status
// +kubebuilder:storageversion
// +kubebuilder:printcolumn:name="READY",type="string",JSONPath=".status.conditions[?(@.type=='Ready')].status"
// +kubebuilder:printcolumn:name="SYNCED",type="string",JSONPath=".status.conditions[?(@.type=='Synced')].status"
// +kubebuilder:printcolumn:name="DATABASE",type="string",JSONPath=".spec.forProvider.database"
// +kubebuilder:printcolumn:name="TABLE",type="string",JSONPath=".spec.forProvider.table"
// +kubebuilder:printcolumn:name="ENABLED",type="boolean",JSONPath=".status.atProvider.enabled"
// +kubebuilder:printcolumn:name="AGE",type="date",JSONPath=".metadata.creationTimestamp"
// +kubebuilder:resource:scope=Cluster,categories={crossplane,managed,postgresql}

// RowLevelSecurity is the Schema for the RowLevelSecurity API.
// Manages PostgreSQL row-level security on tables.
type RowLevelSecurity struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	Spec   RowLevelSecuritySpec   `json:"spec"`
	Status RowLevelSecurityStatus `json:"status,omitempty"`
}

// +kubebuilder:object:root=true

// RowLevelSecurityList contains a list of RowLevelSecurity resources.
type RowLevelSecurityList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []RowLevelSecurity `json:"items"`
}
