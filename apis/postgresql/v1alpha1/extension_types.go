package v1alpha1

import (
	xpv1 "github.com/crossplane/crossplane-runtime/apis/common/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// ExtensionParameters defines the desired state of a PostgreSQL extension.
type ExtensionParameters struct {
	// Name is the name of the extension. If not specified, the metadata.name will be used.
	// +optional
	Name string `json:"name,omitempty"`

	// Database is the name of the database where the extension will be installed.
	// +kubebuilder:validation:Required
	Database string `json:"database"`

	// Schema is the name of the schema in which to install the extension's objects.
	// Defaults to whatever is set in the extension's control file.
	// +optional
	Schema string `json:"schema,omitempty"`

	// Version is the version of the extension to install.
	// If not specified, the default version is installed.
	// +optional
	Version string `json:"version,omitempty"`

	// Cascade automatically installs any extensions that this extension depends on
	// that are not already installed.
	// +kubebuilder:default=false
	// +optional
	Cascade *bool `json:"cascade,omitempty"`

	// DropCascade automatically drops all objects that depend on the extension
	// when deleting the extension.
	// +kubebuilder:default=false
	// +optional
	DropCascade *bool `json:"dropCascade,omitempty"`
}

// ExtensionObservation represents the observed state of a PostgreSQL extension.
type ExtensionObservation struct {
	// InstalledVersion is the currently installed version of the extension.
	InstalledVersion string `json:"installedVersion,omitempty"`

	// DefaultVersion is the default version available for installation.
	DefaultVersion string `json:"defaultVersion,omitempty"`

	// Schema is the schema where the extension is installed.
	Schema string `json:"schema,omitempty"`

	// Relocatable indicates if the extension can be relocated to another schema.
	Relocatable bool `json:"relocatable,omitempty"`
}

// ExtensionSpec defines the desired state of an Extension.
type ExtensionSpec struct {
	xpv1.ResourceSpec `json:",inline"`
	ForProvider       ExtensionParameters `json:"forProvider"`
}

// ExtensionStatus represents the observed state of an Extension.
type ExtensionStatus struct {
	xpv1.ResourceStatus `json:",inline"`
	AtProvider          ExtensionObservation `json:"atProvider,omitempty"`
}

// +kubebuilder:object:root=true
// +kubebuilder:subresource:status
// +kubebuilder:storageversion
// +kubebuilder:printcolumn:name="READY",type="string",JSONPath=".status.conditions[?(@.type=='Ready')].status"
// +kubebuilder:printcolumn:name="SYNCED",type="string",JSONPath=".status.conditions[?(@.type=='Synced')].status"
// +kubebuilder:printcolumn:name="EXTERNAL-NAME",type="string",JSONPath=".metadata.annotations.crossplane\\.io/external-name"
// +kubebuilder:printcolumn:name="DATABASE",type="string",JSONPath=".spec.forProvider.database"
// +kubebuilder:printcolumn:name="VERSION",type="string",JSONPath=".status.atProvider.installedVersion"
// +kubebuilder:printcolumn:name="AGE",type="date",JSONPath=".metadata.creationTimestamp"
// +kubebuilder:resource:scope=Cluster,categories={crossplane,managed,postgresql}

// Extension is the Schema for the Extension API. Manages a PostgreSQL extension.
type Extension struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	Spec   ExtensionSpec   `json:"spec"`
	Status ExtensionStatus `json:"status,omitempty"`
}

// +kubebuilder:object:root=true

// ExtensionList contains a list of Extension resources.
type ExtensionList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []Extension `json:"items"`
}

// GetExtensionName returns the extension name, preferring spec.forProvider.name over metadata.name.
func (e *Extension) GetExtensionName() string {
	if e.Spec.ForProvider.Name != "" {
		return e.Spec.ForProvider.Name
	}
	return e.Name
}
