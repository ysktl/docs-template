package docstemplate_test

import (
	"io/fs"
	"path"
	"testing"

	docstemplate "github.com/ysktl/docs-template"
	"github.com/ysktl/docs-template/internal/setup"
)

func TestEmbeddedTemplatesIntegrity(t *testing.T) {
	rootDocs := []string{"CLAUDE.md", "AGENTS.md", "SCALE_GUIDE.md", "ADR.md", "ADR_RULES.md"}
	for _, f := range rootDocs {
		data, err := fs.ReadFile(docstemplate.EmbeddedTemplates, f)
		if err != nil {
			t.Fatalf("missing embedded root file %s: %v", f, err)
		}
		if len(data) == 0 {
			t.Fatalf("embedded root file %s is empty", f)
		}
	}

	for _, scale := range setup.AllScales() {
		info, err := setup.GetScaleInfo(scale)
		if err != nil {
			t.Fatalf("GetScaleInfo(%s): %v", scale, err)
		}
		for _, doc := range info.CoreDocs {
			full := path.Join(string(scale), doc)
			data, err := fs.ReadFile(docstemplate.EmbeddedTemplates, full)
			if err != nil {
				t.Fatalf("missing embedded doc %s: %v", full, err)
			}
			if len(data) == 0 {
				t.Fatalf("embedded doc %s is empty", full)
			}
		}
		for _, adrSupport := range []string{"adr/README.md", "adr/ADR_RULES.md", "adr/ADR_TEMPLATE.md", "specs/README.md"} {
			full := path.Join(string(scale), adrSupport)
			if _, err := fs.Stat(docstemplate.EmbeddedTemplates, full); err != nil {
				t.Fatalf("missing embedded support file %s: %v", full, err)
			}
		}
	}
}
