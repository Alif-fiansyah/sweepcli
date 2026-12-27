package cleaner

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"

	"github.com/charmbracelet/lipgloss"
)

type FileEntry struct {
	Path string
	Size int64
}

func FindLargeFiles() {
	home, err := os.UserHomeDir()
	if err != nil {
		fmt.Println("Gagal menemukan home directory:", err)
		return
	}

	fmt.Printf("\nScanning file terbesar di %s ...\n\n", home)

	var files []FileEntry
	_ = filepath.WalkDir(home, func(path string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return nil
		}
		info, err := d.Info()
		if err != nil {
			return nil
		}
		if info.Size() >= 50*1024*1024 { // Minimal 50 MB
			files = append(files, FileEntry{Path: path, Size: info.Size()})
		}
		return nil
	})

	sort.Slice(files, func(i, j int) bool {
		return files[i].Size > files[j].Size
	})

	titleStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("#BD93F9")).Bold(true)
	sizeStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("#8BE9FD")).Bold(true)

	fmt.Println(titleStyle.Render("Top 10 Large Files (>= 50 MB):"))
	fmt.Println("────────────────────────────────────")
	if len(files) == 0 {
		fmt.Println("  Tidak ada file >= 50 MB ditemukan.")
		return
	}
	limit := 10
	if len(files) < limit {
		limit = len(files)
	}
	for i := 0; i < limit; i++ {
		f := files[i]
		fmt.Printf("  %2d. %s  %s\n", i+1, sizeStyle.Render(fmt.Sprintf("%9s", formatBytes(f.Size))), f.Path)
	}
	fmt.Println("────────────────────────────────────")
}