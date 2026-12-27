package cleaner

import (
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"strings"
)

func PackageClean(dryRun bool) {
	fmt.Println("\nPackage Cleaner (Interactive Mode)")
	fmt.Println("────────────────────────────────────")

	switch runtime.GOOS {
	case "linux":
		if hasCmd("yay") {
			runOrPreview("yay -Yc", dryRun, "Hapus orphan packages (yay)")
			runOrPreview("yay -Sc", dryRun, "Bersihkan cache AUR & pacman")
			return
		}
		if hasCmd("pacman") {
			runOrPreview("sudo pacman -Sc", dryRun, "Bersihkan cache pacman")
			return
		}
		if hasCmd("apt") {
			runOrPreview("sudo apt autoremove", dryRun, "Hapus package tidak terpakai (apt)")
			runOrPreview("sudo apt clean", dryRun, "Bersihkan cache apt")
			return
		}
	case "darwin":
		if hasCmd("brew") {
			runOrPreview("brew cleanup", dryRun, "Bersihkan cache & versi lama Homebrew")
			runOrPreview("brew autoremove", dryRun, "Hapus dependensi tidak terpakai")
			return
		}
	case "windows":
		if hasCmd("choco") {
			runOrPreview("choco cache clear", dryRun, "Bersihkan cache Chocolatey")
			return
		}
		if hasCmd("winget") {
			fmt.Println("  • winget tidak memiliki cache cleaner otomatis bawaan.")
			fmt.Println("    Gunakan Quick Clean (menu 1) untuk membersihkan file installer sementara.")
			return
		}
	}

	fmt.Println("  Package manager yang didukung tidak terdeteksi di", runtime.GOOS)
}

func hasCmd(name string) bool {
	_, err := exec.LookPath(name)
	return err == nil
}

func runOrPreview(command string, dryRun bool, label string) {
	fmt.Printf("\n  • %s: `%s`\n", label, command)
	if dryRun {
		fmt.Println("    [DRY-RUN] dilewati.")
		return
	}
	parts := strings.Fields(command)
	cmd := exec.Command(parts[0], parts[1:]...)
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	if err := cmd.Run(); err != nil {
		fmt.Printf("    Dibatalkan atau error: %v\n", err)
		return
	}
	fmt.Println("    Selesai.")
}