package system

import (
	"fmt"
	"runtime"

	"github.com/shirou/gopsutil/v3/disk"
	"github.com/shirou/gopsutil/v3/mem"
)

func GetQuickInfo() (osName, ramInfo, diskInfo string) {
	osName = runtime.GOOS

	if v, err := mem.VirtualMemory(); err == nil {
		ramInfo = fmt.Sprintf("%.1f/%.1fG", float64(v.Used)/1e9, float64(v.Total)/1e9)
	} else {
		ramInfo = "N/A"
	}

	path := "/"
	if runtime.GOOS == "windows" {
		path = "C:\\"
	}
	if d, err := disk.Usage(path); err == nil {
		diskInfo = fmt.Sprintf("%.1fG free", float64(d.Free)/1e9)
	} else {
		diskInfo = "N/A"
	}

	return osName, ramInfo, diskInfo
}