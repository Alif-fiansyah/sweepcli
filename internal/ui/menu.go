package ui

import (
	"fmt"
	"math/rand"
	"os"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/shirou/gopsutil/v3/disk"
	"github.com/shirou/gopsutil/v3/mem"
)

var (
	borderDim = lipgloss.Color("#7F849C")
	textMain  = lipgloss.Color("#FFFFFF")
	textMuted = lipgloss.Color("#BAC2DE")
	accent    = lipgloss.Color("#74C7EC")
	green     = lipgloss.Color("#A6E3A1")
	yellow    = lipgloss.Color("#F9E2AF")
	peach     = lipgloss.Color("#FAB387")
	darkText  = lipgloss.Color("#11111B")
)

var tips = []string{
	"SAFE mode mencegah file terhapus sebelum kamu sempat mengeceknya.",
	"Package Cleaner interaktif — tekan n jika ada dependensi penting.",
	"Cek App & Dev Cache (menu 7) untuk menghemat ruang dengan cepat.",
}

// Progress bar tegas dengan kurung siku & warna otomatis
func barBracket(percent float64, width int) string {
	if percent < 0 {
		percent = 0
	}
	if percent > 100 {
		percent = 100
	}
	filled := int((percent / 100.0) * float64(width))
	if filled > width {
		filled = width
	}

	col := green
	if percent >= 90 {
		col = peach
	} else if percent >= 70 {
		col = yellow
	}

	bracket := lipgloss.NewStyle().Foreground(borderDim)
	fill := lipgloss.NewStyle().Foreground(col).Render(strings.Repeat("=", filled))
	empty := lipgloss.NewStyle().Foreground(borderDim).Render(strings.Repeat("-", width-filled))
	pct := lipgloss.NewStyle().Foreground(col).Bold(true).Render(fmt.Sprintf("%2.0f%%", percent))

	return bracket.Render("[") + fill + empty + bracket.Render("]") + " " + pct
}

func RenderDashboard(osName, ramInfo, diskInfo string, dryRun bool) {
	fmt.Print("\033[H\033[2J")

	const boxWidth = 66

	var ramPct, diskPct float64
	if vm, err := mem.VirtualMemory(); err == nil {
		ramPct = vm.UsedPercent
	}
	home, _ := os.UserHomeDir()
	if du, err := disk.Usage(home); err == nil {
		diskPct = du.UsedPercent
	}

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

	modeBadge := lipgloss.NewStyle().
		Background(green).
		Foreground(darkText).
		Bold(true).
		Padding(0, 1).
		Render("SAFE")
	if !dryRun {
		modeBadge = lipgloss.NewStyle().
			Background(peach).
			Foreground(darkText).
			Bold(true).
			Padding(0, 1).
			Render("LIVE")
	}

	k := lipgloss.NewStyle().Foreground(textMuted)
	v := lipgloss.NewStyle().Foreground(textMain).Bold(true)
	dot := lipgloss.NewStyle().Foreground(borderDim).Render("  •  ")

	// Baris 1: info ringkas + badge (tanpa duplikasi label RAM)
	topLine := fmt.Sprintf(
		"%s %s%s%s %s%s%s %s%s%s",
		k.Render("OS"), v.Render(osName), dot,
		k.Render("RAM"), v.Render(ramInfo), dot,
		k.Render("FREE"), v.Render(diskInfo), dot,
		modeBadge,
	)

	// Baris 2: bar rapi dengan batas jelas [=---]
	barLine := fmt.Sprintf(
		"%s %s    %s %s",
		k.Render("RAM"), barBracket(ramPct, 12),
		k.Render("DISK"), barBracket(diskPct, 12),
	)

	statsBox := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(borderDim).
		Padding(0, 2).
		Width(boxWidth).
		Align(lipgloss.Center).
		Render(topLine + "\n" + barLine)

	fmt.Println(lipgloss.NewStyle().MarginLeft(2).Render(statsBox))
	fmt.Println()

	section := func(label string) string {
		return lipgloss.NewStyle().Foreground(accent).Bold(true).Render(label)
	}

	row := func(num, icon, title, desc string) string {
		n := lipgloss.NewStyle().Foreground(textMuted).Width(4).Render("[" + num + "]")
		i := lipgloss.NewStyle().Foreground(accent).Width(3).Render(icon)
		t := lipgloss.NewStyle().Foreground(textMain).Bold(true).Width(21).Render(title)
		d := lipgloss.NewStyle().Foreground(textMuted).Render(desc)
		return n + i + t + d
	}

	divider := lipgloss.NewStyle().
		Foreground(borderDim).
		Render(strings.Repeat("─", boxWidth-4))

	items := []string{
		section("CLEANUP"),
		row("1", "󰃢", "Quick Clean", "temp files, cache & trash"),
		row("2", "󰏗", "Package Cleaner", "pacman / apt / brew / choco"),
		row("5", "󰆴", "Log & Temp Cleanup", "system logs & temp files"),
		row("7", "󰆍", "App & Dev Cache", "browser, go, npm, spotify"),
		"",
		section("INSPECT"),
		row("3", "󰈞", "Large File Finder", "top 10 files >= 50 MB"),
		row("4", "󰍛", "RAM & Processes", "inspect & kill heavy tasks"),
		row("6", "󰋊", "Disk Usage", "home folder breakdown"),
		"",
		divider,
		row("8", "󰒓", "Toggle Mode", "switch SAFE / LIVE"),
		row("0", "󰈆", "Exit", "close sweep"),
	}

	menuBox := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(borderDim).
		Padding(1, 2).
		Width(boxWidth).
		Render(strings.Join(items, "\n"))

	fmt.Println(lipgloss.NewStyle().MarginLeft(2).Render(menuBox))

	tip := tips[rand.Intn(len(tips))]
	tipLine := lipgloss.NewStyle().Foreground(yellow).Render("  󰌵 ") +
		lipgloss.NewStyle().Foreground(textMuted).Italic(true).Render(tip)
	fmt.Printf("\n%s\n\n", tipLine)
}