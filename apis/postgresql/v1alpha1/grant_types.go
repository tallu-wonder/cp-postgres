package v1alpha1

import (
	xpv1 "github.com/crossplane/crossplane-runtime/apis/common/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// DatabasePrivileges specifies privileges to grant on a database.
type DatabasePrivileges struct {
	// Privileges is the list of database privileges to grant.
	// Valid values: CONNECT, CREATE, TEMPORARY, TEMP, ALL
	// +kubebuilder:validation:MinItems=1
	Privileges []string `json:"privileges"`
}

// SchemaPrivileges specifies privileges to grant on a schema.
type SchemaPrivileges struct {
	// Name is the name of the schema.
	// +kubebuilder:validation:Required
	Name string `json:"name"`

	// Privileges is the list of schema privileges to grant.
	// Valid values: USAGE, CREATE, ALL
	// +kubebuilder:validation:MinItems=1
	Privileges []string `json:"privileges"`
}

// ColumnGrant specifies column-level privileges.
type ColumnGrant struct {
	// Table is the name of the table containing the columns.
	// +kubebuilder:validation:Required
	Table string `json:"table"`

	// Columns is the list of columns to grant privileges on.
	// +kubebuilder:validation:MinItems=1
	Columns []string `json:"columns"`

	// Privileges is the list of column privileges to grant.
	// Valid values: SELECT, INSERT, UPDATE, REFERENCES
	// +kubebuilder:validation:MinItems=1
	Privileges []string `json:"privileges"`
}

// TablePrivileges specifies privileges to grant on tables.
type TablePrivileges struct {
	// Schema is the name of the schema containing the tables.
	// +kubebuilder:validation:Required
	Schema string `json:"schema"`

	// Tables is the list of specific tables to grant privileges on.
	// Either Tables or AllTables must be specified, but not both.
	// +optional
	Tables []string `json:"tables,omitempty"`

	// AllTables grants privileges on all tables in the schema.
	// +optional
	AllTables *bool `json:"allTables,omitempty"`

	// Privileges is the list of table privileges to grant.
	// Valid values: SELECT, INSERT, UPDATE, DELETE, TRUNCATE, REFERENCES, TRIGGER, ALL
	// +kubebuilder:validation:MinItems=1
	Privileges []string `json:"privileges"`

	// Columns specifies column-level grants within the tables.
	// +optional
	Columns []ColumnGrant `json:"columns,omitempty"`
}

// SequencePrivileges specifies privileges to grant on sequences.
type SequencePrivileges struct {
	// Schema is the name of the schema containing the sequences.
	// +kubebuilder:validation:Required
	Schema string `json:"schema"`

	// Sequences is the list of specific sequences to grant privileges on.
	// Either Sequences or AllSequences must be specified, but not both.
	// +optional
	Sequences []string `json:"sequences,omitempty"`

	// AllSequences grants privileges on all sequences in the schema.
	// +optional
	AllSequences *bool `json:"allSequences,omitempty"`

	// Privileges is the list of sequence privileges to grant.
	// Valid values: USAGE, SELECT, UPDATE, ALL
	// +kubebuilder:validation:MinItems=1
	Privileges []string `json:"privileges"`
}

// FunctionReference identifies a specific function.
type FunctionReference struct {
	// Name is the name of the function.
	// +kubebuilder:validation:Required
	Name string `json:"name"`

	// ArgTypes is the list of argument types for function overload resolution.
	// If empty, matches any function with the given name.
	// +optional
	ArgTypes []string `json:"argTypes,omitempty"`
}

// FunctionPrivileges specifies privileges to grant on functions.
type FunctionPrivileges struct {
	// Schema is the name of the schema containing the functions.
	// +kubebuilder:validation:Required
	Schema string `json:"schema"`

	// Functions is the list of specific functions to grant privileges on.
	// Either Functions or AllFunctions must be specified, but not both.
	// +optional
	Functions []FunctionReference `json:"functions,omitempty"`

	// AllFunctions grants privileges on all functions in the schema.
	// +optional
	AllFunctions *bool `json:"allFunctions,omitempty"`

	// Privileges is the list of function privileges to grant.
	// Valid values: EXECUTE, ALL
	// +kubebuilder:validation:MinItems=1
	Privileges []string `json:"privileges"`
}

// TypePrivileges specifies privileges to grant on types.
type TypePrivileges struct {
	// Schema is the name of the schema containing the types.
	// +kubebuilder:validation:Required
	Schema string `json:"schema"`

	// Types is the list of specific types to grant privileges on.
	// Either Types or AllTypes must be specified, but not both.
	// +optional
	Types []string `json:"types,omitempty"`

	// AllTypes grants privileges on all types in the schema.
	// +optional
	AllTypes *bool `json:"allTypes,omitempty"`

	// Privileges is the list of type privileges to grant.
	// Valid values: USAGE, ALL
	// +kubebuilder:validation:MinItems=1
	Privileges []string `json:"privileges"`
}

// Privileges encapsulates all types of privileges that can be granted.
type Privileges struct {
	// Database specifies database-level privileges.
	// +optional
	Database *DatabasePrivileges `json:"database,omitempty"`

	// Schema specifies schema-level privileges.
	// +optional
	Schema *SchemaPrivileges `json:"schema,omitempty"`

	// Tables specifies table-level privileges.
	// +optional
	Tables *TablePrivileges `json:"tables,omitempty"`

	// Sequences specifies sequence-level privileges.
	// +optional
	Sequences *SequencePrivileges `json:"sequences,omitempty"`

	// Functions specifies function-level privileges.
	// +optional
	Functions *FunctionPrivileges `json:"functions,omitempty"`

	// Types specifies type-level privileges.
	// +optional
	Types *TypePrivileges `json:"types,omitempty"`
}

// GrantParameters defines the desired state of a PostgreSQL grant.
type GrantParameters struct {
	// Role is the name of the role to grant privileges to.
	// Either Role or Roles must be specified, but not both.
	// +optional
	Role string `json:"role,omitempty"`

	// Roles is a list of roles to grant privileges to.
	// Either Role or Roles must be specified, but not both.
	// +optional
	Roles []string `json:"roles,omitempty"`

	// Database is the name of the database context for the grant.
	// Required for schema, table, sequence, function, and type privileges.
	// +optional
	Database string `json:"database,omitempty"`

	// Privileges specifies what privileges to grant.
	// +kubebuilder:validation:Required
	Privileges Privileges `json:"privileges"`

	// WithGrantOption allows the grantee to grant these privileges to others.
	// +kubebuilder:default=false
	// +optional
	WithGrantOption *bool `json:"withGrantOption,omitempty"`
}

// GrantObservation represents the observed state of a PostgreSQL grant.
type GrantObservation struct {
	// GrantedPrivileges lists the privileges that have been granted.
	GrantedPrivileges []string `json:"grantedPrivileges,omitempty"`
}

// GrantSpec defines the desired state of a Grant.
type GrantSpec struct {
	xpv1.ResourceSpec `json:",inline"`
	ForProvider       GrantParameters `json:"forProvider"`
}

// GrantStatus represents the observed state of a Grant.
type GrantStatus struct {
	xpv1.ResourceStatus `json:",inline"`
	AtProvider          GrantObservation `json:"atProvider,omitempty"`
}

// +kubebuilder:object:root=true
// +kubebuilder:subresource:status
// +kubebuilder:storageversion
// +kubebuilder:printcolumn:name="READY",type="string",JSONPath=".status.conditions[?(@.type=='Ready')].status"
// +kubebuilder:printcolumn:name="SYNCED",type="string",JSONPath=".status.conditions[?(@.type=='Synced')].status"
// +kubebuilder:printcolumn:name="EXTERNAL-NAME",type="string",JSONPath=".metadata.annotations.crossplane\\.io/external-name"
// +kubebuilder:printcolumn:name="AGE",type="date",JSONPath=".metadata.creationTimestamp"
// +kubebuilder:resource:scope=Cluster,categories={crossplane,managed,postgresql}

// Grant is the Schema for the Grant API. Manages PostgreSQL privileges/grants.
type Grant struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	Spec   GrantSpec   `json:"spec"`
	Status GrantStatus `json:"status,omitempty"`
}

// +kubebuilder:object:root=true

// GrantList contains a list of Grant resources.
type GrantList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []Grant `json:"items"`
}

// GetRoles returns the list of roles for this grant.
func (g *Grant) GetRoles() []string {
	if g.Spec.ForProvider.Role != "" {
		return []string{g.Spec.ForProvider.Role}
	}
	return g.Spec.ForProvider.Roles
}
