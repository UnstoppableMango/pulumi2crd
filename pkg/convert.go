package pulumi2crd

import (
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/pulumi/pulumi/pkg/v3/codegen/schema"
	extensionv1 "k8s.io/apiextensions-apiserver/pkg/apis/apiextensions/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/util/validation"
	"sigs.k8s.io/kubebuilder/v4/pkg/model/resource"
)

type Converter struct {
	Domain    string
	GroupName string
}

// Validate reports a missing or malformed group or domain.
func (c Converter) Validate() error {
	var errs []error
	for _, f := range [][2]string{{"group", c.GroupName}, {"domain", c.Domain}} {
		name, v := f[0], f[1]
		if v == "" {
			errs = append(errs, fmt.Errorf("%s is required", name))
		} else if msgs := validation.IsDNS1123Subdomain(v); len(msgs) > 0 {
			errs = append(errs, fmt.Errorf("invalid %s %q: %s", name, v, strings.Join(msgs, "; ")))
		}
	}
	return errors.Join(errs...)
}

func (c Converter) Group() string {
	return fmt.Sprintf("%s.%s", c.GroupName, c.Domain)
}

func (c Converter) ConvertResources(spec *schema.Package) ([]*extensionv1.CustomResourceDefinition, error) {
	if err := c.Validate(); err != nil {
		return nil, err
	}

	crds := []*extensionv1.CustomResourceDefinition{}
	for _, r := range spec.Resources {
		crd, err := c.Convert(r)
		if err != nil {
			return nil, err
		}
		crds = append(crds, crd)
	}

	return crds, nil
}

// https://github.com/kubernetes-sigs/controller-tools/blob/main/pkg/crd/gen.go

func (c Converter) Convert(spec *schema.Resource) (*extensionv1.CustomResourceDefinition, error) {
	_, _, typ, err := DecomposeToken(spec.Token)
	if err != nil {
		return nil, err
	}

	specProps, err := Object(spec.Comment, spec.InputProperties, nil)
	if err != nil {
		return nil, fmt.Errorf("%s spec: %w", spec.Token, err)
	}
	statusProps, err := Object(spec.Comment, spec.Properties, nil)
	if err != nil {
		return nil, fmt.Errorf("%s status: %w", spec.Token, err)
	}

	plural := resource.RegularPlural(typ)

	return &extensionv1.CustomResourceDefinition{
		TypeMeta: metav1.TypeMeta{
			APIVersion: extensionv1.SchemeGroupVersion.String(),
			Kind:       "CustomResourceDefinition",
		},
		ObjectMeta: metav1.ObjectMeta{
			Name: fmt.Sprintf("%s.%s", plural, c.Group()),
		},
		Spec: extensionv1.CustomResourceDefinitionSpec{
			Group: c.Group(),
			Names: extensionv1.CustomResourceDefinitionNames{
				Kind:     typ,
				ListKind: ListKind(typ),
				Singular: strings.ToLower(typ),
				Plural:   plural,
			},
			Scope: extensionv1.NamespaceScoped,
			Versions: []extensionv1.CustomResourceDefinitionVersion{{
				Name:    "v1alpha1",
				Served:  true,
				Storage: true,
				Schema: &extensionv1.CustomResourceValidation{
					OpenAPIV3Schema: &extensionv1.JSONSchemaProps{
						Description: SchemaDescription(spec.Token, plural),
						Type:        "object",
						Properties: map[string]extensionv1.JSONSchemaProps{
							"apiVersion": apiVersionProp,
							"kind":       kindProp,
							"metadata":   metadataProp,
							"spec":       specProps,
							"status":     statusProps,
						},
					},
				},
				Subresources: &extensionv1.CustomResourceSubresources{
					Status: &extensionv1.CustomResourceSubresourceStatus{},
				},
			}},
		},
	}, nil
}

// Object converts properties into an object schema. seen holds the tokens of
// the object types being expanded, so a type that contains itself is reported
// rather than expanded forever.
func Object(desc string, props []*schema.Property, seen []string) (extensionv1.JSONSchemaProps, error) {
	out := extensionv1.JSONSchemaProps{
		Type:        "object",
		Description: desc,
		Properties:  map[string]extensionv1.JSONSchemaProps{},
	}
	for _, p := range props {
		s, err := Type(p.Type, seen)
		if err != nil {
			return out, fmt.Errorf("%s: %w", p.Name, err)
		}
		if p.Comment != "" {
			s.Description = p.Comment
		}
		out.Properties[p.Name] = s
		if p.IsRequired() {
			out.Required = append(out.Required, p.Name)
		}
	}
	return out, nil
}

var preserveUnknown = extensionv1.JSONSchemaProps{XPreserveUnknownFields: ptr(true)}

// Type converts a Pulumi type into a structural schema.
func Type(t schema.Type, seen []string) (extensionv1.JSONSchemaProps, error) {
	switch t := t.(type) {
	case *schema.InputType:
		return Type(t.ElementType, seen)
	case *schema.OptionalType:
		return Type(t.ElementType, seen)
	case *schema.TokenType:
		if t.UnderlyingType == nil {
			return preserveUnknown, nil
		}
		return Type(t.UnderlyingType, seen)
	case *schema.ArrayType:
		items, err := Type(t.ElementType, seen)
		return extensionv1.JSONSchemaProps{
			Type:  "array",
			Items: &extensionv1.JSONSchemaPropsOrArray{Schema: &items},
		}, err
	case *schema.MapType:
		elem, err := Type(t.ElementType, seen)
		return extensionv1.JSONSchemaProps{
			Type:                 "object",
			AdditionalProperties: &extensionv1.JSONSchemaPropsOrBool{Allows: true, Schema: &elem},
		}, err
	case *schema.ObjectType:
		if i := slices.Index(seen, t.Token); i >= 0 {
			return preserveUnknown, fmt.Errorf("recursive type: %s", strings.Join(append(seen[i:], t.Token), " -> "))
		}
		return Object(t.Comment, t.Properties, append(seen, t.Token))
	case *schema.EnumType:
		s, err := Type(t.ElementType, seen)
		s.Description = t.Comment
		for _, e := range t.Elements {
			raw, jerr := json.Marshal(e.Value)
			err = errors.Join(err, jerr)
			s.Enum = append(s.Enum, extensionv1.JSON{Raw: raw})
		}
		return s, err
	case *schema.UnionType:
		var kinds []string
		for _, e := range t.ElementTypes {
			s, err := Type(e, seen)
			if err != nil {
				return s, err
			}
			kinds = append(kinds, s.Type)
		}
		if slices.Contains(kinds, "integer") && slices.Contains(kinds, "string") &&
			!slices.ContainsFunc(kinds, func(k string) bool { return k != "integer" && k != "string" }) {
			return extensionv1.JSONSchemaProps{XIntOrString: true}, nil
		}
		return preserveUnknown, nil
	case *schema.ResourceType:
		// A reference to another resource is passed by its ID.
		return extensionv1.JSONSchemaProps{Type: "string"}, nil
	}

	switch t {
	case schema.BoolType:
		return extensionv1.JSONSchemaProps{Type: "boolean"}, nil
	case schema.IntType:
		return extensionv1.JSONSchemaProps{Type: "integer"}, nil
	case schema.NumberType:
		return extensionv1.JSONSchemaProps{Type: "number"}, nil
	case schema.StringType:
		return extensionv1.JSONSchemaProps{Type: "string"}, nil
	}

	// Any, JSON, Archive, Asset and AnyResource carry no fixed shape.
	return preserveUnknown, nil
}

func ptr[T any](v T) *T { return &v }
