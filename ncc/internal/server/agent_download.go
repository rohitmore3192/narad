package server

import (
	"fmt"
	"net/http"

	"github.com/go-chi/chi/v5"
)

type AgentDownloadHandler struct{}

func NewAgentDownloadHandler() *AgentDownloadHandler { return &AgentDownloadHandler{} }

func (h *AgentDownloadHandler) RegisterRoutes(r chi.Router) {
	r.Get("/api/v1/agent/download/{os}/{arch}", h.DownloadBinary)
	r.Get("/api/v1/agent/install.sh", h.InstallScriptLinux)
	r.Get("/api/v1/agent/install.ps1", h.InstallScriptWindows)
	r.Get("/api/v1/agent/versions", h.AgentVersions)
}

func (h *AgentDownloadHandler) DownloadBinary(w http.ResponseWriter, r *http.Request) {
	osName := chi.URLParam(r, "os")

	binPath := "bin/narad-agent"
	if osName == "windows" { binPath += ".exe" }

	w.Header().Set("Content-Type", "application/octet-stream")
	w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=narad-agent-%s-amd64", osName))
	http.ServeFile(w, r, binPath)
}

func (h *AgentDownloadHandler) InstallScriptLinux(w http.ResponseWriter, r *http.Request) {
	host := r.Host
	script := fmt.Sprintf(`#!/bin/bash
set -e
NCC_URL="${1:-%s}"
echo "=== Narad Agent Installer ==="
echo "NCC: $NCC_URL"
echo "Downloading narad-agent..."
curl -sSL "http://$NCC_URL/api/v1/agent/download/linux/amd64" -o /usr/local/bin/narad-agent
chmod +x /usr/local/bin/narad-agent
echo "Running auto-setup..."
/usr/local/bin/narad-agent --setup --ncc-url "$NCC_URL"
echo "Done! Agent installed and running."
`, host)
	w.Header().Set("Content-Type", "text/plain")
	w.Write([]byte(script))
}

func (h *AgentDownloadHandler) InstallScriptWindows(w http.ResponseWriter, r *http.Request) {
	host := r.Host
	script := fmt.Sprintf(`param([string]$NccUrl="")
if (-not $NccUrl) { $NccUrl = Read-Host "Enter NCC server IP" }
$p = "C:\Program Files\Narad"; New-Item -Force -Type Directory -Path $p | Out-Null
New-Item -Force -Type Directory -Path "C:\ProgramData\Narad" | Out-Null
Write-Host "Downloading..." -ForegroundColor Yellow
Invoke-WebRequest "http://$NccUrl/api/v1/agent/download/windows/amd64" -OutFile "$p\narad-agent.exe"
Write-Host "Running setup..." -ForegroundColor Yellow
& "$p\narad-agent.exe" --setup --ncc-url $NccUrl
Write-Host "Done!" -ForegroundColor Green
`, host)
	w.Header().Set("Content-Type", "text/plain")
	w.Write([]byte(script))
}

func (h *AgentDownloadHandler) AgentVersions(w http.ResponseWriter, _ *http.Request) {
	respond(w, 200, map[string]interface{}{
		"data": map[string]interface{}{
			"current": "0.1.0",
			"platforms": []string{"linux-amd64", "linux-arm64", "windows-amd64"},
		},
	})
}
