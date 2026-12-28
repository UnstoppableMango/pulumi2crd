package pulumi2crd_test

import (
	"context"
	"testing"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"github.com/pulumi/pulumi/pkg/v3/codegen/schema"
	"gopkg.in/yaml.v3"
	extensionv1 "k8s.io/apiextensions-api/pkg/apis/apiextensions/v1"
	"k8s.io/apiextensions-apiserver/pkg/apis/apiextensions"
	internalv1 "k8s.io/apiextensions-apiserver/pkg/apis/apiextensions/v1"
	"k8s.io/apiextensions-apiserver/pkg/apis/apiextensions/validation"
)

func TestPkg(t *testing.T) {
	RegisterFailHandler(Fail)
	RunSpecs(t, "Pkg Suite")
}

func parsePackageString(yml string) *schema.Package {
	GinkgoHelper()

	return parsePackageData([]byte(yml))
}

func parsePackageData(data []byte) *schema.Package {
	GinkgoHelper()

	var spec schema.PackageSpec
	Expect(yaml.Unmarshal(data, &spec)).To(Succeed())
	pkg, err := schema.ImportSpec(spec, map[string]schema.Language{}, schema.ValidationOptions{})
	Expect(err).NotTo(HaveOccurred())

	return pkg
}

// validate runs the API server's CRD validation, including the
// structural-schema checks, against crd.
func validate(crd *extensionv1.CustomResourceDefinition) error {
	GinkgoHelper()

	crd = crd.DeepCopy()
	extensionv1.SetObjectDefaults_CustomResourceDefinition(crd)
	internal := &apiextensions.CustomResourceDefinition{}
	Expect(internalv1.Convert_v1_CustomResourceDefinition_To_apiextensions_CustomResourceDefinition(crd, internal, nil)).To(Succeed())

	return validation.ValidateCustomResourceDefinition(context.Background(), internal).ToAggregate()
}
