// Package v1alpha1 contains PostgreSQL managed resources.
package v1alpha1

import (
	"reflect"

	"k8s.io/apimachinery/pkg/runtime/schema"
	"sigs.k8s.io/controller-runtime/pkg/scheme"
)

// Package type metadata.
const (
	Group   = "postgresql.crossplane.io"
	Version = "v1alpha1"
)

var (
	// SchemeGroupVersion is group version used to register these objects.
	SchemeGroupVersion = schema.GroupVersion{Group: Group, Version: Version}

	// SchemeBuilder is used to add go types to the GroupVersionKind scheme.
	SchemeBuilder = &scheme.Builder{GroupVersion: SchemeGroupVersion}

	// AddToScheme adds the types in this group-version to the given scheme.
	AddToScheme = SchemeBuilder.AddToScheme
)

// Database type metadata.
var (
	DatabaseKind             = reflect.TypeOf(Database{}).Name()
	DatabaseGroupKind        = schema.GroupKind{Group: Group, Kind: DatabaseKind}.String()
	DatabaseKindAPIVersion   = DatabaseKind + "." + SchemeGroupVersion.String()
	DatabaseGroupVersionKind = SchemeGroupVersion.WithKind(DatabaseKind)
)

// Role type metadata.
var (
	RoleKind             = reflect.TypeOf(Role{}).Name()
	RoleGroupKind        = schema.GroupKind{Group: Group, Kind: RoleKind}.String()
	RoleKindAPIVersion   = RoleKind + "." + SchemeGroupVersion.String()
	RoleGroupVersionKind = SchemeGroupVersion.WithKind(RoleKind)
)

// Schema type metadata.
var (
	SchemaKind             = reflect.TypeOf(Schema{}).Name()
	SchemaGroupKind        = schema.GroupKind{Group: Group, Kind: SchemaKind}.String()
	SchemaKindAPIVersion   = SchemaKind + "." + SchemeGroupVersion.String()
	SchemaGroupVersionKind = SchemeGroupVersion.WithKind(SchemaKind)
)

// Grant type metadata.
var (
	GrantKind             = reflect.TypeOf(Grant{}).Name()
	GrantGroupKind        = schema.GroupKind{Group: Group, Kind: GrantKind}.String()
	GrantKindAPIVersion   = GrantKind + "." + SchemeGroupVersion.String()
	GrantGroupVersionKind = SchemeGroupVersion.WithKind(GrantKind)
)

// DefaultPrivileges type metadata.
var (
	DefaultPrivilegesKind             = reflect.TypeOf(DefaultPrivileges{}).Name()
	DefaultPrivilegesGroupKind        = schema.GroupKind{Group: Group, Kind: DefaultPrivilegesKind}.String()
	DefaultPrivilegesKindAPIVersion   = DefaultPrivilegesKind + "." + SchemeGroupVersion.String()
	DefaultPrivilegesGroupVersionKind = SchemeGroupVersion.WithKind(DefaultPrivilegesKind)
)

// Extension type metadata.
var (
	ExtensionKind             = reflect.TypeOf(Extension{}).Name()
	ExtensionGroupKind        = schema.GroupKind{Group: Group, Kind: ExtensionKind}.String()
	ExtensionKindAPIVersion   = ExtensionKind + "." + SchemeGroupVersion.String()
	ExtensionGroupVersionKind = SchemeGroupVersion.WithKind(ExtensionKind)
)

// Publication type metadata.
var (
	PublicationKind             = reflect.TypeOf(Publication{}).Name()
	PublicationGroupKind        = schema.GroupKind{Group: Group, Kind: PublicationKind}.String()
	PublicationKindAPIVersion   = PublicationKind + "." + SchemeGroupVersion.String()
	PublicationGroupVersionKind = SchemeGroupVersion.WithKind(PublicationKind)
)

// Subscription type metadata.
var (
	SubscriptionKind             = reflect.TypeOf(Subscription{}).Name()
	SubscriptionGroupKind        = schema.GroupKind{Group: Group, Kind: SubscriptionKind}.String()
	SubscriptionKindAPIVersion   = SubscriptionKind + "." + SchemeGroupVersion.String()
	SubscriptionGroupVersionKind = SchemeGroupVersion.WithKind(SubscriptionKind)
)

// RowLevelSecurity type metadata.
var (
	RowLevelSecurityKind             = reflect.TypeOf(RowLevelSecurity{}).Name()
	RowLevelSecurityGroupKind        = schema.GroupKind{Group: Group, Kind: RowLevelSecurityKind}.String()
	RowLevelSecurityKindAPIVersion   = RowLevelSecurityKind + "." + SchemeGroupVersion.String()
	RowLevelSecurityGroupVersionKind = SchemeGroupVersion.WithKind(RowLevelSecurityKind)
)

func init() {
	SchemeBuilder.Register(&Database{}, &DatabaseList{})
	SchemeBuilder.Register(&Role{}, &RoleList{})
	SchemeBuilder.Register(&Schema{}, &SchemaList{})
	SchemeBuilder.Register(&Grant{}, &GrantList{})
	SchemeBuilder.Register(&DefaultPrivileges{}, &DefaultPrivilegesList{})
	SchemeBuilder.Register(&Extension{}, &ExtensionList{})
	SchemeBuilder.Register(&Publication{}, &PublicationList{})
	SchemeBuilder.Register(&Subscription{}, &SubscriptionList{})
	SchemeBuilder.Register(&RowLevelSecurity{}, &RowLevelSecurityList{})
}
