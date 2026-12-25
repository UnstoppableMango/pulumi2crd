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

		Expect(pulumi2crd.Generate(schema, dir)).To(Succeed())

		data, err := os.ReadFile(filepath.Join(dir, "cats...yml"))
		Expect(err).NotTo(HaveOccurred())
		Expect(string(data)).To(ContainSubstring("kind: Cat"))
	})

	It("should reject a CRD name outside the output directory", func() {
		dir := GinkgoT().TempDir()
		schema := filepath.Join(dir, "schema.yaml")
		Expect(os.WriteFile(schema, []byte(`name: simple
resources:
  simple:coreutils:../Cat:
    type: object
`), 0o644)).To(Succeed())

		Expect(pulumi2crd.Generate(schema, dir)).To(MatchError(ContainSubstring("unsafe CRD name")))
	})

	It("should reject an unknown file type", func() {
		Expect(pulumi2crd.Generate("schema.txt", ".")).To(MatchError("unsupported file type: schema.txt"))
	})
})
