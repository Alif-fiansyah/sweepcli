package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"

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
			fmt.Println("\n[Quick Clean] belum diimplementasikan. Tekan Enter...")
			reader.ReadString('\n')
		case "2":
			fmt.Println("\n[Package Cleaner] belum diimplementasikan. Tekan Enter...")
			reader.ReadString('\n')
		case "3":
			fmt.Println("\n[Large File Finder] belum diimplementasikan. Tekan Enter...")
			reader.ReadString('\n')
		case "4":
			fmt.Println("\n[RAM & Process Killer] belum diimplementasikan. Tekan Enter...")
			reader.ReadString('\n')
		case "5":
			fmt.Println("\n[Log Cleanup] belum diimplementasikan. Tekan Enter...")
			reader.ReadString('\n')
		case "6":
			fmt.Println("\n[Analyze Disk Usage] belum diimplementasikan. Tekan Enter...")
			reader.ReadString('\n')
		case "7":
			dryRun = !dryRun
		case "0":
			fmt.Println("\nSampai jumpa! 👋")
			return
		default:
			fmt.Println("\nPilihan tidak valid. Tekan Enter...")
			reader.ReadString('\n')
		}
	}
}