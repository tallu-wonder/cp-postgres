package v1alpha1

import (
	xpv1 "github.com/crossplane/crossplane-runtime/apis/common/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// SubscriptionParameters defines the desired state of a PostgreSQL subscription.
type SubscriptionParameters struct {
	// Name is the name of the subscription. If not specified, the metadata.name will be used.
	// +optional
	Name string `json:"name,omitempty"`

	// Database is the name of the database where the subscription will be created.
	// +kubebuilder:validation:Required
	Database string `json:"database"`

	// Owner is the role that owns the subscription.
	// +optional
	Owner string `json:"owner,omitempty"`

	// ConnectionSecretRef references a Kubernetes secret containing the connection
	// string to the publisher database.
	// The secret must contain a key "connectionString" with the libpq connection string.
	// Example: "host=publisher dbname=mydb user=repuser password=secret"
	// +kubebuilder:validation:Required
	ConnectionSecretRef xpv1.SecretKeySelector `json:"connectionSecretRef"`

	// Publications is the list of publication names to subscribe to.
	// +kubebuilder:validation:MinItems=1
	Publications []string `json:"publications"`

	// Enabled determines if the subscription should be actively replicating.
	// +kubebuilder:default=true
	// +optional
	Enabled *bool `json:"enabled,omitempty"`

	// CreateSlot determines if a replication slot should be created on the publisher.
	// +kubebuilder:default=true
	// +optional
	CreateSlot *bool `json:"createSlot,omitempty"`

	// SlotName is the name of the replication slot to use.
	// If not specified, a default name based on the subscription name is used.
	// +optional
	SlotName string `json:"slotName,omitempty"`

	// CopyData determines if existing data should be copied from the publisher.
	// +kubebuilder:default=true
	// +optional
	CopyData *bool `json:"copyData,omitempty"`

	// SynchronousCommit specifies the synchronous_commit setting for the
	// subscription's apply workers.
	// +kubebuilder:validation:Enum=on;off;local;remote_write;remote_apply
	// +kubebuilder:default=off
	// +optional
	SynchronousCommit string `json:"synchronousCommit,omitempty"`

	// Connect determines if the subscription should connect to the publisher
	// immediately after creation.
	// +kubebuilder:default=true
	// +optional
	Connect *bool `json:"connect,omitempty"`

	// Binary enables binary transfer mode if both publisher and subscriber support it.
	// Requires PostgreSQL 14+.
	// +kubebuilder:default=false
	// +optional
	Binary *bool `json:"binary,omitempty"`

	// Streaming enables streaming of in-progress transactions.
	// Requires PostgreSQL 14+.
	// +kubebuilder:validation:Enum=off;on;parallel
	// +kubebuilder:default=off
	// +optional
	Streaming string `json:"streaming,omitempty"`

	// TwoPhase enables two-phase commit for prepared transactions.
	// Requires PostgreSQL 15+.
	// +kubebuilder:default=false
	// +optional
	TwoPhase *bool `json:"twoPhase,omitempty"`

	// DisableOnError determines if the subscription should be disabled on error.
	// Requires PostgreSQL 15+.
	// +kubebuilder:default=false
	// +optional
	DisableOnError *bool `json:"disableOnError,omitempty"`

	// DropCascade drops the replication slot on the publisher when deleting.
	// +kubebuilder:default=false
	// +optional
	DropCascade *bool `json:"dropCascade,omitempty"`
}

// SubscriptionObservation represents the observed state of a PostgreSQL subscription.
type SubscriptionObservation struct {
	// OID is the PostgreSQL object identifier of the subscription.
	OID int64 `json:"oid,omitempty"`

	// Owner is the actual owner of the subscription.
	Owner string `json:"owner,omitempty"`

	// Enabled indicates if the subscription is currently enabled.
	Enabled bool `json:"enabled,omitempty"`

	// SlotName is the replication slot being used.
	SlotName string `json:"slotName,omitempty"`

	// ReceivedLSN is the last write-ahead log location received.
	ReceivedLSN string `json:"receivedLsn,omitempty"`

	// LatestEndLSN is the last location reported to the publisher.
	LatestEndLSN string `json:"latestEndLsn,omitempty"`

	// State is the current state of the subscription.
	State string `json:"state,omitempty"`
}

// SubscriptionSpec defines the desired state of a Subscription.
type SubscriptionSpec struct {
	xpv1.ResourceSpec `json:",inline"`
	ForProvider       SubscriptionParameters `json:"forProvider"`
}

// SubscriptionStatus represents the observed state of a Subscription.
type SubscriptionStatus struct {
	xpv1.ResourceStatus `json:",inline"`
	AtProvider          SubscriptionObservation `json:"atProvider,omitempty"`
}

// +kubebuilder:object:root=true
// +kubebuilder:subresource:status
// +kubebuilder:storageversion
// +kubebuilder:printcolumn:name="READY",type="string",JSONPath=".status.conditions[?(@.type=='Ready')].status"
// +kubebuilder:printcolumn:name="SYNCED",type="string",JSONPath=".status.conditions[?(@.type=='Synced')].status"
// +kubebuilder:printcolumn:name="EXTERNAL-NAME",type="string",JSONPath=".metadata.annotations.crossplane\\.io/external-name"
// +kubebuilder:printcolumn:name="DATABASE",type="string",JSONPath=".spec.forProvider.database"
// +kubebuilder:printcolumn:name="STATE",type="string",JSONPath=".status.atProvider.state"
// +kubebuilder:printcolumn:name="AGE",type="date",JSONPath=".metadata.creationTimestamp"
// +kubebuilder:resource:scope=Cluster,categories={crossplane,managed,postgresql}

// Subscription is the Schema for the Subscription API.
// Manages PostgreSQL logical replication subscriptions.
type Subscription struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	Spec   SubscriptionSpec   `json:"spec"`
	Status SubscriptionStatus `json:"status,omitempty"`
}

// +kubebuilder:object:root=true

// SubscriptionList contains a list of Subscription resources.
type SubscriptionList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []Subscription `json:"items"`
}

// GetSubscriptionName returns the subscription name, preferring spec.forProvider.name over metadata.name.
func (s *Subscription) GetSubscriptionName() string {
	if s.Spec.ForProvider.Name != "" {
		return s.Spec.ForProvider.Name
	}
	return s.Name
}
