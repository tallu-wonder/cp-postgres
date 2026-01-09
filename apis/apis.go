// Package apis contains the API group and version information.
package apis

import (
	"k8s.io/apimachinery/pkg/runtime"

	providerv1alpha1 "github.com/crossplane-contrib/provider-postgresql/apis/v1alpha1"
	postgresqlv1alpha1 "github.com/crossplane-contrib/provider-postgresql/apis/postgresql/v1alpha1"
)

func init() {
	// Register the types with the Scheme so the components can map objects to GroupVersionKinds and back
	AddToSchemes = append(AddToSchemes, providerv1alpha1.SchemeBuilder.AddToScheme)
	AddToSchemes = append(AddToSchemes, postgresqlv1alpha1.SchemeBuilder.AddToScheme)
}

// AddToSchemes may be used to add all resources defined in the project to a Scheme
var AddToSchemes runtime.SchemeBuilder

// AddToScheme adds all Resources to the Scheme
func AddToScheme(s *runtime.Scheme) error {
	return AddToSchemes.AddToScheme(s)
}
