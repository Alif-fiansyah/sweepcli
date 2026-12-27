package cleaner

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
)

func CleanLogs(dryRun bool) {
	fmt.Println("\nLog & Journal Cleanup (" + runtime.GOOS + ")")
	fmt.Println("────────────────────────────────────")

	switch runtime.GOOS {
	case "linux":
		if !hasCmd("journalctl") {
			fmt.Println("  journalctl tidak ditemukan di sistem ini.")
			return
		}
		runOrPreview("sudo journalctl --vacuum-size=100M", dryRun, "Pangkas systemd journal ke maksimal 100 MB")
	case "darwin":
		home, _ := os.UserHomeDir()
		logDir := filepath.Join(home, "Library", "Logs")
		size := getDirSize(logDir)
		fmt.Printf("  • Log user macOS: %s (%s)\n", logDir, formatBytes(size))
		if dryRun {
			fmt.Println("    [DRY-RUN] dilewati.")
			return
		}
		if err := clearDirContents(logDir); err != nil {
			fmt.Printf("    Sebagian gagal dihapus: %v\n", err)
		} else {
			fmt.Println("    Selesai.")
		}
	case "windows":
		winTemp := filepath.Join(os.Getenv("SystemRoot"), "Temp")
		size := getDirSize(winTemp)
		fmt.Printf("  • Windows system temp/logs: %s (%s)\n", winTemp, formatBytes(size))
		if dryRun {
			fmt.Println("    [DRY-RUN] dilewati.")
			return
		}
		if err := clearDirContents(winTemp); err != nil {
			fmt.Printf("    Sebagian file sedang dipakai OS / butuh Run as Admin.\n")
		} else {
			fmt.Println("    Selesai.")
		}
	}
}