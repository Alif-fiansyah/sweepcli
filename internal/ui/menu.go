package ui

import (
	"fmt"
	"math/rand"

	"github.com/charmbracelet/lipgloss"
)

// Palet warna terang & kontras untuk background transparan
var (
	borderDim = lipgloss.Color("#7F849C")
	textMain  = lipgloss.Color("#FFFFFF")
	textMuted = lipgloss.Color("#BAC2DE")
	accent    = lipgloss.Color("#74C7EC")
	green     = lipgloss.Color("#A6E3A1")
	peach     = lipgloss.Color("#FAB387")
	yellow    = lipgloss.Color("#F9E2AF")
)

var tips = []string{
	"Dry-Run mencegah file terhapus sebelum kamu sempat mengeceknya.",
	"Package Cleaner berjalan interaktif — tekan n jika ada dependensi penting.",
	"Jalankan Analyze Disk Usage secara berkala untuk melacak folder bengkak.",
}

func RenderDashboard(osName, ramInfo, diskInfo string, dryRun bool) {
	fmt.Print("\033[H\033[2J")

	// Banner SWEEP yang tegas
	banner := lipgloss.NewStyle().
		Foreground(accent).
		Bold(true).
		Render(`
  ███████╗██╗    ██╗███████╗███████╗██████╗ 
  ██╔════╝██║    ██║██╔════╝██╔════╝██╔══██╗
  ███████╗██║ █╗ ██║█████╗  █████╗  ██████╔╝
  ╚════██║██║███╗██║██╔══╝  ██╔══╝  ██╔═══╝ 
  ███████║╚███╔███╔╝███████╗███████╗██║     
  ╚══════╝ ╚══╝╚══╝ ╚══════╝╚══════╝╚═╝     `)

	subtitle := lipgloss.NewStyle().
		Foreground(textMuted).
		Render("  system cleaner & optimizer  •  v0.2.0  •  by Alif-fiansyah")

	fmt.Println(banner)
	fmt.Println(subtitle)
	fmt.Println()

	// Satu baris status bar yang sejajar pas dengan menu box (lebar 60)
	modeVal := "SAFE"
	modeCol := green
	if !dryRun {
		modeVal = "LIVE"
		modeCol = peach
	}

	kStyle := lipgloss.NewStyle().Foreground(textMuted)
	vStyle := lipgloss.NewStyle().Foreground(textMain).Bold(true)
	sep := lipgloss.NewStyle().Foreground(borderDim).Render("  │  ")

	statsContent := fmt.Sprintf(
		"%s %s%s%s %s%s%s %s%s%s %s",
		kStyle.Render("OS"), vStyle.Render(osName), sep,
		kStyle.Render("RAM"), vStyle.Render(ramInfo), sep,
		kStyle.Render("DISK"), vStyle.Render(diskInfo), sep,
		kStyle.Render("MODE"), lipgloss.NewStyle().Foreground(modeCol).Bold(true).Render(modeVal),
	)

	statsBox := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(borderDim).
		Padding(0, 2).
		Width(60).
		Render(statsContent)

	fmt.Println(lipgloss.NewStyle().MarginLeft(2).Render(statsBox))
	fmt.Println()

	// Menu items dengan ikon Nerd Font + deskripsi pendek
	row := func(num, icon, title, desc string) string {
		n := lipgloss.NewStyle().Foreground(accent).Bold(true).Width(3).Render(num)
		i := lipgloss.NewStyle().Foreground(accent).Width(3).Render(icon)
		t := lipgloss.NewStyle().Foreground(textMain).Bold(true).Width(22).Render(title)
		d := lipgloss.NewStyle().Foreground(textMuted).Render(desc)
		return n + i + t + d
	}

	items := []string{
		row("1", "󰃢", "Quick Clean", "cache, thumbnails & trash"),
		row("2", "󰏗", "Package Cleaner", "yay / pacman / apt cleanup"),
		row("3", "󰈞", "Large File Finder", "top 10 files >= 50 MB in ~"),
		row("4", "󰍛", "RAM & Processes", "inspect & kill heavy tasks"),
		row("5", "󰆴", "Log & Journal", "vacuum systemd logs to 100M"),
		row("6", "󰋊", "Disk Usage", "folder breakdown in ~"),
		row("7", "󰆍", "App & Dev Cache", "browser, go, npm, spotify"),
		"",
		row("8", "󰒓", "Toggle Mode", "switch SAFE (dry-run) / LIVE"),
		row("0", "󰈆", "Exit", "close sweep"),
	}

	menuBody := ""
	for idx, item := range items {
		menuBody += item
		if idx < len(items)-1 {
			menuBody += "\n"
		}
	}

	menuBox := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(borderDim).
		Padding(1, 2).
		Width(60).
		Render(menuBody)

	fmt.Println(lipgloss.NewStyle().MarginLeft(2).Render(menuBox))

	// Footer tip minimalis
	tip := tips[rand.Intn(len(tips))]
	tipLine := lipgloss.NewStyle().Foreground(yellow).Render("  󰌵 ") +
		lipgloss.NewStyle().Foreground(textMuted).Italic(true).Render(tip)
	fmt.Printf("\n%s\n\n", tipLine)
}