package v1alpha1

import (
	xpv1 "github.com/crossplane/crossplane-runtime/apis/common/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// DatabaseParameters defines the desired state of a PostgreSQL database.
type DatabaseParameters struct {
	// Name is the name of the database. If not specified, the metadata.name
	// will be used.
	// +optional
	Name string `json:"name,omitempty"`

	// Owner is the role name of the user who will own the new database.
	// Defaults to the user executing the command.
	// +optional
	Owner string `json:"owner,omitempty"`

	// Encoding is the character set encoding to use in the new database.
	// Defaults to UTF8.
	// +kubebuilder:default=UTF8
	// +optional
	Encoding string `json:"encoding,omitempty"`

	// LcCollate is the collation order (LC_COLLATE) to use in the new database.
	// +optional
	LcCollate string `json:"lcCollate,omitempty"`

	// LcCtype is the character classification (LC_CTYPE) to use in the new database.
	// +optional
	LcCtype string `json:"lcCtype,omitempty"`

	// Tablespace is the name of the tablespace that will be associated with the
	// new database. Defaults to the template database's tablespace.
	// +optional
	Tablespace string `json:"tablespace,omitempty"`

	// Template is the name of the template from which to create the new database.
	// Defaults to template1.
	// +kubebuilder:default=template1
	// +optional
	Template string `json:"template,omitempty"`

	// ConnectionLimit specifies how many concurrent connections can be made to
	// this database. -1 (the default) means no limit.
	// +kubebuilder:validation:Minimum=-1
	// +kubebuilder:default=-1
	// +optional
	ConnectionLimit *int `json:"connectionLimit,omitempty"`

	// IsTemplate determines if this database is a template database.
	// If true, the database can be cloned by any user with CREATEDB privileges.
	// +kubebuilder:default=false
	// +optional
	IsTemplate *bool `json:"isTemplate,omitempty"`

	// AllowConnections determines if connections to this database are allowed.
	// If false, no one can connect to the database.
	// +kubebuilder:default=true
	// +optional
	AllowConnections *bool `json:"allowConnections,omitempty"`
}

// DatabaseObservation represents the observed state of a PostgreSQL database.
type DatabaseObservation struct {
	// OID is the PostgreSQL object identifier of the database.
	OID int64 `json:"oid,omitempty"`

	// Size is the size of the database in bytes.
	Size int64 `json:"size,omitempty"`

	// Owner is the actual owner of the database.
	Owner string `json:"owner,omitempty"`

	// Encoding is the actual encoding of the database.
	Encoding string `json:"encoding,omitempty"`

	// LcCollate is the actual collation of the database.
	LcCollate string `json:"lcCollate,omitempty"`

	// LcCtype is the actual character type of the database.
	LcCtype string `json:"lcCtype,omitempty"`

	// Tablespace is the actual tablespace of the database.
	Tablespace string `json:"tablespace,omitempty"`

	// ConnectionLimit is the actual connection limit.
	ConnectionLimit int `json:"connectionLimit,omitempty"`

	// IsTemplate indicates if this is a template database.
	IsTemplate bool `json:"isTemplate,omitempty"`

	// AllowConnections indicates if connections are allowed.
	AllowConnections bool `json:"allowConnections,omitempty"`
}

// DatabaseSpec defines the desired state of a Database.
type DatabaseSpec struct {
	xpv1.ResourceSpec `json:",inline"`
	ForProvider       DatabaseParameters `json:"forProvider"`
}

// DatabaseStatus represents the observed state of a Database.
type DatabaseStatus struct {
	xpv1.ResourceStatus `json:",inline"`
	AtProvider          DatabaseObservation `json:"atProvider,omitempty"`
}

// +kubebuilder:object:root=true
// +kubebuilder:subresource:status
// +kubebuilder:storageversion
// +kubebuilder:printcolumn:name="READY",type="string",JSONPath=".status.conditions[?(@.type=='Ready')].status"
// +kubebuilder:printcolumn:name="SYNCED",type="string",JSONPath=".status.conditions[?(@.type=='Synced')].status"
// +kubebuilder:printcolumn:name="EXTERNAL-NAME",type="string",JSONPath=".metadata.annotations.crossplane\\.io/external-name"
// +kubebuilder:printcolumn:name="AGE",type="date",JSONPath=".metadata.creationTimestamp"
// +kubebuilder:resource:scope=Cluster,categories={crossplane,managed,postgresql}

// Database is the Schema for the Database API. Manages a PostgreSQL database.
type Database struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	Spec   DatabaseSpec   `json:"spec"`
	Status DatabaseStatus `json:"status,omitempty"`
}

// +kubebuilder:object:root=true

// DatabaseList contains a list of Database resources.
type DatabaseList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []Database `json:"items"`
}

// GetName returns the database name, preferring spec.forProvider.name over metadata.name.
func (d *Database) GetName() string {
	if d.Spec.ForProvider.Name != "" {
		return d.Spec.ForProvider.Name
	}
	return d.Name
}
