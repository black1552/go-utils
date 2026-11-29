package build

import (
	"strings"
	"testing"
)

func TestBuildInfo(t *testing.T) {
	info := BuildInfo()
	if !strings.HasPrefix(info.GoVersion, "go") {
		t.Errorf("BuildInfo.GoVersion = %q，期望以 go 开头", info.GoVersion)
	}
	if info.Settings == nil {
		t.Error("BuildInfo.Settings 不应为 nil")
	}
	t.Logf("module=%q version=%q go=%q vcs=%q", info.Module, info.Version, info.GoVersion, info.VCSRevision)
}
