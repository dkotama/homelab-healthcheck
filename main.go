package main

import (
	"encoding/json"
	"fmt"
	"io/ioutil"
	"log"
	"net/http"
	"os"
	"os/exec"
	"runtime"
	"strconv"
	"strings"
	"syscall"
	"time"
)

type ServerInfo struct {
	Status    string    `json:"status"`
	Timestamp time.Time `json:"timestamp"`
	Uptime    string    `json:"uptime"`
	Load      LoadInfo  `json:"load"`
	Memory    MemInfo   `json:"memory"`
	Disk      []DiskInfo `json:"disk"`
	Network   string    `json:"network"`
	OS        OSInfo    `json:"os"`
	Services  []ServiceInfo `json:"services"`
}

type LoadInfo struct {
	Load1  float64 `json:"load1"`
	Load5  float64 `json:"load5"`
	Load15 float64 `json:"load15"`
}

type MemInfo struct {
	Total     uint64  `json:"total_mb"`
	Available uint64  `json:"available_mb"`
	Used      uint64  `json:"used_mb"`
	UsedPct   float64 `json:"used_percent"`
}

type DiskInfo struct {
	Filesystem string  `json:"filesystem"`
	Size       string  `json:"size"`
	Used       string  `json:"used"`
	Available  string  `json:"available"`
	UsedPct    string  `json:"used_percent"`
	MountPoint string  `json:"mount_point"`
}

type OSInfo struct {
	Hostname string `json:"hostname"`
	OS       string `json:"os"`
	Kernel   string `json:"kernel"`
	Arch     string `json:"architecture"`
}

type ServiceInfo struct {
	Name   string `json:"name"`
	Status string `json:"status"`
}

func getSystemUptime() string {
	data, err := ioutil.ReadFile("/proc/uptime")
	if err != nil {
		return "unknown"
	}
	
	fields := strings.Fields(string(data))
	if len(fields) < 1 {
		return "unknown"
	}
	
	uptimeSeconds, err := strconv.ParseFloat(fields[0], 64)
	if err != nil {
		return "unknown"
	}
	
	duration := time.Duration(uptimeSeconds) * time.Second
	days := int(duration.Hours()) / 24
	hours := int(duration.Hours()) % 24
	minutes := int(duration.Minutes()) % 60
	
	return fmt.Sprintf("%dd %dh %dm", days, hours, minutes)
}

func getLoadAverage() LoadInfo {
	data, err := ioutil.ReadFile("/proc/loadavg")
	if err != nil {
		return LoadInfo{}
	}
	
	fields := strings.Fields(string(data))
	if len(fields) < 3 {
		return LoadInfo{}
	}
	
	load1, _ := strconv.ParseFloat(fields[0], 64)
	load5, _ := strconv.ParseFloat(fields[1], 64)
	load15, _ := strconv.ParseFloat(fields[2], 64)
	
	return LoadInfo{
		Load1:  load1,
		Load5:  load5,
		Load15: load15,
	}
}

func getMemoryInfo() MemInfo {
	data, err := ioutil.ReadFile("/proc/meminfo")
	if err != nil {
		return MemInfo{}
	}
	
	lines := strings.Split(string(data), "\n")
	memInfo := make(map[string]uint64)
	
	for _, line := range lines {
		if strings.Contains(line, ":") {
			fields := strings.Fields(line)
			if len(fields) >= 2 {
				key := strings.TrimSuffix(fields[0], ":")
				value, _ := strconv.ParseUint(fields[1], 10, 64)
				memInfo[key] = value
			}
		}
	}
	
	total := memInfo["MemTotal"] / 1024      // Convert to MB
	available := memInfo["MemAvailable"] / 1024
	used := total - available
	usedPct := float64(used) / float64(total) * 100
	
	return MemInfo{
		Total:     total,
		Available: available,
		Used:      used,
		UsedPct:   usedPct,
	}
}

func getDiskInfo() []DiskInfo {
	cmd := exec.Command("df", "-h", "--output=source,size,used,avail,pcent,target")
	output, err := cmd.Output()
	if err != nil {
		return []DiskInfo{}
	}
	
	lines := strings.Split(string(output), "\n")
	var diskInfo []DiskInfo
	
	// Skip header line
	for i := 1; i < len(lines); i++ {
		if strings.TrimSpace(lines[i]) == "" {
			continue
		}
		
		fields := strings.Fields(lines[i])
		if len(fields) >= 6 {
			// Skip tmpfs and other virtual filesystems
			if !strings.HasPrefix(fields[0], "/dev/") {
				continue
			}
			
			diskInfo = append(diskInfo, DiskInfo{
				Filesystem: fields[0],
				Size:       fields[1],
				Used:       fields[2],
				Available:  fields[3],
				UsedPct:    fields[4],
				MountPoint: fields[5],
			})
		}
	}
	
	return diskInfo
}

func getOSInfo() OSInfo {
	hostname, _ := os.Hostname()
	
	// Get kernel version
	cmd := exec.Command("uname", "-r")
	kernelOutput, _ := cmd.Output()
	kernel := strings.TrimSpace(string(kernelOutput))
	
	return OSInfo{
		Hostname: hostname,
		OS:       "Linux",
		Kernel:   kernel,
		Arch:     runtime.GOARCH,
	}
}

func getNetworkInfo() string {
	// Get primary IP address
	cmd := exec.Command("hostname", "-I")
	output, err := cmd.Output()
	if err != nil {
		return "unknown"
	}
	
	ips := strings.Fields(string(output))
	if len(ips) > 0 {
		return ips[0]
	}
	
	return "unknown"
}

func getServiceStatus() []ServiceInfo {
	services := []string{"cockpit", "ssh", "systemd-resolved", "networking"}
	var serviceInfo []ServiceInfo
	
	for _, service := range services {
		cmd := exec.Command("systemctl", "is-active", service)
		output, err := cmd.Output()
		
		status := "inactive"
		if err == nil {
			status = strings.TrimSpace(string(output))
		}
		
		serviceInfo = append(serviceInfo, ServiceInfo{
			Name:   service,
			Status: status,
		})
	}
	
	return serviceInfo
}

func checkCockpitStatus() string {
	// Check if Cockpit is accessible
	client := &http.Client{Timeout: 5 * time.Second}
	resp, err := client.Get("http://localhost:9090")
	if err != nil {
		return "down"
	}
	defer resp.Body.Close()
	
	// Any response (even 401) means Cockpit is running
	if resp.StatusCode > 0 {
		return "up"
	}
	
	return "down"
}

func healthCheckHandler(w http.ResponseWriter, r *http.Request) {
	// Check token
	token := r.URL.Query().Get("token")
	expectedToken := os.Getenv("HEALTH_TOKEN")
	
	if expectedToken == "" {
		expectedToken = "default-secret-token"
	}
	
	if token != expectedToken {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}
	
	// Collect system information
	serverInfo := ServerInfo{
		Status:    "healthy",
		Timestamp: time.Now(),
		Uptime:    getSystemUptime(),
		Load:      getLoadAverage(),
		Memory:    getMemoryInfo(),
		Disk:      getDiskInfo(),
		Network:   getNetworkInfo(),
		OS:        getOSInfo(),
		Services:  getServiceStatus(),
	}
	
	// Check if Cockpit is running
	cockpitStatus := checkCockpitStatus()
	if cockpitStatus == "down" {
		serverInfo.Status = "degraded"
	}
	
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(serverInfo)
}

func pingHandler(w http.ResponseWriter, r *http.Request) {
	// Simple ping endpoint that doesn't require token
	response := map[string]interface{}{
		"status":    "ok",
		"timestamp": time.Now(),
		"uptime":    getSystemUptime(),
	}
	
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	
	http.HandleFunc("/", healthCheckHandler)
	http.HandleFunc("/ping", pingHandler)
	
	log.Printf("Health check server starting on port %s", port)
	log.Printf("Health endpoint: http://localhost:%s/?token=YOUR_TOKEN", port)
	log.Printf("Ping endpoint: http://localhost:%s/ping", port)
	
	if err := http.ListenAndServe(":"+port, nil); err != nil {
		log.Fatal("Server failed to start:", err)
	}
}