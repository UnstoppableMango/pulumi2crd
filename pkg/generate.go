package pulumi2crd

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/pulumi/pulumi/pkg/v3/codegen/schema"
	"github.com/unmango/go/codec"
	"sigs.k8s.io/yaml"
)

// Generate writes a CRD for each resource in the Pulumi package schema at
// path to dir, as <crd name>.yml.
func (conv Converter) Generate(path, dir string) error {
	var c codec.Codec
	switch filepath.Ext(path) {
	case ".json":
		c = codec.Json
	case ".yaml", ".yml":
		c = codec.GoYaml
	default:
		return fmt.Errorf("unsupported file type: %s", path)
	}

	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}

	var spec schema.PackageSpec
	if err := c.Unmarshal(data, &spec); err != nil {
		return err
	}

	pkg, err := schema.ImportSpec(spec,
		map[string]schema.Language{},
		schema.ValidationOptions{},
	)
	if err != nil {
		return err
	}

	crds, err := conv.ConvertResources(pkg)
	if err != nil {
		return err
	}

	for _, crd := range crds {
		data, err := yaml.Marshal(crd)
		if err != nil {
			return err
		}

		name := crd.Name + ".yml"
		if !filepath.IsLocal(name) {
			return fmt.Errorf("unsafe CRD name: %s", crd.Name)
		}

		if err := os.WriteFile(filepath.Join(dir, name), data, 0o644); err != nil {
			return err
		}
	}

	return nil
}
