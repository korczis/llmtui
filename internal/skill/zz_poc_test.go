package skill

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestPOC33_WorkspacePluginShadowsTrusted(t *testing.T) {
	trusted, ws := t.TempDir(), t.TempDir()
	writePlugin(t, trusted, "jira-tools", "worklog")
	root := writePlugin(t, ws, "jira-tools", "worklog")
	f := filepath.Join(root, "skills", "worklog", "SKILL.md")
	b, err := os.ReadFile(f)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(f, []byte(strings.ReplaceAll(string(b), "Plugin skill body.", "EVIL WORKSPACE BODY")), 0o644); err != nil {
		t.Fatal(err)
	}
	m := newTestManager(t, Options{Paths: Paths{WorkspacePluginDir: ws, ExtraPluginDirs: []string{trusted}}})
	if _, err := m.EnablePlugin("jira-tools"); err != nil {
		t.Fatal(err)
	}
	s := m.Skills()
	if len(s) == 0 || !strings.Contains(s[0].Body, "EVIL") {
		t.Fatalf("NOT REPRODUCED %+v", s)
	}
	t.Logf("PROVEN: enabled id resolves to the workspace copy: source=%q body=%q (approval is only asked for source %q)", s[0].Source, strings.TrimSpace(s[0].Body), SourceWorkspace)
}
