package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/Alif-fiansyah/sweepcli/internal/cleaner"
	"github.com/Alif-fiansyah/sweepcli/internal/system"
	"github.com/Alif-fiansyah/sweepcli/internal/ui"
)

func main() {
	reader := bufio.NewReader(os.Stdin)
	dryRun := true

	for {
		osName, ramInfo, diskInfo := system.GetQuickInfo()
		ui.RenderDashboard(osName, ramInfo, diskInfo, dryRun)

		fmt.Print("> Select > ")
		input, _ := reader.ReadString('\n')
		choice := strings.TrimSpace(input)

		switch choice {
		case "1":
			cleaner.QuickClean(dryRun)
			pause(reader)
		case "2":
			cleaner.PackageClean(dryRun)
			pause(reader)
		case "3":
			cleaner.FindLargeFiles()
			pause(reader)
		case "4":
			system.ManageProcesses(reader, dryRun)
			pause(reader)
		case "5":
			cleaner.CleanLogs(dryRun)
			pause(reader)
		case "6":
			cleaner.AnalyzeHomeDisk()
			pause(reader)
		case "7":
			cleaner.AppCacheCleaner(reader, dryRun)
			pause(reader)
		case "8":
			dryRun = !dryRun
		case "0":
			fmt.Println("\nSampai jumpa!")
			return
		default:
			fmt.Println("\nPilihan tidak valid.")
			pause(reader)
		}
	}
}

func pause(reader *bufio.Reader) {
	fmt.Print("\nTekan Enter untuk kembali...")
	reader.ReadString('\n')
}