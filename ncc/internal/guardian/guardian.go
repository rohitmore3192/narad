package guardian

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"time"

	"github.com/jmoiron/sqlx"
	"github.com/rs/zerolog/log"
)

type ScanStatus string

const (
	StatusClean      ScanStatus = "clean"
	StatusSuspicious ScanStatus = "suspicious"
	StatusQuarantined ScanStatus = "quarantined"
	StatusBlocked    ScanStatus = "blocked"
	StatusApproved   ScanStatus = "approved"
)

type Finding struct {
	File       string `json:"file" db:"file_path"`
	Line       int    `json:"line" db:"line_number"`
	Rule       string `json:"rule" db:"rule_name"`
	Severity   string `json:"severity" db:"severity"`
	Message    string `json:"message" db:"message"`
	Hash       string `json:"hash" db:"file_hash"`
	Quarantined bool  `json:"quarantined" db:"quarantined"`
}

type ScanReport struct {
	ID           string    `json:"id" db:"id"`
	ProjectPath  string    `json:"project_path" db:"project_path"`
	Status       string    `json:"status" db:"status"`
	TotalFiles   int       `json:"total_files" db:"total_files"`
	SafeFiles    int       `json:"safe_files" db:"safe_files"`
	Findings     int       `json:"findings" db:"findings"`
	Secrets      int       `json:"secrets_found" db:"secrets_found"`
	Malware      int       `json:"malware_found" db:"malware_found"`
	Vulnerabilities int   `json:"vulnerabilities" db:"vulnerabilities"`
	IntegrityScore int    `json:"integrity_score" db:"integrity_score"`
	CreatedAt    time.Time `json:"created_at" db:"created_at"`
}

type FileManifest struct {
	Path string `json:"path"`
	Hash string `json:"hash"`
	Size int64  `json:"size"`
}

type Guardian struct {
	db          *sqlx.DB
	quarantineDir string
	mu          sync.RWMutex
}

var (
	secretPatterns = []struct {
		Name    string
		Pattern *regexp.Regexp
		Severity string
	}{
		{"AWS Access Key", regexp.MustCompile(`(?i)AKIA[0-9A-Z]{16}`), "critical"},
		{"AWS Secret Key", regexp.MustCompile(`(?i)aws.{0,20}(secret|key).{0,20}[0-9a-zA-Z/+]{40}`), "critical"},
		{"GitHub Token", regexp.MustCompile(`(?i)gh[pousr]_[A-Za-z0-9_]{36,}`), "critical"},
		{"JWT Secret", regexp.MustCompile(`(?i)(jwt|jwt_secret|JWT_SECRET)\s*[:=]\s*['"][^'"]{20,}['"]`), "high"},
		{"Private Key", regexp.MustCompile(`-----BEGIN (RSA |EC |DSA |OPENSSH )?PRIVATE KEY-----`), "critical"},
		{"Password Assignment", regexp.MustCompile(`(?i)(password|passwd|pwd|db_pass|DB_PASSWORD)\s*[:=]\s*['"][^'"]+['"]`), "high"},
		{"API Key Generic", regexp.MustCompile(`(?i)(api[_-]?key|apikey|API_KEY)\s*[:=]\s*['"][A-Za-z0-9_\-]{20,}['"]`), "high"},
		{"Connection String", regexp.MustCompile(`(?i)(connectionstring|connection_string|connstr)\s*[:=]\s*['"].*(password|pwd|user id).*['"]`), "high"},
		{"OpenAI Key", regexp.MustCompile(`(?i)sk-[A-Za-z0-9]{32,}`), "high"},
		{"Stripe Key", regexp.MustCompile(`(?i)(sk_live|pk_live)_[A-Za-z0-9]{24,}`), "high"},
	}

	malwarePatterns = []struct {
		Name     string
		Pattern  *regexp.Regexp
		Severity string
	}{
		{"Eval Execution", regexp.MustCompile(`(?i)eval\s*\(`), "high"},
		{"Dynamic Function", regexp.MustCompile(`(?i)new\s+Function\s*\(`), "high"},
		{"PowerShell Invoke-Expression", regexp.MustCompile(`(?i)Invoke-Expression\b`), "critical"},
		{"PowerShell Download+Execute", regexp.MustCompile(`(?i)(Invoke-WebRequest|iwr|wget|curl).*\|.*(iex|Invoke-Expression)`), "critical"},
		{"Base64 Decode Execute", regexp.MustCompile(`(?i)(base64.*-d(ecode)?|FromBase64String).*\|\s*(iex|Invoke-Expression|sh|bash)`), "critical"},
		{"Reverse Shell", regexp.MustCompile(`(?i)(nc|netcat|ncat)\s+.*\s+-[eE]\s+`), "critical"},
		{"Reverse Shell TCP", regexp.MustCompile(`(?i)/dev/tcp/`), "critical"},
		{"Crypto Miner", regexp.MustCompile(`(?i)(xmrig|cpuminer|stratum|mining\.pool|cryptonight)`), "critical"},
		{"Hidden Process", regexp.MustCompile(`(?i)(schtasks|at\s+[\d:]+|cron).*(hidden|background|silent)`), "high"},
		{"Registry Persistence", regexp.MustCompile(`(?i)(HKLM|HKCU|HKEY).*(Run|RunOnce|CurrentVersion\\Run)`), "high"},
		{"Suspicious PowerShell Flags", regexp.MustCompile(`(?i)-enc(oded)?\s+[A-Za-z0-9+/=]{50,}`), "critical"},
		{"Obfuscated JavaScript", regexp.MustCompile(`(?i)(unescape|String\.fromCharCode|atob)\s*\(.*\\x`), "high"},
	}

	codeIntegrityPatterns = []struct {
		Name     string
		Pattern  *regexp.Regexp
		Severity string
	}{
		{"Reflection Abuse", regexp.MustCompile(`(?i)(System\.Reflection|Assembly\.Load|Activator\.CreateInstance)`), "medium"},
		{"Shell Execution", regexp.MustCompile(`(?i)(Process\.Start|exec\s*\(|spawn\s*\(|ShellExecute|system\s*\()`), "medium"},
		{"File Delete", regexp.MustCompile(`(?i)(rm\s+-rf|del\s+/[fq]|Remove-Item.*-Recurse|Files\.delete)`), "low"},
		{"Network Connect", regexp.MustCompile(`(?i)(TcpClient|Socket\.Connect|fetch\s*\(|HttpClient|WebRequest)`), "low"},
	}
)

func New(db *sqlx.DB) *Guardian {
	db.Exec(`CREATE TABLE IF NOT EXISTS guardian_scans (
		id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
		project_path TEXT NOT NULL,
		status VARCHAR(20) DEFAULT 'clean',
		total_files INT DEFAULT 0,
		safe_files INT DEFAULT 0,
		findings INT DEFAULT 0,
		secrets_found INT DEFAULT 0,
		malware_found INT DEFAULT 0,
		vulnerabilities INT DEFAULT 0,
		integrity_score INT DEFAULT 100,
		created_at TIMESTAMPTZ DEFAULT NOW()
	)`)
	db.Exec(`CREATE TABLE IF NOT EXISTS guardian_findings (
		id BIGSERIAL PRIMARY KEY,
		scan_id UUID REFERENCES guardian_scans(id),
		file_path TEXT NOT NULL,
		line_number INT DEFAULT 0,
		rule_name VARCHAR(100) NOT NULL,
		severity VARCHAR(20) NOT NULL,
		message TEXT NOT NULL,
		file_hash VARCHAR(64) DEFAULT '',
		quarantined BOOLEAN DEFAULT false,
		created_at TIMESTAMPTZ DEFAULT NOW()
	)`)
	db.Exec(`CREATE TABLE IF NOT EXISTS guardian_quarantine (
		id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
		file_path TEXT NOT NULL,
		file_hash VARCHAR(64) NOT NULL,
		original_path TEXT NOT NULL,
		reason TEXT NOT NULL,
		status VARCHAR(20) DEFAULT 'quarantined',
		approved_by VARCHAR(100),
		created_at TIMESTAMPTZ DEFAULT NOW()
	)`)
	db.Exec(`CREATE TABLE IF NOT EXISTS guardian_manifests (
		file_path TEXT NOT NULL,
		file_hash VARCHAR(64) NOT NULL,
		file_size BIGINT DEFAULT 0,
		project_path TEXT NOT NULL,
		recorded_at TIMESTAMPTZ DEFAULT NOW(),
		PRIMARY KEY (project_path, file_path)
	)`)

	qd := os.Getenv("NARAD_GUARDIAN_QUARANTINE_DIR")
	if qd == "" { qd = filepath.Join(os.TempDir(), "narad-quarantine") }
	os.MkdirAll(qd, 0755)

	return &Guardian{db: db, quarantineDir: qd}
}

func (g *Guardian) ScanProject(projectPath string) (*ScanReport, []Finding, error) {
	report := &ScanReport{ProjectPath: projectPath, Status: "scanning"}
	var findings []Finding

	absPath, _ := filepath.Abs(projectPath)
	fileCount := 0
	safeCount := 0

	filepath.Walk(absPath, func(path string, info os.FileInfo, err error) error {
		if err != nil || info.IsDir() { return nil }
		base := filepath.Base(path)
		if strings.HasPrefix(base, ".") || base == "node_modules" || base == "vendor" ||
			strings.Contains(path, "node_modules/") || strings.Contains(path, "/.git/") ||
			strings.Contains(path, "/bin/") || strings.Contains(path, "/obj/") ||
			strings.HasSuffix(path, ".exe") || strings.HasSuffix(path, ".dll") {
			return nil
		}
		fileCount++
		ext := strings.ToLower(filepath.Ext(path))
		if ext != ".js" && ext != ".ts" && ext != ".tsx" && ext != ".jsx" && ext != ".cs" &&
			ext != ".csproj" && ext != ".json" && ext != ".yml" && ext != ".yaml" &&
			ext != ".ps1" && ext != ".sh" && ext != ".bat" && ext != ".cmd" &&
			ext != ".py" && ext != ".go" && ext != ".rs" && ext != ".java" &&
			ext != ".php" && ext != ".sql" && ext != ".env" && ext != ".config" &&
			ext != ".xml" && ext != ".toml" && ext != "" {
			return nil
		}

		content, err := os.ReadFile(path)
		if err != nil { return nil }
		hash := fmt.Sprintf("%x", sha256.Sum256(content))
		g.db.Exec(`INSERT INTO guardian_manifests (file_path, file_hash, file_size, project_path) VALUES ($1,$2,$3,$4) ON CONFLICT (project_path, file_path) DO UPDATE SET file_hash=$2, file_size=$3, recorded_at=NOW()`,
			path, hash, info.Size(), absPath)

		fileSafe := true
		lines := strings.Split(string(content), "\n")
		for i, line := range lines {
			for _, sp := range secretPatterns {
				if sp.Pattern.MatchString(line) {
					findings = append(findings, Finding{File: path, Line: i+1, Rule: sp.Name, Severity: sp.Severity, Message: "Secret detected: " + sp.Name, Hash: hash})
					fileSafe = false
				}
			}
			for _, mp := range malwarePatterns {
				if mp.Pattern.MatchString(line) {
					findings = append(findings, Finding{File: path, Line: i+1, Rule: mp.Name, Severity: mp.Severity, Message: "Malware pattern: " + mp.Name, Hash: hash})
					fileSafe = false
				}
			}
			for _, cp := range codeIntegrityPatterns {
				if cp.Pattern.MatchString(line) {
					findings = append(findings, Finding{File: path, Line: i+1, Rule: cp.Name, Severity: cp.Severity, Message: "Code integrity: " + cp.Name, Hash: hash})
				}
			}
		}
		if fileSafe { safeCount++ }
		return nil
	})

	report.TotalFiles = fileCount
	report.SafeFiles = safeCount
	report.Findings = len(findings)

	secrets, malware, vulns := 0, 0, 0
	blocked := false
	for _, f := range findings {
		if f.Severity == "critical" { blocked = true }
		switch {
		case strings.Contains(f.Rule, "Secret") || strings.Contains(f.Rule, "Key") || strings.Contains(f.Rule, "Password"): secrets++
		case strings.Contains(f.Rule, "Malware") || strings.Contains(f.Rule, "Shell") || strings.Contains(f.Rule, "Miner") || strings.Contains(f.Rule, "Reverse") || strings.Contains(f.Rule, "Obfuscated"): malware++
		default: vulns++
		}
	}
	report.Secrets = secrets
	report.Malware = malware
	report.Vulnerabilities = vulns
	report.IntegrityScore = 100
	if fileCount > 0 { report.IntegrityScore = safeCount * 100 / fileCount }
	if blocked { report.Status = "blocked" } else if len(findings) > 0 { report.Status = "suspicious" } else { report.Status = "clean" }

	g.db.Get(report, `INSERT INTO guardian_scans (project_path, status, total_files, safe_files, findings, secrets_found, malware_found, vulnerabilities, integrity_score)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9) RETURNING *`,
		report.ProjectPath, report.Status, report.TotalFiles, report.SafeFiles, report.Findings, report.Secrets, report.Malware, report.Vulnerabilities, report.IntegrityScore)

	for _, f := range findings {
		g.db.Exec(`INSERT INTO guardian_findings (scan_id, file_path, line_number, rule_name, severity, message, file_hash)
			VALUES ($1,$2,$3,$4,$5,$6,$7)`, report.ID, f.File, f.Line, f.Rule, f.Severity, f.Message, f.Hash)
	}

	log.Info().Str("project", projectPath).Int("files", fileCount).Int("findings", len(findings)).Str("status", report.Status).Msg("Guardian scan complete")
	return report, findings, nil
}

func (g *Guardian) QuarantineFile(filePath, reason string) error {
	content, err := os.ReadFile(filePath)
	if err != nil { return err }
	hash := fmt.Sprintf("%x", sha256.Sum256(content))
	destPath := filepath.Join(g.quarantineDir, hash+"_"+filepath.Base(filePath))
	os.Rename(filePath, destPath)
	g.db.Exec(`INSERT INTO guardian_quarantine (file_path, file_hash, original_path, reason) VALUES ($1,$2,$3,$4)`,
		destPath, hash, filePath, reason)
	g.db.Exec(`UPDATE guardian_findings SET quarantined=true WHERE file_hash=$1`, hash)
	log.Warn().Str("file", filePath).Str("reason", reason).Msg("File quarantined")
	return nil
}

func (g *Guardian) GetScans(limit int) ([]ScanReport, error) {
	if limit == 0 { limit = 20 }
	var scans []ScanReport
	err := g.db.Select(&scans, `SELECT * FROM guardian_scans ORDER BY created_at DESC LIMIT $1`, limit)
	return scans, err
}

func (g *Guardian) GetScan(id string) (*ScanReport, []Finding, error) {
	var report ScanReport
	err := g.db.Get(&report, `SELECT * FROM guardian_scans WHERE id=$1`, id)
	if err != nil { return nil, nil, err }
	var findings []Finding
	g.db.Select(&findings, `SELECT * FROM guardian_findings WHERE scan_id=$1`, id)
	return &report, findings, nil
}

func (g *Guardian) GetQuarantined() ([]map[string]interface{}, error) {
	var items []map[string]interface{}
	rows, _ := g.db.Queryx(`SELECT id, file_path, file_hash, original_path, reason, status, created_at FROM guardian_quarantine WHERE status='quarantined' ORDER BY created_at DESC`)
	if rows != nil {
		defer rows.Close()
		for rows.Next() {
			row := map[string]interface{}{}
			rows.MapScan(row)
			items = append(items, row)
		}
	}
	return items, nil
}

func (g *Guardian) RestoreFile(quarantineID, approvedBy string) error {
	var item struct{ FilePath, OriginalPath string }
	g.db.Get(&item, `SELECT file_path, original_path FROM guardian_quarantine WHERE id=$1`, quarantineID)
	os.Rename(item.FilePath, item.OriginalPath)
	g.db.Exec(`UPDATE guardian_quarantine SET status='restored', approved_by=$1 WHERE id=$2`, approvedBy, quarantineID)
	log.Info().Str("file", item.OriginalPath).Msg("File restored from quarantine")
	return nil
}

func (g *Guardian) CheckDependencyVulnerabilities(projectPath string) ([]map[string]interface{}, error) {
	var issues []map[string]interface{}

	pkgJSON := filepath.Join(projectPath, "package.json")
	if _, err := os.Stat(pkgJSON); err == nil {
		data, _ := os.ReadFile(pkgJSON)
		var pkg struct{ Dependencies map[string]string `json:"dependencies"`; DevDependencies map[string]string `json:"devDependencies"` }
		json.Unmarshal(data, &pkg)
		all := map[string]string{}
		for k, v := range pkg.Dependencies { all[k] = v }
		for k, v := range pkg.DevDependencies { all[k] = v }
		for name, ver := range all {
			if strings.Contains(ver, "^") || strings.Contains(ver, "~") {
				issues = append(issues, map[string]interface{}{
					"package": name, "version": ver, "issue": "Floating version — pin to exact version for reproducible builds", "severity": "low",
				})
			}
		}
	}

	csprojFiles, _ := filepath.Glob(filepath.Join(projectPath, "*.csproj"))
	for _, csproj := range csprojFiles {
		data, _ := os.ReadFile(csproj)
		if strings.Contains(string(data), "Include=\"Microsoft.") && !strings.Contains(string(data), "Version=\"") {
			issues = append(issues, map[string]interface{}{
				"package": "NuGet packages", "version": "", "issue": "Unpinned NuGet versions in " + filepath.Base(csproj), "severity": "medium",
			})
		}
	}

	return issues, nil
}
