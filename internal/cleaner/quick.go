package cleaner

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"

	"github.com/charmbracelet/lipgloss"
)

func QuickClean(dryRun bool) {
	home, err := os.UserHomeDir()
	if err != nil {
		fmt.Println("Gagal menemukan home directory:", err)
		return
	}

	var targets []string
	switch runtime.GOOS {
	case "linux":
		targets = []string{
			filepath.Join(home, ".cache", "thumbnails"),
			filepath.Join(home, ".local", "share", "Trash", "files"),
			filepath.Join(home, ".local", "share", "Trash", "info"),
		}
	case "darwin": // macOS
		targets = []string{
			filepath.Join(home, ".Trash"),
			filepath.Join(home, "Library", "Caches"),
		}
	case "windows":
		tempDir := os.TempDir()
		localApp := os.Getenv("LOCALAPPDATA")
		targets = []string{tempDir}
		if localApp != "" {
			targets = append(targets, filepath.Join(localApp, "Temp"))
		}
	}

	titleStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("#74C7EC")).Bold(true)
	fmt.Println("\n" + titleStyle.Render("Quick Clean Targets ("+runtime.GOOS+"):"))
	fmt.Println("────────────────────────────────────")

	var totalBytes int64
	for _, t := range targets {
		if _, err := os.Stat(t); os.IsNotExist(err) {
			continue
		}
		size := getDirSize(t)
		totalBytes += size
		status := "akan dihapus"
		if !dryRun {
			if err := clearDirContents(t); err != nil {
				status = "sebagian dilewati / error"
			} else {
				status = "berhasil dibersihkan"
			}
		}
		fmt.Printf("  %-40s %10s  (%s)\n", t, formatBytes(size), status)
	}

	fmt.Println("────────────────────────────────────")
	if dryRun {
		fmt.Printf("  [DRY-RUN] Total yang bisa dibersihkan: %s\n", formatBytes(totalBytes))
		fmt.Println("  Matikan SAFE mode di menu 8 untuk benar-benar menghapus.")
	} else {
		fmt.Printf("  Selesai! Total dibersihkan: %s\n", formatBytes(totalBytes))
	}
}

func clearDirContents(dir string) error {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return err
	}
	var lastErr error
	for _, e := range entries {
		if err := os.RemoveAll(filepath.Join(dir, e.Name())); err != nil {
			lastErr = err // lanjutkan meski ada file yang sedang dipakai OS
		}
	}
	return lastErr
}