package executor

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// c1Text is Contract C1 spelled out independently of the production constant,
// so rewording the constant fails this test.
const c1Text = "PowerShell 7 (pwsh) was not found on PATH. The Vectrify runner requires PowerShell 7 on Windows. Install it machine-wide (winget install --id Microsoft.PowerShell --source winget --scope machine), then restart the service (reboot if it still fails)."

// stubShellRequire swaps the platform and PATH lookup for one test and
// returns the names lookPath was asked for.
func stubShellRequire(t *testing.T, goos string, lookErr error) *[]string {
	t.Helper()
	origLook, origGOOS := lookPath, shellGOOS
	t.Cleanup(func() { lookPath, shellGOOS = origLook, origGOOS })
	var asked []string
	lookPath = func(file string) (string, error) {
		asked = append(asked, file)
		if lookErr != nil {
			return "", lookErr
		}
		return `C:\Program Files\PowerShell\7\pwsh.exe`, nil
	}
	shellGOOS = goos
	return &asked
}

func TestRequireWindowsShell_FoundReturnsNil(t *testing.T) {
	asked := stubShellRequire(t, "windows", nil)
	if err := RequireWindowsShell(); err != nil {
		t.Fatalf("RequireWindowsShell() = %v, want nil", err)
	}
	if len(*asked) != 1 || (*asked)[0] != "pwsh" {
		t.Errorf("lookPath calls = %v, want exactly [pwsh]", *asked)
	}
}

func TestRequireWindowsShell_MissingReturnsExactC1Text(t *testing.T) {
	stubShellRequire(t, "windows", errors.New("executable file not found in %PATH%"))
	err := RequireWindowsShell()
	if err == nil {
		t.Fatal("RequireWindowsShell() = nil, want an error when pwsh is not found")
	}
	if err.Error() != c1Text {
		t.Errorf("error text mismatch:\n got %q\nwant %q", err.Error(), c1Text)
	}
}

func TestRequireWindowsShell_NonWindowsSkipsLookup(t *testing.T) {
	for _, goos := range []string{"linux", "darwin"} {
		asked := stubShellRequire(t, goos, errors.New("must not be consulted"))
		if err := RequireWindowsShell(); err != nil {
			t.Errorf("%s: RequireWindowsShell() = %v, want nil", goos, err)
		}
		if len(*asked) != 0 {
			t.Errorf("%s: lookPath was called: %v", goos, *asked)
		}
	}
}

func TestWinShellExeIsPwsh(t *testing.T) {
	if winShellExe != "pwsh" {
		t.Errorf("winShellExe = %q, want pwsh", winShellExe)
	}
}

// main.go ordering pin (like the API's inspect.getsource pins): the startup
// check must run AFTER -version, -install-browsers and the watchdog branch
// (all of which must work on a machine without pwsh) and BEFORE the
// "starting" log line.
func TestMainGo_StartupCheckOrder(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join("..", "main.go"))
	if err != nil {
		t.Fatal(err)
	}
	src := strings.ReplaceAll(string(raw), "\r\n", "\n")

	idx := func(needle string) int {
		t.Helper()
		if n := strings.Count(src, needle); n != 1 {
			t.Fatalf("main.go: %q occurs %d times, want exactly 1", needle, n)
		}
		return strings.Index(src, needle)
	}
	version := idx("if *showVersion {")
	install := idx("if *installBrowsers {")
	watchdog := idx("if *watchdog {")
	check := idx("executor.RequireWindowsShell()")
	starting := idx(`log.Info("vectrify agent runner starting"`)

	if !(version < check && install < check && watchdog < check && check < starting) {
		t.Errorf("startup check misplaced: version=%d install=%d watchdog=%d check=%d starting=%d; want check after the first three and before the starting log",
			version, install, watchdog, check, starting)
	}
	// The failure path must exit non-zero and log as the contract says.
	block := src[check:starting]
	for _, want := range []string{`log.Error("startup check failed", "err", err)`, "os.Stderr", "os.Exit(1)"} {
		if !strings.Contains(block, want) {
			t.Errorf("startup check failure path missing %q", want)
		}
	}
}
