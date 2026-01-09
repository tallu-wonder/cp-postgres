package v1alpha1

import (
	xpv1 "github.com/crossplane/crossplane-runtime/apis/common/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// PublicationTable represents a table to include in the publication.
type PublicationTable struct {
	// Schema is the schema of the table. Defaults to "public".
	// +kubebuilder:default=public
	// +optional
	Schema string `json:"schema,omitempty"`

	// Name is the name of the table.
	// +kubebuilder:validation:Required
	Name string `json:"name"`

	// Columns is the list of columns to publish. If empty, all columns are published.
	// Requires PostgreSQL 15+.
	// +optional
	Columns []string `json:"columns,omitempty"`

	// Where is a row filter expression. Only rows matching this expression are published.
	// Requires PostgreSQL 15+.
	// +optional
	Where string `json:"where,omitempty"`
}

// PublishOperations specifies which operations to publish.
type PublishOperations struct {
	// Insert publishes INSERT operations.
	// +kubebuilder:default=true
	// +optional
	Insert *bool `json:"insert,omitempty"`

	// Update publishes UPDATE operations.
	// +kubebuilder:default=true
	// +optional
	Update *bool `json:"update,omitempty"`

	// Delete publishes DELETE operations.
	// +kubebuilder:default=true
	// +optional
	Delete *bool `json:"delete,omitempty"`

	// Truncate publishes TRUNCATE operations.
	// +kubebuilder:default=false
	// +optional
	Truncate *bool `json:"truncate,omitempty"`
}

// PublicationParameters defines the desired state of a PostgreSQL publication.
type PublicationParameters struct {
	// Name is the name of the publication. If not specified, the metadata.name will be used.
	// +optional
	Name string `json:"name,omitempty"`

	// Database is the name of the database where the publication will be created.
	// +kubebuilder:validation:Required
	Database string `json:"database"`

	// Owner is the role that owns the publication.
	// +optional
	Owner string `json:"owner,omitempty"`

	// AllTables publishes changes from all tables in the database.
	// When true, Tables must be empty.
	// +kubebuilder:default=false
	// +optional
	AllTables *bool `json:"allTables,omitempty"`

	// Tables is the list of tables to include in the publication.
	// Required when AllTables is false.
	// +optional
	Tables []PublicationTable `json:"tables,omitempty"`

	// PublishOperations specifies which operations to publish.
	// +optional
	PublishOperations *PublishOperations `json:"publishOperations,omitempty"`

	// PublishViaPartitionRoot determines whether changes to partitioned tables
	// are published using the identity and schema of the partitioned table.
	// +kubebuilder:default=false
	// +optional
	PublishViaPartitionRoot *bool `json:"publishViaPartitionRoot,omitempty"`

	// DropCascade drops objects that depend on the publication when deleting.
	// +kubebuilder:default=false
	// +optional
	DropCascade *bool `json:"dropCascade,omitempty"`
}

// PublicationObservation represents the observed state of a PostgreSQL publication.
type PublicationObservation struct {
	// OID is the PostgreSQL object identifier of the publication.
	OID int64 `json:"oid,omitempty"`

	// Owner is the actual owner of the publication.
	Owner string `json:"owner,omitempty"`

	// AllTables indicates if all tables are published.
	AllTables bool `json:"allTables,omitempty"`

	// TableCount is the number of tables in the publication.
	TableCount int `json:"tableCount,omitempty"`
}

// PublicationSpec defines the desired state of a Publication.
type PublicationSpec struct {
	xpv1.ResourceSpec `json:",inline"`
	ForProvider       PublicationParameters `json:"forProvider"`
}

// PublicationStatus represents the observed state of a Publication.
type PublicationStatus struct {
	xpv1.ResourceStatus `json:",inline"`
	AtProvider          PublicationObservation `json:"atProvider,omitempty"`
}

// +kubebuilder:object:root=true
// +kubebuilder:subresource:status
// +kubebuilder:storageversion
// +kubebuilder:printcolumn:name="READY",type="string",JSONPath=".status.conditions[?(@.type=='Ready')].status"
// +kubebuilder:printcolumn:name="SYNCED",type="string",JSONPath=".status.conditions[?(@.type=='Synced')].status"
// +kubebuilder:printcolumn:name="EXTERNAL-NAME",type="string",JSONPath=".metadata.annotations.crossplane\\.io/external-name"
// +kubebuilder:printcolumn:name="DATABASE",type="string",JSONPath=".spec.forProvider.database"
// +kubebuilder:printcolumn:name="AGE",type="date",JSONPath=".metadata.creationTimestamp"
// +kubebuilder:resource:scope=Cluster,categories={crossplane,managed,postgresql}

// Publication is the Schema for the Publication API.
// Manages PostgreSQL logical replication publications.
type Publication struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	Spec   PublicationSpec   `json:"spec"`
	Status PublicationStatus `json:"status,omitempty"`
}

// +kubebuilder:object:root=true

// PublicationList contains a list of Publication resources.
type PublicationList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []Publication `json:"items"`
}

// GetPublicationName returns the publication name, preferring spec.forProvider.name over metadata.name.
func (p *Publication) GetPublicationName() string {
	if p.Spec.ForProvider.Name != "" {
		return p.Spec.ForProvider.Name
	}
	return p.Name
}
