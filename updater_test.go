package main

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"mormiprint/internal/update"
)

func TestBundleOf(t *testing.T) {
	if got := bundleOf("/Applications/mormiprint.app/Contents/MacOS/mormiprint"); got != filepath.FromSlash("/Applications/mormiprint.app") {
		t.Errorf("bundleOf = %q", got)
	}
	if got := bundleOf("/usr/local/bin/mormiprint"); got != "" {
		t.Errorf("bundleOf outside a bundle = %q", got)
	}
}

func TestNotesSummary(t *testing.T) {
	if got := notesSummary("  a\r\n\r\nb  "); got != "a\n\nb" {
		t.Errorf("notesSummary = %q", got)
	}
	long := strings.Repeat("é", 700)
	if got := []rune(notesSummary(long)); len(got) != 601 || got[600] != '…' {
		t.Errorf("long notes are not cut to 600 characters: %d", len(got))
	}
}

func TestNotesSummaryEndsAtAWord(t *testing.T) {
	got := notesSummary(strings.Repeat("word ", 200))
	if !strings.HasSuffix(got, " word…") || len([]rune(got)) > notesMax+1 {
		t.Errorf("notesSummary = %q", got)
	}
}

func TestInstallPlanNoPackage(t *testing.T) {
	rel := update.Release{Tag: "v9.9.9"}
	if _, why := installPlan(rel); why == "" {
		t.Error("a release without this system's package can be installed")
	}
}

func TestInstallPlanLinuxWritable(t *testing.T) {
	if runtime.GOOS != "linux" || runtime.GOARCH != "amd64" {
		t.Skip("linux/amd64 only")
	}
	dir := t.TempDir()
	exe := filepath.Join(dir, "mormiprint")
	os.WriteFile(exe, nil, 0o755)
	old := updateExe
	updateExe = func() (string, error) { return exe, nil }
	defer func() { updateExe = old }()
	rel := update.Release{Tag: "v9.9.9", Assets: []update.Asset{{Name: "mormiprint-9.9.9-linux-x64.tar.gz"}}}
	tgt, why := installPlan(rel)
	if why != "" || tgt.dest != exe {
		t.Errorf("installPlan = %+v, %q", tgt, why)
	}
}

func TestInstallPlanDarwinOutsideBundle(t *testing.T) {
	if runtime.GOOS != "darwin" || runtime.GOARCH != "arm64" {
		t.Skip("macOS arm64 only")
	}
	old := updateExe
	updateExe = func() (string, error) { return "/tmp/mormiprint", nil }
	defer func() { updateExe = old }()
	rel := update.Release{Tag: "v9.9.9", Assets: []update.Asset{{Name: "mormiprint-9.9.9-macos-arm64.zip"}}}
	if _, why := installPlan(rel); !strings.Contains(why, ".app") {
		t.Errorf("why = %q", why)
	}
}
