package pulumi2crd

import (
	"context"
	"errors"
	"os"

	"github.com/pulumi/pulumi/pkg/v3/codegen/schema"
	pkghost "github.com/pulumi/pulumi/pkg/v3/host"
	"github.com/pulumi/pulumi/pkg/v3/resource/plugin"
)

// Import binds spec, resolving references to other packages through
// installed plugins as ImportSpec did before it required a loader.
func Import(spec schema.PackageSpec) (_ *schema.Package, err error) {
	cwd, err := os.Getwd()
	if err != nil {
		return nil, err
	}

	ctx := context.Background()
	host, err := pkghost.New(ctx, nil, nil, nil, nil, schema.NewLoaderServerFromContext, nil, nil)
	if err != nil {
		return nil, err
	}
	defer func() { err = errors.Join(err, host.Close()) }()

	pctx, err := plugin.NewContext(ctx, nil, nil, host, nil, cwd, nil, false, nil, nil)
	if err != nil {
		return nil, err
	}
	defer func() { err = errors.Join(err, pctx.Close()) }()

	return schema.ImportSpec(spec,
		map[string]schema.Language{},
		schema.NewPluginLoader(pctx),
		schema.ValidationOptions{},
	)
}
