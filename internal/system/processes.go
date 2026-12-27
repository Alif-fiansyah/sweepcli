package system

import (
	"bufio"
	"fmt"
	"os"
	"sort"
	"strconv"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/shirou/gopsutil/v3/process"
)

type ProcInfo struct {
	PID   int32
	Name  string
	MemMB float64
}

func ManageProcesses(reader *bufio.Reader, dryRun bool) {
	procs, err := process.Processes()
	if err != nil {
		fmt.Println("Gagal membaca daftar proses:", err)
		return
	}

	var list []ProcInfo
	for _, p := range procs {
		memInfo, err := p.MemoryInfo()
		if err != nil || memInfo == nil {
			continue
		}
		name, _ := p.Name()
		list = append(list, ProcInfo{
			PID:   p.Pid,
			Name:  name,
			MemMB: float64(memInfo.RSS) / 1024 / 1024,
		})
	}

	sort.Slice(list, func(i, j int) bool {
		return list[i].MemMB > list[j].MemMB
	})

	titleStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("#74C7EC")).Bold(true)
	fmt.Println("\n" + titleStyle.Render("Top 10 RAM-Consuming Processes:"))
	fmt.Println("────────────────────────────────────")
	limit := 10
	if len(list) < limit {
		limit = len(list)
	}
	for i := 0; i < limit; i++ {
		fmt.Printf("  [%2d] PID %-6d  %8.1f MB   %s\n", i+1, list[i].PID, list[i].MemMB, list[i].Name)
	}
	fmt.Println("────────────────────────────────────")

	fmt.Print("Masukkan PID yang ingin di-kill (Enter untuk batal): ")
	input, _ := reader.ReadString('\n')
	input = strings.TrimSpace(input)
	if input == "" {
		return
	}

	pid, err := strconv.Atoi(input)
	if err != nil {
		fmt.Println("PID tidak valid.")
		return
	}

	if dryRun {
		fmt.Printf("[DRY-RUN] Akan menghentikan proses PID %d.\n", pid)
		return
	}

	proc, err := os.FindProcess(pid)
	if err != nil {
		fmt.Println("Proses tidak ditemukan:", err)
		return
	}
	if err := proc.Kill(); err != nil {
		fmt.Println("Gagal menghentikan proses:", err)
		return
	}
	fmt.Printf("Proses PID %d berhasil dihentikan.\n", pid)
}