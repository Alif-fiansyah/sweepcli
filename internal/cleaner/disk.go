package cleaner

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"

	"github.com/charmbracelet/lipgloss"
)

type DirUsage struct {
	Name string
	Size int64
}

func AnalyzeHomeDisk() {
	home, err := os.UserHomeDir()
	if err != nil {
		fmt.Println("Gagal menemukan home directory:", err)
		return
	}

	fmt.Printf("\nScanning %s ...\n\n", home)

	entries, err := os.ReadDir(home)
	if err != nil {
		fmt.Println("Gagal membaca folder:", err)
		return
	}

	var results []DirUsage
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		path := filepath.Join(home, entry.Name())
		size := getDirSize(path)
		if size > 10*1024*1024 { // Tampilkan yang > 10 MB biar nggak penuh
			results = append(results, DirUsage{Name: entry.Name(), Size: size})
		}
	}

	sort.Slice(results, func(i, j int) bool {
		return results[i].Size > results[j].Size
	})

	titleStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("#BD93F9")).Bold(true)
	sizeStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("#8BE9FD")).Bold(true)

	fmt.Println(titleStyle.Render("Top Folders in ~ (> 10 MB):"))
	fmt.Println("────────────────────────────────────")
	limit := 12
	if len(results) < limit {
		limit = len(results)
	}
	for i := 0; i < limit; i++ {
		r := results[i]
		fmt.Printf("  %-22s %s\n", r.Name, sizeStyle.Render(formatBytes(r.Size)))
	}
	fmt.Println("────────────────────────────────────")
}

func getDirSize(path string) int64 {
	var size int64
	_ = filepath.WalkDir(path, func(_ string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return nil
		}
		if info, err := d.Info(); err == nil {
			size += info.Size()
		}
		return nil
	})
	return size
}

func formatBytes(b int64) string {
	const unit = 1024
	if b < unit {
		return fmt.Sprintf("%d B", b)
	}
	div, exp := int64(unit), 0
	for n := b / unit; n >= unit; n /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.2f %cB", float64(b)/float64(div), "KMGTPE"[exp])
}