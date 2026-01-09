package v1alpha1

import (
	xpv1 "github.com/crossplane/crossplane-runtime/apis/common/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// SchemaParameters defines the desired state of a PostgreSQL schema.
type SchemaParameters struct {
	// Name is the name of the schema. If not specified, the metadata.name will be used.
	// +optional
	Name string `json:"name,omitempty"`

	// Database is the name of the database where the schema will be created.
	// +kubebuilder:validation:Required
	Database string `json:"database"`

	// Owner is the role that owns the schema. If not specified, defaults to the
	// role used by the provider.
	// +optional
	Owner string `json:"owner,omitempty"`

	// IfNotExists only creates the schema if it does not already exist.
	// +kubebuilder:default=true
	// +optional
	IfNotExists *bool `json:"ifNotExists,omitempty"`

	// DropCascade drops objects (tables, functions, etc.) that are contained in
	// the schema when the schema is deleted.
	// +kubebuilder:default=false
	// +optional
	DropCascade *bool `json:"dropCascade,omitempty"`
}

// SchemaObservation represents the observed state of a PostgreSQL schema.
type SchemaObservation struct {
	// OID is the PostgreSQL object identifier of the schema.
	OID int64 `json:"oid,omitempty"`

	// Owner is the actual owner of the schema.
	Owner string `json:"owner,omitempty"`
}

// SchemaSpec defines the desired state of a Schema.
type SchemaSpec struct {
	xpv1.ResourceSpec `json:",inline"`
	ForProvider       SchemaParameters `json:"forProvider"`
}

// SchemaStatus represents the observed state of a Schema.
type SchemaStatus struct {
	xpv1.ResourceStatus `json:",inline"`
	AtProvider          SchemaObservation `json:"atProvider,omitempty"`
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

// Schema is the Schema for the Schema API. Manages a PostgreSQL schema.
type Schema struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	Spec   SchemaSpec   `json:"spec"`
	Status SchemaStatus `json:"status,omitempty"`
}

// +kubebuilder:object:root=true

// SchemaList contains a list of Schema resources.
type SchemaList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []Schema `json:"items"`
}

// GetSchemaName returns the schema name, preferring spec.forProvider.name over metadata.name.
func (s *Schema) GetSchemaName() string {
	if s.Spec.ForProvider.Name != "" {
		return s.Spec.ForProvider.Name
	}
	return s.Name
}
