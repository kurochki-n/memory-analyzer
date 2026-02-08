package main

import (
	"fmt"
	"os"
	"os/exec"
	"os/signal"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"syscall"
	"time"
)

// MemoryReader предоставляет интерфейс для чтения информации о памяти системы и процессов.
// Реализации этого интерфейса зависят от операционной системы.
type MemoryReader interface {
	// ReadSystemMemory возвращает информацию о системной памяти
	ReadSystemMemory() (SystemMemoryInfo, error)
	// GetProcessList возвращает список PID всех запущенных процессов
	GetProcessList() ([]int, error)
	// ReadProcessMemory возвращает объем памяти, используемый процессом с указанным PID
	ReadProcessMemory(pid int) (uint64, error)
}

// ProcessInfo содержит информацию о процессе
type ProcessInfo struct {
	PID         int    // Идентификатор процесса
	Name        string // Имя процесса
	MemoryUsage uint64 // Использование памяти в байтах
}

// SystemMemoryInfo содержит информацию о системной памяти
type SystemMemoryInfo struct {
	TotalMemory     uint64 // Общий объем памяти в байтах
	FreeMemory      uint64 // Свободная память в байтах
	AvailableMemory uint64 // Доступная память в байтах (включая кеш)
	SwapTotal       uint64 // Общий объем swap в байтах
	SwapFree        uint64 // Свободный swap в байтах
}

// DarwinMemoryReader реализует MemoryReader для macOS (Darwin)
type DarwinMemoryReader struct{}

func (d *DarwinMemoryReader) GetProcessList() ([]int, error) {
	cmd := exec.Command("ps", "-e", "-o", "pid=")
	out, err := cmd.Output()
	if err != nil {
		return nil, err
	}

	pids := strings.Split(string(out), "\n")
	intPids := []int{}
	for _, pid := range pids {
		if pid != "" {
			intPid, err := strconv.Atoi(pid)
			if err == nil {
				intPids = append(intPids, intPid)
			}
		}
	}

	return intPids, nil
}

func (d *DarwinMemoryReader) ReadProcessMemory(pid int) (uint64, error) {
	cmd := exec.Command("ps", "-p", strconv.Itoa(pid), "-o", "rss=")
	out, err := cmd.Output()
	if err != nil {
		return 0, err
	}

	rss, err := strconv.Atoi(string(out))
	if err != nil {
		return 0, err
	}

	return uint64(rss) * 1024, nil
}

func (d *DarwinMemoryReader) ReadSystemMemory() (SystemMemoryInfo, error) {
	cmd := exec.Command("sysctl", "-n", "hw.memsize")
	out, err := cmd.Output()
	if err != nil {
		return SystemMemoryInfo{}, err
	}

	totalMemory, err := strconv.Atoi(string(out))
	if err != nil {
		return SystemMemoryInfo{}, err
	}

	cmd = exec.Command("vm_stat")
	out, err = cmd.Output()
	if err != nil {
		return SystemMemoryInfo{}, err
	}

	re := regexp.MustCompile(`Pages\s+free\s+(\d+)`)
	match := re.FindStringSubmatch(string(out))

	freePages, err := strconv.Atoi(match[1])
	if err != nil {
		return SystemMemoryInfo{}, nil
	}

	re = regexp.MustCompile(`Pages (inactive|speculative)\s+(\d+)`)
	matches := re.FindAllStringSubmatch(string(out), -1)

	availableMemory := freePages
	for _, match := range matches {
		pages, _ := strconv.Atoi(match[2])
		availableMemory += pages
	}

	cmd = exec.Command("sysctl", "vm.swapusage")
	out, err = cmd.Output()
	if err != nil {
		return SystemMemoryInfo{}, err
	}

	re = regexp.MustCompile(`total = ([\d.]+)M.*?free = ([\d.]+)M`)
	match = re.FindStringSubmatch(string(out))

	swapTotalMB, err := strconv.ParseFloat(match[1], 64)
	if err != nil {
		return SystemMemoryInfo{}, err
	}
	swapFreeMB, err := strconv.ParseFloat(match[2], 64)
	if err != nil {
		return SystemMemoryInfo{}, err
	}

	return SystemMemoryInfo{
		TotalMemory:     uint64(totalMemory),
		FreeMemory:      uint64(freePages) * 1024 * 4,
		AvailableMemory: uint64(availableMemory) * 1024 * 4,
		SwapTotal:       uint64(swapTotalMB) * 1024 * 1024,
		SwapFree:        uint64(swapFreeMB) * 1024 * 1024,
	}, nil
}

// LinuxMemoryReader реализует MemoryReader для Linux
type LinuxMemoryReader struct{}

func (l *LinuxMemoryReader) GetProcessList() ([]int, error) {
	entries, err := os.ReadDir("/proc")
	if err != nil {
		return nil, err
	}

	pids := []int{}
	for _, entry := range entries {
		pid, err := strconv.Atoi(entry.Name())
		if err == nil {
			pids = append(pids, pid)
		}
	}

	return pids, nil
}

func (l *LinuxMemoryReader) ReadProcessMemory(pid int) (uint64, error) {
	data, err := os.ReadFile(fmt.Sprintf("/proc/%d/status", pid))
	if err != nil {
		return 0, err
	}

	re := regexp.MustCompile(`VmRSS:\s+(\d+)\s*kB`)
	match := re.FindStringSubmatch(string(data))

	vmrss, err := strconv.Atoi(match[1])
	if err != nil {
		return 0, err
	}

	return uint64(vmrss) * 1024, nil
}

func (l *LinuxMemoryReader) ReadSystemMemory() (SystemMemoryInfo, error) {
	data, err := os.ReadFile("/proc/meminfo")
	if err != nil {
		return SystemMemoryInfo{}, err
	}

	reMemTotal := regexp.MustCompile(`MemTotal:\s+(\d+)\s*kB`)
	reMemFree := regexp.MustCompile(`MemFree:\s+(\d+)\s*kB`)
	reMemAvailable := regexp.MustCompile(`MemAvailable:\s+(\d+)\s*kB`)
	reSwapTotal := regexp.MustCompile(`SwapTotal:\s+(\d+)\s*kB`)
	reSwapFree := regexp.MustCompile(`SwapFree:\s+(\d+)\s*kB`)

	totalMatch := reMemTotal.FindStringSubmatch(string(data))
	freeMatch := reMemFree.FindStringSubmatch(string(data))
	availableMatch := reMemAvailable.FindStringSubmatch(string(data))
	swapTotalMatch := reSwapTotal.FindStringSubmatch(string(data))
	swapFreeMatch := reSwapFree.FindStringSubmatch(string(data))

	totalMemory, _ := strconv.Atoi(totalMatch[1])
	freeMemory, _ := strconv.Atoi(freeMatch[1])
	availableMemory, _ := strconv.Atoi(availableMatch[1])
	swapTotal, _ := strconv.Atoi(swapTotalMatch[1])
	swapFree, _ := strconv.Atoi(swapFreeMatch[1])

	return SystemMemoryInfo{
		TotalMemory:     uint64(totalMemory) * 1024,
		FreeMemory:      uint64(freeMemory) * 1024,
		AvailableMemory: uint64(availableMemory) * 1024,
		SwapTotal:       uint64(swapTotal) * 1024,
		SwapFree:        uint64(swapFree) * 1024,
	}, nil
}

// DisplayConfig содержит настройки отображения дашборда
type DisplayConfig struct {
	UpdateInterval time.Duration // Интервал обновления данных
	TopProcesses   int           // Количество процессов для отображения
}

// FormatMemorySize форматирует размер памяти в байтах в удобочитаемый формат (B, KB, MB, GB)
func FormatMemorySize(bytes uint64) string {
	if bytes < 1024 {
		return fmt.Sprintf("%d B", bytes)
	} else if bytes < 1024*1024 {
		return fmt.Sprintf("%.2f KB", float64(bytes)/1024)
	} else if bytes < 1024*1024*1024 {
		return fmt.Sprintf("%.2f MB", float64(bytes)/(1024*1024))
	} else {
		return fmt.Sprintf("%.2f GB", float64(bytes)/(1024*1024*1024))
	}
}

func getShortProcessName(fullName string) string {
	parts := strings.Split(fullName, "/")
	name := strings.Replace(parts[len(parts)-1], ".app", "", 1)

	re := regexp.MustCompile(`\([^)]*?\)`)
	name = re.ReplaceAllString(name, "")

	if len(name) > 15 {
		name = name[:12] + "..."
	}

	return name
}

// FormatTable форматирует список процессов в виде таблицы
func FormatTable(processes []ProcessInfo) string {
	var b strings.Builder
	b.Grow(1024)

	b.WriteString(fmt.Sprintf("%-8s %-15s %10s\n", "PID", "NAME", "MEMORY"))
	b.WriteString(strings.Repeat("-", 35))
	b.WriteString("\n")

	for _, p := range processes {
		b.WriteString(fmt.Sprintf("%-8d %-15s %10s\n", p.PID, getShortProcessName(p.Name), FormatMemorySize(p.MemoryUsage)))
	}

	return b.String()
}

// FormatSystemStats форматирует статистику системной памяти для отображения
func FormatSystemStats(stats SystemMemoryInfo) string {
	return fmt.Sprintf(
		"System Memory:\n%-10s %10s\n%-10s %10s (%.1f%%)\n%-10s %10s\n%-10s %10s (%.1f%%)\n",
		"Total:", FormatMemorySize(stats.TotalMemory),
		"Used:", FormatMemorySize(stats.TotalMemory-stats.AvailableMemory),
		float64(stats.TotalMemory-stats.AvailableMemory)*100/float64(stats.TotalMemory),
		"Available:", FormatMemorySize(stats.AvailableMemory),
		"Swap Used:", FormatMemorySize(stats.SwapTotal-stats.SwapFree),
		float64(stats.SwapTotal-stats.SwapFree)*100/float64(stats.SwapTotal),
	)
}

// DisplayDashboard отображает дашборд с информацией о памяти и процессах
func DisplayDashboard(stats SystemMemoryInfo, processes []ProcessInfo, config DisplayConfig) {
	now := time.Now()
	processes = processes[:config.TopProcesses]
	fmt.Print("\033[H\033[2J")
	fmt.Print("=== Memory Analyzer ===\n\n")
	fmt.Printf("%s\n\n", FormatSystemStats(stats))
	fmt.Print("Top Memory Processes:\n")
	fmt.Printf("%s\n\n", FormatTable(processes))
	fmt.Printf("Updated: %s\n", now.Format("2006-01-02 15:04:05"))
	fmt.Print("Press Ctrl+C to exit")
}

func main() {
	var reader MemoryReader
	switch runtime.GOOS {
	case "darwin":
		reader = &DarwinMemoryReader{}
	case "linux":
		reader = &LinuxMemoryReader{}
	default:
		fmt.Printf("Unsupported operating system: %s\n", runtime.GOOS)
		return
	}

	config := DisplayConfig{
		UpdateInterval: 3 * time.Second,
		TopProcesses:   10,
	}

	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)

	ticker := time.NewTicker(config.UpdateInterval)
	defer ticker.Stop()

	fmt.Printf("Starting Memory Analyzer on %s\n", runtime.GOOS)

	for {
		select {
		case <-sigChan:
			fmt.Println("\nReceived interrupt signal. Exiting...")
			return
		case <-ticker.C:
			sysInfo, err := reader.ReadSystemMemory()
			if err != nil {
				fmt.Printf("Error reading system memory: %v\n", err)
				continue
			}

			pids, err := reader.GetProcessList()
			if err != nil {
				fmt.Printf("Error getting process list: %v\n", err)
				continue
			}

			var processes []ProcessInfo
			for _, pid := range pids {
				if mem, err := reader.ReadProcessMemory(pid); err == nil {
					cmd := exec.Command("ps", "-p", fmt.Sprintf("%d", pid), "-o", "comm=")
					if output, err := cmd.Output(); err == nil {
						name := strings.TrimSpace(string(output))
						processes = append(processes, ProcessInfo{
							PID:         pid,
							Name:        name,
							MemoryUsage: mem,
						})
					}
				}
			}

			DisplayDashboard(sysInfo, processes, config)
		}
	}
}
