package ui

import (
	"fmt"
	"math/rand"

	"github.com/charmbracelet/lipgloss"
)

var (
	purple = lipgloss.Color("#BD93F9")
	cyan   = lipgloss.Color("#8BE9FD")
	gray   = lipgloss.Color("#6272A4")
	white  = lipgloss.Color("#F8F8F2")
	yellow = lipgloss.Color("#F1FA8C")
)

var tips = []string{
	"Dry-Run mode is ON by default so nothing gets deleted by accident.",
	"Browser & package caches can quietly eat gigabytes over time.",
	"Check Large File Finder before cleaning up manually.",
}

func RenderDashboard(osName, ramInfo, diskInfo string, dryRun bool) {
	// Clear screen
	fmt.Print("\033[H\033[2J")

	// Banner
	lineStyle := lipgloss.NewStyle().Foreground(cyan).Bold(true)
	titleStyle := lipgloss.NewStyle().Foreground(purple).Bold(true)

	fmt.Println(lineStyle.Render("──────────────────────────────────────────"))
	fmt.Println(titleStyle.Render(`
  ███████╗██╗    ██╗███████╗███████╗██████╗ 
  ██╔════╝██║    ██║██╔════╝██╔════╝██╔══██╗
  ███████╗██║ █╗ ██║█████╗  █████╗  ██████╔╝
  ╚════██║██║███╗██║██╔══╝  ██╔══╝  ██╔═══╝ 
  ███████║╚███╔███╔╝███████╗███████╗██║     
  ╚══════╝ ╚══╝╚══╝ ╚══════╝╚══════╝╚═╝     `))
	fmt.Println(lineStyle.Render("──────────────────────────────────────────"))

	// Info header
	infoStyle := lipgloss.NewStyle().Foreground(gray)
	valStyle := lipgloss.NewStyle().Foreground(white).Bold(true)
	dot := lipgloss.NewStyle().Foreground(purple).Render("●")

	fmt.Println(infoStyle.Render("system cleaner & optimizer • v0.1.0"))
	fmt.Println(infoStyle.Render("Created by Alif-fiansyah"))
	fmt.Printf("%s os   %s   %s ram  %s\n", dot, valStyle.Render(osName), dot, valStyle.Render(ramInfo))
	modeText := "OFF (Live)"
	if dryRun {
		modeText = "ON (Safe)"
	}
	fmt.Printf("%s disk %s   %s dry-run %s\n\n", dot, valStyle.Render(diskInfo), dot, valStyle.Render(modeText))

	// Menu Box
	numStyle := lipgloss.NewStyle().Foreground(cyan).Bold(true)
	items := []string{
		numStyle.Render("1") + "  ~  Quick Clean (cache, temp, trash)",
		numStyle.Render("2") + "  #  Package Cleaner",
		numStyle.Render("3") + "  /  Large File Finder",
		numStyle.Render("4") + "  !  RAM & Process Killer",
		numStyle.Render("5") + "  =  Log & Journal Cleanup",
		numStyle.Render("6") + "  *  Analyze Disk Usage",
		numStyle.Render("7") + "  @  Toggle Dry-Run Mode",
		numStyle.Render("0") + "  x  Exit",
	}

	box := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(gray).
		Padding(0, 2).
		Width(46)

	menuBody := ""
	for i, item := range items {
		menuBody += item
		if i < len(items)-1 {
			menuBody += "\n"
		}
	}

	label := lipgloss.NewStyle().Foreground(purple).Bold(true).Render("Menu")
	fmt.Println(label)
	fmt.Println(box.Render(menuBody))

	// Footer tip
	tip := tips[rand.Intn(len(tips))]
	fmt.Printf("\n%s %s\n\n", lipgloss.NewStyle().Foreground(yellow).Render("TIP:"), infoStyle.Render(tip))