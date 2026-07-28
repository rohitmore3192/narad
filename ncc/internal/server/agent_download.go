package server

import (
	"fmt"
	"net/http"
	"os"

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
	filename := "narad-agent"
	if osName == "windows" { filename += ".exe" }

	binPath := "cc/bin/" + filename
	if _, err := os.Stat(binPath); os.IsNotExist(err) {
		binPath = "bin/" + filename
	}

	w.Header().Set("Content-Type", "application/octet-stream")
	w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=%s", filename))
	http.ServeFile(w, r, binPath)
}

func (h *AgentDownloadHandler) InstallScriptLinux(w http.ResponseWriter, r *http.Request) {
	script := `#!/bin/bash
set -e
NCC_URL="${1}"
if [ -z "$NCC_URL" ]; then echo "Usage: curl .../install.sh | bash -s <ncc-ip:port>"; exit 1; fi
echo "=== Narad Agent Installer ==="
echo "NCC: $NCC_URL"
HOSTNAME=$(hostname)
echo "Downloading narad-agent..."
curl -sSL "http://$NCC_URL/api/v1/agent/download/linux/amd64" -o /usr/local/bin/narad-agent
chmod +x /usr/local/bin/narad-agent
mkdir -p /etc/narad
cat > /etc/narad/agent.yaml << EOF
agent:
  id: "agent-$HOSTNAME"
  name: "$HOSTNAME"
control_center:
  url: "http://$NCC_URL"
tls:
  ca_file: ""
  cert_file: ""
  key_file: ""
tunnel:
  enabled: true
  listen_port_range: [51820, 51820]
EOF
echo "Installing as systemd service..."
cat > /etc/systemd/system/narad-agent.service << 'UNIT'
[Unit]
Description=Narad Agent
After=network.target
[Service]
ExecStart=/usr/local/bin/narad-agent --config /etc/narad/agent.yaml
Restart=always
RestartSec=10
[Install]
WantedBy=multi-user.target
UNIT
systemctl daemon-reload
systemctl enable --now narad-agent
echo "Done! Agent running. Check Narad dashboard."
`
	w.Header().Set("Content-Type", "text/plain")
	w.Write([]byte(script))
}

func (h *AgentDownloadHandler) InstallScriptWindows(w http.ResponseWriter, r *http.Request) {
	script := `param([string]$NccUrl="")
if (-not $NccUrl) { $NccUrl = Read-Host "Enter NCC server IP (e.g. 192.168.1.100:9099)" }
$p = "C:\Program Files\Narad"; New-Item -Force -Type Directory -Path $p | Out-Null
New-Item -Force -Type Directory -Path "C:\ProgramData\Narad" | Out-Null
Write-Host "Downloading narad-agent..." -ForegroundColor Yellow
Invoke-WebRequest "http://$NccUrl/api/v1/agent/download/windows/amd64" -OutFile "$p\narad-agent.exe"
$hostname = [System.Net.Dns]::GetHostName()
$config = @'
agent:
  id: agent-$hostname
  name: $hostname
control_center:
  url: http://$NccUrl
tls:
  ca_file: ''
  cert_file: ''
  key_file: ''
tunnel:
  enabled: true
  listen_port_range: [51820, 51820]
'@
$config | Out-File 'C:\ProgramData\Narad\agent.yaml' -Encoding UTF8
Write-Host "Installing as Windows Service..." -ForegroundColor Yellow
sc.exe create NaradAgent binPath= "$p\narad-agent.exe --config C:\ProgramData\Narad\agent.yaml" start= auto
sc.exe start NaradAgent
Write-Host "Done! Agent running. Check Narad dashboard." -ForegroundColor Green
`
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
