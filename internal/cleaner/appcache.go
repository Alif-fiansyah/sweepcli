package cleaner

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"

	"github.com/charmbracelet/lipgloss"
)

type CacheTarget struct {
	Label string
	Path  string
	Size  int64
}

func getAppCacheCandidates(home string) []struct {
	Label string
	Path  string
} {
	switch runtime.GOOS {
	case "linux":
		return []struct{ Label, Path string }{
			{"Brave Browser", filepath.Join(home, ".cache", "BraveSoftware")},
			{"Google Chrome", filepath.Join(home, ".cache", "google-chrome")},
			{"Firefox", filepath.Join(home, ".cache", "mozilla")},
			{"Spotify", filepath.Join(home, ".cache", "spotify")},
			{"Go Build Cache", filepath.Join(home, ".cache", "go-build")},
			{"npm Cache", filepath.Join(home, ".npm", "_cacache")},
			{"pip Cache", filepath.Join(home, ".cache", "pip")},
			{"VS Code cpptools", filepath.Join(home, ".cache", "vscode-cpptools")},
			{"Discord Cache", filepath.Join(home, ".config", "discord", "Cache")},
		}
	case "darwin":
		caches := filepath.Join(home, "Library", "Caches")
		return []struct{ Label, Path string }{
			{"Brave Browser", filepath.Join(caches, "BraveSoftware")},
			{"Google Chrome", filepath.Join(caches, "Google", "Chrome")},
			{"Firefox", filepath.Join(caches, "Firefox")},
			{"Spotify", filepath.Join(caches, "com.spotify.client")},
			{"Go Build Cache", filepath.Join(caches, "go-build")},
			{"npm Cache", filepath.Join(home, ".npm", "_cacache")},
			{"pip Cache", filepath.Join(caches, "pip")},
			{"Discord Cache", filepath.Join(home, "Library", "Application Support", "discord", "Cache")},
		}
	case "windows":
		local := os.Getenv("LOCALAPPDATA")
		roaming := os.Getenv("APPDATA")
		return []struct{ Label, Path string }{
			{"Brave Browser", filepath.Join(local, "BraveSoftware", "Brave-Browser", "User Data", "Default", "Cache")},
			{"Google Chrome", filepath.Join(local, "Google", "Chrome", "User Data", "Default", "Cache")},
			{"Spotify", filepath.Join(local, "Spotify", "Storage")},
			{"Go Build Cache", filepath.Join(local, "go-build")},
			{"npm Cache", filepath.Join(local, "npm-cache")},
			{"pip Cache", filepath.Join(local, "pip", "Cache")},
			{"Discord Cache", filepath.Join(roaming, "discord", "Cache")},
		}
	}
	return nil
}

func AppCacheCleaner(reader *bufio.Reader, dryRun bool) {
	home, err := os.UserHomeDir()
	if err != nil {
		fmt.Println("Gagal menemukan home directory:", err)
		return
	}

	var found []CacheTarget
	for _, c := range getAppCacheCandidates(home) {
		if c.Path == "" {
			continue
		}
		if info, err := os.Stat(c.Path); err == nil && info.IsDir() {
			size := getDirSize(c.Path)
			if size > 1024*1024 {
				found = append(found, CacheTarget{
					Label: c.Label,
					Path:  c.Path,
					Size:  size,
				})
			}
		}
	}

	titleStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("#74C7EC")).Bold(true)
	sizeStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("#F9E2AF")).Bold(true)

	fmt.Println("\n" + titleStyle.Render("Browser & Dev Cache Cleaner ("+runtime.GOOS+")"))
	fmt.Println("────────────────────────────────────────────")

	if len(found) == 0 {
		fmt.Println("  Tidak ada cache aplikasi besar yang ditemukan (> 1 MB).")
		return
	}

	var total int64
	for i, t := range found {
		total += t.Size
		fmt.Printf("  [%d] %-22s %s\n", i+1, t.Label, sizeStyle.Render(fmt.Sprintf("%10s", formatBytes(t.Size))))
	}
	fmt.Printf("  [a] %-22s %s\n", "Bersihkan SEMUA", sizeStyle.Render(fmt.Sprintf("%10s", formatBytes(total))))
	fmt.Println("────────────────────────────────────────────")

	fmt.Print("Pilih nomor / 'a' untuk semua (Enter untuk batal): ")
	input, _ := reader.ReadString('\n')
	choice := strings.TrimSpace(strings.ToLower(input))
	if choice == "" {
		return
	}

	var targets []CacheTarget
	if choice == "a" {
		targets = found
	} else {
		idx, err := strconv.Atoi(choice)
		if err != nil || idx < 1 || idx > len(found) {
			fmt.Println("Pilihan tidak valid.")
			return
		}
		targets = []CacheTarget{found[idx-1]}
	}

	fmt.Println()
	for _, t := range targets {
		if dryRun {
			fmt.Printf("  [DRY-RUN] Akan membersihkan %s (%s)\n", t.Label, formatBytes(t.Size))
		} else {
			if err := clearDirContents(t.Path); err != nil {
				fmt.Printf("  [ERROR] %s: %v\n", t.Label, err)
			} else {
				fmt.Printf("  [OK] %s dibersihkan (%s)\n", t.Label, formatBytes(t.Size))
			}
		}
	}
	if dryRun {
		fmt.Println("\n  Matikan SAFE mode di menu 8 untuk benar-benar menghapus.")
	}
}