package main

// Check for updates (the mormiPrint menu on macOS, Help on Windows and Linux). The app goes online for this only when
// the user chooses the command: it asks GitHub for the latest published release of mormitech/mormiprint
// (internal/update) and says what it found in the system's own dialogs. If there is a newer version the user may have
// it downloaded and installed; nothing is downloaded or installed without that second choice.
//
// Installing (the same way as mormiCommander): the package is checked against the release's SHA256SUMS.txt and staged
// next to the running copy, then a small helper waits for the app to quit, puts the new copy in place and starts it.
//
//   - macOS: the .app bundle is swapped for the one in the release zip (the old one is put back if that fails). The
//     folder holding the bundle must be writable (as /Applications is for an admin user).
//   - Windows: the release installer runs silently over a copy that the installer put in place (the per-user folder);
//     a copy run from the zip gets the releases page instead.
//   - Linux: the program file from the tar.gz replaces the running one when its folder is writable.

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"time"
	"unicode"

	"mormiprint/internal/update"

	wruntime "github.com/wailsapp/wails/v2/pkg/runtime"
)

// releasesPage is where the user is sent when the app cannot install an update itself.
const releasesPage = "https://github.com/" + update.Repo + "/releases"

// updateLatest, updateNow and updateExe are variables so tests never go online and can set the running version.
var (
	updateLatest = update.Latest
	updateNow    = version
	updateExe    = func() (string, error) {
		p, err := os.Executable()
		if err != nil {
			return "", err
		}
		if r, err := filepath.EvalSymlinks(p); err == nil {
			p = r
		}
		return p, nil
	}
)

// notesMax is how many characters of the release notes the update dialog shows.
const notesMax = 600

// updateBusy is set while a check or a download runs, so the command does not start twice.
var updateBusy sync.Mutex

// installTarget is what an install replaces (the .app bundle, the installed program or the program file) and the
// release file it needs.
type installTarget struct {
	rel  update.Release
	pkg  update.Asset
	dest string
}

// installPlan works out what an install of rel would replace; the second answer says why it cannot ("" when it can).
func installPlan(rel update.Release) (installTarget, string) {
	name := update.PackageName(runtime.GOOS, runtime.GOARCH, rel.Version())
	if name == "" {
		return installTarget{}, "There is no package for this system."
	}
	a, ok := rel.Asset(name)
	if !ok {
		return installTarget{}, "The release has no " + name + "."
	}
	exe, err := updateExe()
	if err != nil {
		return installTarget{}, "The running program could not be found."
	}
	switch runtime.GOOS {
	case "darwin":
		app := bundleOf(exe)
		if app == "" {
			return installTarget{}, "mormiPrint is not running from an .app bundle."
		}
		if !dirWritable(filepath.Dir(app)) {
			return installTarget{}, "The folder " + filepath.Dir(app) + " cannot be written to."
		}
		return installTarget{rel: rel, pkg: a, dest: app}, ""
	case "windows":
		if !installedByInstaller(exe) {
			return installTarget{}, "This copy was not installed by the installer (a copy from the zip)."
		}
		return installTarget{rel: rel, pkg: a, dest: exe}, ""
	case "linux":
		if !dirWritable(filepath.Dir(exe)) {
			return installTarget{}, "The folder " + filepath.Dir(exe) + " cannot be written to."
		}
		return installTarget{rel: rel, pkg: a, dest: exe}, ""
	}
	return installTarget{}, "There is no package for this system."
}

// bundleOf is the .app bundle that holds the program file ("" when none does).
func bundleOf(exe string) string {
	for d := filepath.Dir(exe); d != filepath.Dir(d); d = filepath.Dir(d) {
		if strings.HasSuffix(d, ".app") {
			return d
		}
	}
	return ""
}

// installedByInstaller: the program is where the Windows installer puts it (%LOCALAPPDATA%\Programs\mormiprint).
func installedByInstaller(exe string) bool {
	la := os.Getenv("LOCALAPPDATA")
	if la == "" {
		return false
	}
	want := filepath.Join(la, "Programs", "mormiprint")
	return strings.EqualFold(filepath.Clean(filepath.Dir(exe)), filepath.Clean(want))
}

// dirWritable tries to make (and remove) a file in dir.
func dirWritable(dir string) bool {
	f, err := os.CreateTemp(dir, ".mormiprint-write-test-")
	if err != nil {
		return false
	}
	name := f.Name()
	f.Close()
	os.Remove(name)
	return true
}

// checkForUpdates is the menu command. It runs in the background and talks to the user with the system's dialogs.
func (a *App) checkForUpdates() {
	if !updateBusy.TryLock() {
		return // a check or a download is already running
	}
	go func() {
		defer updateBusy.Unlock()
		a.runUpdateCheck()
	}()
}

func (a *App) runUpdateCheck() {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	rel, err := updateLatest(ctx)
	cancel()
	cur := updateNow()
	if err != nil {
		a.offerPage("Could not check for updates", err.Error())
		return
	}
	if !update.Newer(rel.Version(), cur) {
		wruntime.MessageDialog(a.ctx, wruntime.MessageDialogOptions{
			Type:    wruntime.InfoDialog,
			Title:   "mormiPrint is up to date",
			Message: "You have the latest version, " + cur + ".",
		})
		return
	}
	head := fmt.Sprintf("mormiPrint %s is available (you have %s).", rel.Version(), cur)
	t, why := installPlan(rel)
	if why != "" {
		a.offerPage("A new version is available", head+"\n\n"+why+" You can download it from the releases page.")
		return
	}
	msg := head
	if n := notesSummary(rel.Notes); n != "" {
		msg += "\n\n" + n
	}
	msg += "\n\nDownload and install it now? mormiPrint restarts when it is done."
	if !a.ask("A new version is available", msg, "Install and restart", "Not now") {
		return
	}
	if err := a.install(t); err != nil {
		a.offerPage("The update could not be installed", err.Error())
		return
	}
	wruntime.Quit(a.ctx) // the helper waits for this, then puts the new version in place and starts it
}

// install downloads the package, checks it against SHA256SUMS.txt and starts the helper that finishes the install.
func (a *App) install(t installTarget) error {
	rel := t.pkg
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Minute)
	defer cancel()
	sums, err := update.Sums(ctx, t.rel)
	if err != nil {
		return err
	}
	sum := sums[rel.Name]
	if sum == "" {
		return errors.New("SHA256SUMS.txt has no checksum for " + rel.Name)
	}
	dir, err := os.MkdirTemp("", "mormiprint-update-")
	if err != nil {
		return err
	}
	file := filepath.Join(dir, rel.Name)
	wruntime.EventsEmit(a.ctx, "update-progress", 0, rel.Size)
	last := time.Time{}
	err = update.Download(ctx, rel, sum, file, func(done, total int64) {
		if time.Since(last) > 200*time.Millisecond || done == total {
			last = time.Now()
			wruntime.EventsEmit(a.ctx, "update-progress", done, total)
		}
	})
	if err == nil {
		err = installStaged(t, file, dir)
	}
	if err != nil {
		os.RemoveAll(dir)
		wruntime.EventsEmit(a.ctx, "update-progress", -1, 0) // (the page hides the progress)
	}
	return err
}

// ask shows a question with two answers and says whether the first was chosen. Windows and Linux show Yes and No.
func (a *App) ask(title, msg, yes, no string) bool {
	opts := wruntime.MessageDialogOptions{Type: wruntime.QuestionDialog, Title: title, Message: msg}
	if runtime.GOOS == "darwin" {
		opts.Buttons, opts.DefaultButton, opts.CancelButton = []string{yes, no}, yes, no
	}
	ans, err := wruntime.MessageDialog(a.ctx, opts)
	return err == nil && (ans == yes || strings.EqualFold(ans, "yes"))
}

// offerPage says what went wrong (or why the app cannot install) and offers the releases page.
func (a *App) offerPage(title, msg string) {
	if a.ask(title, msg+"\n\nOpen the releases page?", "Open the releases page", "Close") {
		wruntime.BrowserOpenURL(a.ctx, releasesPage)
	}
}

// notesSummary is the start of the release notes as plain text, short enough for a dialog.
func notesSummary(notes string) string {
	notes = plainNotes(notes)
	r := []rune(notes)
	if len(r) <= notesMax {
		return notes
	}
	cut := notesMax
	for i := notesMax; i > notesMax/2; i-- { // end at a whole word when there is one near
		if unicode.IsSpace(r[i]) {
			cut = i
			break
		}
	}
	return strings.TrimSpace(string(r[:cut])) + "…"
}
