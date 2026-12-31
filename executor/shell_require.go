package executor

// shell_require.go — the startup check that the Windows shell exists.
//
// Every Windows shell command runs through `pwsh` (PowerShell 7), resolved by
// bare name from the machine PATH (the runner service has no user PATH).
// main.go calls RequireWindowsShell right after the watchdog branch so a
// runner without pwsh refuses to start instead of accepting commands it can
// never run. There is deliberately no fallback to Windows PowerShell 5.1.

import (
	"errors"
	"os/exec"
	"runtime"
)

// errWinShellMissing is the exact startup error (Contract C1). Do not reword.
const errWinShellMissing = "PowerShell 7 (pwsh) was not found on PATH. The Vectrify runner requires PowerShell 7 on Windows. Install it machine-wide (winget install --id Microsoft.PowerShell --source winget --scope machine), then restart the service (reboot if it still fails)."

// lookPath and shellGOOS are vars so tests can stub the PATH lookup and the
// platform.
var (
	lookPath  = exec.LookPath
	shellGOOS = runtime.GOOS
)

// RequireWindowsShell returns an error when running on Windows and pwsh is not
// on PATH. On every other OS it returns nil without looking anything up.
func RequireWindowsShell() error {
	if shellGOOS != "windows" {
		return nil
	}
	if _, err := lookPath(winShellExe); err != nil {
		return errors.New(errWinShellMissing)
	}
	return nil
}
