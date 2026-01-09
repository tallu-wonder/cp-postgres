package v1alpha1

import (
	"k8s.io/apimachinery/pkg/runtime/schema"
)

// ProviderConfigUsageListGroupVersionKind is the GVK for ProviderConfigUsageList.
var ProviderConfigUsageListGroupVersionKind = schema.GroupVersionKind{
	Group:   Group,
	Version: Version,
	Kind:    "ProviderConfigUsageList",
}

// ProviderConfigReference specifies which ProviderConfig to use.
type ProviderConfigReference struct {
	// Name of the referenced ProviderConfig.
	Name string `json:"name"`
}
