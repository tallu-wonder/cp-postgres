//go:build generate
// +build generate

// Remove existing CRDs
//go:generate rm -rf ../package/crds

// Generate deepcopy methodsaliases and object references
//go:generate go run -tags generate sigs.k8s.io/controller-tools/cmd/controller-gen object:headerFile=../hack/boilerplate.go.txt paths=./...

// Generate CRD manifests
//go:generate go run -tags generate sigs.k8s.io/controller-tools/cmd/controller-gen crd:crdVersions=v1 paths=./... output:crd:artifacts:config=../package/crds

package apis
