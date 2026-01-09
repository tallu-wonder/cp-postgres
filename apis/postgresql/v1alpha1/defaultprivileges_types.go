package v1alpha1

import (
	xpv1 "github.com/crossplane/crossplane-runtime/apis/common/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// DefaultPrivilegesObjectType specifies the type of object for default privileges.
// +kubebuilder:validation:Enum=TABLES;SEQUENCES;FUNCTIONS;TYPES;SCHEMAS
type DefaultPrivilegesObjectType string

const (
	// DefaultPrivilegesObjectTypeTables sets default privileges for tables.
	DefaultPrivilegesObjectTypeTables DefaultPrivilegesObjectType = "TABLES"
	// DefaultPrivilegesObjectTypeSequences sets default privileges for sequences.
	DefaultPrivilegesObjectTypeSequences DefaultPrivilegesObjectType = "SEQUENCES"
	// DefaultPrivilegesObjectTypeFunctions sets default privileges for functions.
	DefaultPrivilegesObjectTypeFunctions DefaultPrivilegesObjectType = "FUNCTIONS"
	// DefaultPrivilegesObjectTypeTypes sets default privileges for types.
	DefaultPrivilegesObjectTypeTypes DefaultPrivilegesObjectType = "TYPES"
	// DefaultPrivilegesObjectTypeSchemas sets default privileges for schemas.
	DefaultPrivilegesObjectTypeSchemas DefaultPrivilegesObjectType = "SCHEMAS"
)

// DefaultPrivilegesParameters defines the desired state of PostgreSQL default privileges.
type DefaultPrivilegesParameters struct {
	// Database is the name of the database.
	// +kubebuilder:validation:Required
	Database string `json:"database"`

	// Owner is the role whose objects will have default privileges applied.
	// If not specified, defaults to the current user.
	// +optional
	Owner string `json:"owner,omitempty"`

	// Schema is the schema in which default privileges apply.
	// If not specified, applies to all schemas.
	// +optional
	Schema string `json:"schema,omitempty"`

	// Role is the role to grant default privileges to.
	// Either Role or Roles must be specified.
	// +optional
	Role string `json:"role,omitempty"`

	// Roles is a list of roles to grant default privileges to.
	// Either Role or Roles must be specified.
	// +optional
	Roles []string `json:"roles,omitempty"`

	// ObjectType specifies the type of object for which to set default privileges.
	// +kubebuilder:validation:Required
	ObjectType DefaultPrivilegesObjectType `json:"objectType"`

	// Privileges is the list of privileges to grant.
	// Valid values depend on the ObjectType:
	// - TABLES: SELECT, INSERT, UPDATE, DELETE, TRUNCATE, REFERENCES, TRIGGER, ALL
	// - SEQUENCES: USAGE, SELECT, UPDATE, ALL
	// - FUNCTIONS: EXECUTE, ALL
	// - TYPES: USAGE, ALL
	// - SCHEMAS: USAGE, CREATE, ALL
	// +kubebuilder:validation:MinItems=1
	Privileges []string `json:"privileges"`

	// WithGrantOption allows the grantee to grant these privileges to others.
	// +kubebuilder:default=false
	// +optional
	WithGrantOption *bool `json:"withGrantOption,omitempty"`
}

// DefaultPrivilegesObservation represents the observed state.
type DefaultPrivilegesObservation struct {
	// Applied indicates whether the default privileges have been applied.
	Applied bool `json:"applied,omitempty"`
}

// DefaultPrivilegesSpec defines the desired state of DefaultPrivileges.
type DefaultPrivilegesSpec struct {
	xpv1.ResourceSpec `json:",inline"`
	ForProvider       DefaultPrivilegesParameters `json:"forProvider"`
}

// DefaultPrivilegesStatus represents the observed state of DefaultPrivileges.
type DefaultPrivilegesStatus struct {
	xpv1.ResourceStatus `json:",inline"`
	AtProvider          DefaultPrivilegesObservation `json:"atProvider,omitempty"`
}

// +kubebuilder:object:root=true
// +kubebuilder:subresource:status
// +kubebuilder:storageversion
// +kubebuilder:printcolumn:name="READY",type="string",JSONPath=".status.conditions[?(@.type=='Ready')].status"
// +kubebuilder:printcolumn:name="SYNCED",type="string",JSONPath=".status.conditions[?(@.type=='Synced')].status"
// +kubebuilder:printcolumn:name="DATABASE",type="string",JSONPath=".spec.forProvider.database"
// +kubebuilder:printcolumn:name="OBJECT-TYPE",type="string",JSONPath=".spec.forProvider.objectType"
// +kubebuilder:printcolumn:name="AGE",type="date",JSONPath=".metadata.creationTimestamp"
// +kubebuilder:resource:scope=Cluster,categories={crossplane,managed,postgresql}

// DefaultPrivileges is the Schema for the DefaultPrivileges API.
// Manages PostgreSQL ALTER DEFAULT PRIVILEGES.
type DefaultPrivileges struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	Spec   DefaultPrivilegesSpec   `json:"spec"`
	Status DefaultPrivilegesStatus `json:"status,omitempty"`
}

// +kubebuilder:object:root=true

// DefaultPrivilegesList contains a list of DefaultPrivileges resources.
type DefaultPrivilegesList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []DefaultPrivileges `json:"items"`
}

// GetRoles returns the list of roles for this default privilege grant.
func (d *DefaultPrivileges) GetRoles() []string {
	if d.Spec.ForProvider.Role != "" {
		return []string{d.Spec.ForProvider.Role}
	}
	return d.Spec.ForProvider.Roles
}
