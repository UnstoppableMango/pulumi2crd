package pulumi2crd_test

import (
	"os"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	. "github.com/onsi/gomega/gstruct"
	extensionv1 "k8s.io/apiextensions-apiserver/pkg/apis/apiextensions/v1"

	pulumi2crd "github.com/unstoppablemango/pulumi2crd/pkg"
)

var conv = pulumi2crd.Converter{GroupName: "coreutils", Domain: "example.com"}

var _ = Describe("Convert", func() {
	It("should convert simple resources", func() {
		pkg := parsePackageString(`# Simple resources
name: simple
resources:
  simple:coreutils:Cat:
    type: object
    description: Test description
    inputProperties:
      args:
        type: string
    properties:
      args:
        type: string`)

		crds, err := conv.ConvertResources(pkg)

		Expect(err).NotTo(HaveOccurred())
		Expect(crds).NotTo(BeEmpty())

		crd := &extensionv1.CustomResourceDefinition{}
		Expect(crds).To(ContainElement(HaveField("Name", "cats.coreutils.example.com"), &crd))
		Expect(crd.Spec.Group).To(Equal("coreutils.example.com"))
		Expect(crd.Spec.Names.Kind).To(Equal("Cat"))
		Expect(crd.Spec.Names.ListKind).To(Equal("CatList"))
		Expect(crd.Spec.Names.Singular).To(Equal("cat"))
		Expect(crd.Spec.Names.Plural).To(Equal("cats"))
		Expect(crd.Spec.Scope).To(Equal(extensionv1.NamespaceScoped))
		Expect(crd.Spec.Versions).NotTo(BeEmpty())

		var version extensionv1.CustomResourceDefinitionVersion
		Expect(crd.Spec.Versions).To(ContainElement(
			HaveField("Name", "v1alpha1"), &version,
		))
		Expect(version.Deprecated).To(BeFalseBecause("Deprecated is false"))
		Expect(version.DeprecationWarning).To(BeNil())
		Expect(version.Served).To(BeTrueBecause("Served is true"))
		Expect(version.Storage).To(BeTrueBecause("Storage is true"))
		Expect(version.Subresources.Status).NotTo(BeNil())
		Expect(version.Schema.OpenAPIV3Schema).NotTo(BeNil())
		Expect(version.Schema.OpenAPIV3Schema.Type).To(Equal("object"))

		Expect(version.Schema.OpenAPIV3Schema.Properties).To(MatchAllKeys(Keys{
			"apiVersion": Not(BeNil()),
			"kind":       Not(BeNil()),
			"metadata":   Not(BeNil()),
			"spec": MatchFields(IgnoreExtras, Fields{
				"Description": Equal("Test description"),
				"Properties": MatchAllKeys(Keys{
					"args": MatchFields(IgnoreExtras, Fields{
						"Type": Equal("string"),
					}),
				}),
			}),
			"status": MatchFields(IgnoreExtras, Fields{
				"Properties": MatchAllKeys(Keys{
					"args": MatchFields(IgnoreExtras, Fields{
						"Type": Equal("string"),
					}),
				}),
			}),
		}))
		Expect(validate(crd)).To(Succeed())
	})

	It("should convert every type kind structurally", func() {
		pkg := parsePackageString(`name: kinds
resources:
  kinds:index:Thing:
    type: object
    inputProperties:
      count:
        type: integer
        description: How many
      ratio: {type: number}
      enabled: {type: boolean}
      tags:
        type: array
        items: {type: string}
      labels:
        type: object
        additionalProperties: {type: string}
      size: {$ref: "#/types/kinds:index:Size"}
      port:
        oneOf: [{type: integer}, {type: string}]
      either:
        oneOf: [{type: string}, {$ref: "#/types/kinds:index:Nested"}]
      nested: {$ref: "#/types/kinds:index:Nested"}
      other: {$ref: "#/resources/kinds:index:Other"}
      anything: {$ref: "pulumi.json#/Any"}
      asset: {$ref: "pulumi.json#/Asset"}
    requiredInputs: [count]
    properties:
      id: {type: string}
    required: [id]
  kinds:index:Other:
    type: object
types:
  kinds:index:Size:
    type: string
    description: A size
    enum: [{value: small}, {value: large}]
  kinds:index:Nested:
    type: object
    properties:
      name: {type: string, description: The name}
      items:
        type: array
        items: {$ref: "#/types/kinds:index:Leaf"}
    required: [name]
  kinds:index:Leaf:
    type: object
    properties:
      value: {type: integer}
`)

		crds, err := conv.ConvertResources(pkg)
		Expect(err).NotTo(HaveOccurred())

		crd := &extensionv1.CustomResourceDefinition{}
		Expect(crds).To(ContainElement(HaveField("Name", "things.coreutils.example.com"), &crd))
		Expect(validate(crd)).To(Succeed())

		root := crd.Spec.Versions[0].Schema.OpenAPIV3Schema.Properties
		Expect(root["status"].Required).To(Equal([]string{"id"}))

		spec := root["spec"]
		Expect(spec.Type).To(Equal("object"))
		Expect(spec.Required).To(Equal([]string{"count"}))

		props := spec.Properties
		Expect(props["count"]).To(Equal(extensionv1.JSONSchemaProps{Type: "integer", Description: "How many"}))
		Expect(props["ratio"].Type).To(Equal("number"))
		Expect(props["enabled"].Type).To(Equal("boolean"))
		Expect(props["tags"].Type).To(Equal("array"))
		Expect(props["tags"].Items.Schema.Type).To(Equal("string"))
		Expect(props["labels"].Type).To(Equal("object"))
		Expect(props["labels"].AdditionalProperties.Schema.Type).To(Equal("string"))
		Expect(props["size"].Type).To(Equal("string"))
		Expect(props["size"].Description).To(Equal("A size"))
		Expect(props["size"].Enum).To(Equal([]extensionv1.JSON{{Raw: []byte(`"small"`)}, {Raw: []byte(`"large"`)}}))
		Expect(props["port"].XIntOrString).To(BeTrue())
		Expect(*props["either"].XPreserveUnknownFields).To(BeTrue())
		Expect(props["other"].Type).To(Equal("string"))
		Expect(*props["anything"].XPreserveUnknownFields).To(BeTrue())
		Expect(*props["asset"].XPreserveUnknownFields).To(BeTrue())

		nested := props["nested"]
		Expect(nested.Type).To(Equal("object"))
		Expect(nested.Required).To(Equal([]string{"name"}))
		Expect(nested.Properties["name"].Description).To(Equal("The name"))
		Expect(nested.Properties["items"].Items.Schema.Properties["value"].Type).To(Equal("integer"))
	})

	It("should report a recursive type", func() {
		pkg := parsePackageString(`name: rec
resources:
  rec:index:Tree:
    type: object
    inputProperties:
      root: {$ref: "#/types/rec:index:Node"}
types:
  rec:index:Node:
    type: object
    properties:
      children:
        type: array
        items: {$ref: "#/types/rec:index:Node"}
`)

		_, err := conv.ConvertResources(pkg)
		Expect(err).To(MatchError(ContainSubstring("recursive type: rec:index:Node -> rec:index:Node")))
	})

	It("should convert pulumi-provider-git into valid CRDs", func() {
		data, err := os.ReadFile("testdata/git.json")
		Expect(err).NotTo(HaveOccurred())

		crds, err := conv.ConvertResources(parsePackageData(data))
		Expect(err).NotTo(HaveOccurred())
		Expect(crds).NotTo(BeEmpty())
		for _, crd := range crds {
			Expect(validate(crd)).To(Succeed(), crd.Name)
		}
	})

	DescribeTable("should reject a bad group or domain",
		func(c pulumi2crd.Converter, msg string) {
			_, err := c.ConvertResources(parsePackageString("name: empty"))
			Expect(err).To(MatchError(ContainSubstring(msg)))
		},
		Entry("missing group", pulumi2crd.Converter{Domain: "example.com"}, "group is required"),
		Entry("missing domain", pulumi2crd.Converter{GroupName: "git"}, "domain is required"),
		Entry("invalid group", pulumi2crd.Converter{GroupName: "Git_", Domain: "example.com"}, `invalid group "Git_"`),
		Entry("invalid domain", pulumi2crd.Converter{GroupName: "git", Domain: "example..com"}, `invalid domain "example..com"`),
	)
})
