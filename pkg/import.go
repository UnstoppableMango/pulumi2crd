package pulumi2crd

import (
	"context"
	"fmt"

	"github.com/blang/semver"
	"github.com/pulumi/pulumi/pkg/v3/codegen/schema"
)

// Import binds spec without resolving references to other packages, so a
// spec that references one fails to import.
func Import(spec schema.PackageSpec) (*schema.Package, error) {
	return schema.ImportSpec(spec,
		map[string]schema.Language{},
		noLoader{},
		schema.ValidationOptions{},
	)
}

type noLoader struct{}

func (noLoader) LoadPackage(pkg string, _ *semver.Version) (*schema.Package, error) {
	return nil, fmt.Errorf("external package references are not supported: %s", pkg)
}

func (l noLoader) LoadPackageV2(_ context.Context, d *schema.PackageDescriptor) (*schema.Package, error) {
	return l.LoadPackage(d.PackageName(), nil)
}
