package pulumi2crd_test

import (
	"os"
	"path/filepath"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	pulumi2crd "github.com/unstoppablemango/pulumi2crd/pkg"
)

var _ = Describe("Generate", func() {
	It("should write a CRD for each resource", func() {
		dir := GinkgoT().TempDir()
		schema := filepath.Join(dir, "schema.yaml")
		Expect(os.WriteFile(schema, []byte(`name: simple
resources:
  simple:coreutils:Cat:
    type: object
`), 0o644)).To(Succeed())

		Expect(conv.Generate(schema, dir)).To(Succeed())

		data, err := os.ReadFile(filepath.Join(dir, "cats.coreutils.example.com.yml"))
		Expect(err).NotTo(HaveOccurred())
		Expect(string(data)).To(ContainSubstring("kind: Cat\n"))
		Expect(string(data)).To(ContainSubstring("apiVersion: apiextensions.k8s.io/v1"))
	})

	It("should reject a CRD name outside the output directory", func() {
		dir := GinkgoT().TempDir()
		schema := filepath.Join(dir, "schema.yaml")
		Expect(os.WriteFile(schema, []byte(`name: simple
resources:
  simple:coreutils:../Cat:
    type: object
`), 0o644)).To(Succeed())

		Expect(conv.Generate(schema, dir)).To(MatchError(ContainSubstring("unsafe CRD name")))
	})

	It("should reject an unknown file type", func() {
		Expect(conv.Generate("schema.txt", ".")).To(MatchError("unsupported file type: schema.txt"))
	})
})

var _ = It("should write nothing when the group is missing", func() {
	dir := GinkgoT().TempDir()
	schema := filepath.Join(dir, "schema.yaml")
	Expect(os.WriteFile(schema, []byte("name: simple\nresources:\n  simple:coreutils:Cat:\n    type: object\n"), 0o644)).To(Succeed())

	Expect(pulumi2crd.Converter{Domain: "example.com"}.Generate(schema, dir)).To(MatchError("group is required"))
	Expect(os.ReadDir(dir)).To(HaveLen(1))
})
