package v1alpha1

import (
	xpv1 "github.com/crossplane/crossplane-runtime/apis/common/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// RoleParameters defines the desired state of a PostgreSQL role.
type RoleParameters struct {
	// Name is the name of the role. If not specified, the metadata.name will be used.
	// +optional
	Name string `json:"name,omitempty"`

	// PasswordSecretRef references a Kubernetes secret containing the password.
	// The secret must contain a key with the password value.
	// +optional
	PasswordSecretRef *xpv1.SecretKeySelector `json:"passwordSecretRef,omitempty"`

	// Login determines whether a role is allowed to log in.
	// A role having the LOGIN attribute can be thought of as a user.
	// +kubebuilder:default=false
	// +optional
	Login *bool `json:"login,omitempty"`

	// Superuser determines if the role has superuser privileges.
	// Superusers can override all access restrictions.
	// +kubebuilder:default=false
	// +optional
	Superuser *bool `json:"superuser,omitempty"`

	// CreateDb determines if the role can create databases.
	// +kubebuilder:default=false
	// +optional
	CreateDb *bool `json:"createDb,omitempty"`

	// CreateRole determines if the role can create new roles.
	// +kubebuilder:default=false
	// +optional
	CreateRole *bool `json:"createRole,omitempty"`

	// Inherit determines if the role inherits privileges of roles it is a member of.
	// +kubebuilder:default=true
	// +optional
	Inherit *bool `json:"inherit,omitempty"`

	// Replication determines if the role can initiate streaming replication.
	// A role must have this attribute to connect in replication mode.
	// +kubebuilder:default=false
	// +optional
	Replication *bool `json:"replication,omitempty"`

	// BypassRls determines if the role bypasses row-level security policies.
	// +kubebuilder:default=false
	// +optional
	BypassRls *bool `json:"bypassRls,omitempty"`

	// ConnectionLimit specifies how many concurrent connections the role can make.
	// -1 (the default) means no limit.
	// +kubebuilder:validation:Minimum=-1
	// +kubebuilder:default=-1
	// +optional
	ConnectionLimit *int `json:"connectionLimit,omitempty"`

	// ValidUntil sets a date and time after which the role's password is no longer valid.
	// If omitted, the password will be valid for all time.
	// Format: RFC3339 (e.g., "2025-12-31T23:59:59Z")
	// +optional
	ValidUntil string `json:"validUntil,omitempty"`

	// Roles is a list of existing roles to be granted to this role.
	// This makes the new role a member of the listed roles.
	// +optional
	Roles []string `json:"roles,omitempty"`

	// InRoles is a list of existing roles that this role should be added to.
	// Equivalent to using GRANT for membership.
	// +optional
	InRoles []string `json:"inRoles,omitempty"`

	// ConfigurationParameters sets role-specific configuration parameters.
	// These are set using ALTER ROLE ... SET.
	// +optional
	ConfigurationParameters map[string]string `json:"configurationParameters,omitempty"`
}

// RoleObservation represents the observed state of a PostgreSQL role.
type RoleObservation struct {
	// OID is the PostgreSQL object identifier of the role.
	OID int64 `json:"oid,omitempty"`

	// Login indicates if the role can log in.
	Login bool `json:"login,omitempty"`

	// Superuser indicates if the role is a superuser.
	Superuser bool `json:"superuser,omitempty"`

	// CreateDb indicates if the role can create databases.
	CreateDb bool `json:"createDb,omitempty"`

	// CreateRole indicates if the role can create roles.
	CreateRole bool `json:"createRole,omitempty"`

	// Inherit indicates if the role inherits privileges.
	Inherit bool `json:"inherit,omitempty"`

	// Replication indicates if the role can initiate replication.
	Replication bool `json:"replication,omitempty"`

	// BypassRls indicates if the role bypasses RLS.
	BypassRls bool `json:"bypassRls,omitempty"`

	// ConnectionLimit is the current connection limit.
	ConnectionLimit int `json:"connectionLimit,omitempty"`

	// ValidUntil is the password expiration time.
	ValidUntil string `json:"validUntil,omitempty"`

	// MemberOf lists the roles this role is a member of.
	MemberOf []string `json:"memberOf,omitempty"`
}

// RoleSpec defines the desired state of a Role.
type RoleSpec struct {
	xpv1.ResourceSpec `json:",inline"`
	ForProvider       RoleParameters `json:"forProvider"`
}

// RoleStatus represents the observed state of a Role.
type RoleStatus struct {
	xpv1.ResourceStatus `json:",inline"`
	AtProvider          RoleObservation `json:"atProvider,omitempty"`
}

// +kubebuilder:object:root=true
// +kubebuilder:subresource:status
// +kubebuilder:storageversion
// +kubebuilder:printcolumn:name="READY",type="string",JSONPath=".status.conditions[?(@.type=='Ready')].status"
// +kubebuilder:printcolumn:name="SYNCED",type="string",JSONPath=".status.conditions[?(@.type=='Synced')].status"
// +kubebuilder:printcolumn:name="EXTERNAL-NAME",type="string",JSONPath=".metadata.annotations.crossplane\\.io/external-name"
// +kubebuilder:printcolumn:name="AGE",type="date",JSONPath=".metadata.creationTimestamp"
// +kubebuilder:resource:scope=Cluster,categories={crossplane,managed,postgresql}

// Role is the Schema for the Role API. Manages a PostgreSQL role/user.
type Role struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	Spec   RoleSpec   `json:"spec"`
	Status RoleStatus `json:"status,omitempty"`
}

// +kubebuilder:object:root=true

// RoleList contains a list of Role resources.
type RoleList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []Role `json:"items"`
}

// GetRoleName returns the role name, preferring spec.forProvider.name over metadata.name.
func (r *Role) GetRoleName() string {
	if r.Spec.ForProvider.Name != "" {
		return r.Spec.ForProvider.Name
	}
	return r.Name
}
