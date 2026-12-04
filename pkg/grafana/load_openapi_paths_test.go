package generate

import (
	"os"
	"path/filepath"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("loadOpenAPIPaths", func() {
	var tmpDir string

	BeforeEach(func() {
		var err error
		tmpDir, err = os.MkdirTemp("", "load-openapi-paths")
		Expect(err).NotTo(HaveOccurred())
		DeferCleanup(func() {
			_ = os.RemoveAll(tmpDir)
		})
	})

	writeSpec := func(name string, content string) string {
		path := filepath.Join(tmpDir, name)
		Expect(os.WriteFile(path, []byte(content), 0o600)).To(Succeed())
		return path
	}

	When("the document is JSON", func() {
		It("should return the path keys", func() {
			path := writeSpec("spec.json", `{"openapi":"3.0.0","paths":{"/api/clusters_mgmt/v1":{},"/api/clusters_mgmt/v1/clusters":{}}}`)
			paths, err := loadOpenAPIPaths(path)
			Expect(err).NotTo(HaveOccurred())
			Expect(paths).To(ConsistOf("/api/clusters_mgmt/v1", "/api/clusters_mgmt/v1/clusters"))
		})
	})

	When("the document is YAML", func() {
		It("should return the path keys", func() {
			path := writeSpec("spec.yaml", `
openapi: 3.0.0
paths:
  /api/access_requests/v1:
    get: {}
  /api/access_requests/v1/{id}:
    get: {}
`)
			paths, err := loadOpenAPIPaths(path)
			Expect(err).NotTo(HaveOccurred())
			Expect(paths).To(ConsistOf("/api/access_requests/v1", "/api/access_requests/v1/{id}"))
		})
	})

	When("the paths object contains extension fields", func() {
		It("should exclude keys that are not paths", func() {
			path := writeSpec("extensions.json", `{"openapi":"3.0.0","paths":{"/health":{},"x-owner":"team-a"}}`)
			paths, err := loadOpenAPIPaths(path)
			Expect(err).NotTo(HaveOccurred())
			Expect(paths).To(ConsistOf("/health"))
		})
	})

	When("the document has no paths", func() {
		It("should return no paths", func() {
			path := writeSpec("empty.json", `{"openapi":"3.0.0"}`)
			paths, err := loadOpenAPIPaths(path)
			Expect(err).NotTo(HaveOccurred())
			Expect(paths).To(BeEmpty())
		})
	})

	When("the document is neither JSON nor YAML", func() {
		It("should return an error", func() {
			path := writeSpec("spec.txt", `\x00not a spec`)
			_, err := loadOpenAPIPaths(path)
			Expect(err).To(HaveOccurred())
		})
	})

	When("the document does not exist", func() {
		It("should return an error", func() {
			_, err := loadOpenAPIPaths(filepath.Join(tmpDir, "missing.json"))
			Expect(err).To(HaveOccurred())
		})
	})
})
