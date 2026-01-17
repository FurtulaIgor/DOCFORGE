package scanner

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"unicode/utf8"

	"golang.org/x/text/encoding/unicode"
	"golang.org/x/text/transform"
)

// Scanner handles repository analysis
type Scanner struct {
	rootPath    string
	excludeDirs []string
}

// ScanResult contains the results of repository scanning
type ScanResult struct {
	ProjectType  string            `json:"project_type"`
	TotalFiles   int               `json:"total_files"`
	TotalDirs    int               `json:"total_dirs"`
	Dependencies map[string]string `json:"dependencies"`
	HasDocker    bool              `json:"has_docker"`
	HasEnvFile   bool              `json:"has_env_file"`
	Structure    []string          `json:"structure"`
	EnvVars      []string          `json:"env_vars"`
	DockerInfo   *DockerInfo       `json:"docker_info,omitempty"`
}

// DockerInfo contains Docker-related information
type DockerInfo struct {
	HasDockerfile    bool     `json:"has_dockerfile"`
	HasDockerCompose bool     `json:"has_docker_compose"`
	Services         []string `json:"services"`
	ExposedPorts     []string `json:"exposed_ports"`
	BaseImage        string   `json:"base_image"`
}

// NewScanner creates a new repository scanner
func NewScanner(rootPath string, excludeDirs []string) *Scanner {
	return &Scanner{
		rootPath:    rootPath,
		excludeDirs: excludeDirs,
	}
}

// Scan performs the repository analysis
func (s *Scanner) Scan() (*ScanResult, error) {
	result := &ScanResult{
		ProjectType:  "unknown",
		Dependencies: make(map[string]string),
		Structure:    []string{},
		EnvVars:      []string{},
	}

	// Detect project type
	projectType, err := s.detectProjectType()
	if err == nil {
		result.ProjectType = projectType
	}

	// Scan directory structure
	if err := s.scanStructure(result); err != nil {
		return nil, fmt.Errorf("failed to scan structure: %w", err)
	}

	// Parse dependencies based on project type
	switch result.ProjectType {
	case "nodejs", "nextjs":
		if err := s.parsePackageJSON(result); err == nil {
			// Success - parsed package.json
		}
	case "laravel", "php":
		if err := s.parseComposerJSON(result); err == nil {
			// Success - parsed composer.json
		}
	}

	// Check for Docker
	dockerInfo := s.checkDocker()
	if dockerInfo != nil {
		result.HasDocker = true
		result.DockerInfo = dockerInfo
	}

	// Check for environment files
	result.HasEnvFile = s.checkEnvFile()
	if result.HasEnvFile {
		result.EnvVars = s.parseEnvExample()
	}

	return result, nil
}

// detectProjectType determines the type of project
func (s *Scanner) detectProjectType() (string, error) {
	// Check for Next.js
	nextConfigFiles := []string{"next.config.js", "next.config.mjs", "next.config.ts"}
	for _, file := range nextConfigFiles {
		if s.fileExists(file) {
			return "nextjs", nil
		}
	}

	// Check for Node.js
	if s.fileExists("package.json") {
		return "nodejs", nil
	}

	// Check for Laravel
	if s.fileExists("composer.json") && s.fileExists("artisan") {
		return "laravel", nil
	}

	// Check for PHP
	if s.fileExists("composer.json") {
		return "php", nil
	}

	// Check for Go
	if s.fileExists("go.mod") {
		return "go", nil
	}

	// Check for Python
	if s.fileExists("requirements.txt") || s.fileExists("pyproject.toml") {
		return "python", nil
	}

	return "unknown", fmt.Errorf("could not detect project type")
}

// scanStructure scans the directory structure
func (s *Scanner) scanStructure(result *ScanResult) error {
	return filepath.Walk(s.rootPath, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return nil // Skip files we can't access
		}

		// Get relative path
		relPath, err := filepath.Rel(s.rootPath, path)
		if err != nil {
			return nil
		}

		// Skip excluded directories
		if info.IsDir() && s.isExcluded(relPath) {
			return filepath.SkipDir
		}

		if info.IsDir() {
			result.TotalDirs++
			// Add to structure (only top-level and second-level dirs)
			depth := strings.Count(relPath, string(os.PathSeparator))
			if depth <= 1 && relPath != "." {
				result.Structure = append(result.Structure, relPath)
			}
		} else {
			result.TotalFiles++
		}

		return nil
	})
}

// parsePackageJSON parses Node.js package.json
func (s *Scanner) parsePackageJSON(result *ScanResult) error {
	data, err := os.ReadFile(filepath.Join(s.rootPath, "package.json"))
	if err != nil {
		return err
	}

	var pkg struct {
		Dependencies    map[string]string `json:"dependencies"`
		DevDependencies map[string]string `json:"devDependencies"`
	}

	if err := json.Unmarshal(data, &pkg); err != nil {
		return err
	}

	// Merge dependencies
	for name, version := range pkg.Dependencies {
		result.Dependencies[name] = version
	}

	return nil
}

// parseComposerJSON parses PHP composer.json
func (s *Scanner) parseComposerJSON(result *ScanResult) error {
	data, err := os.ReadFile(filepath.Join(s.rootPath, "composer.json"))
	if err != nil {
		return err
	}

	var composer struct {
		Require map[string]string `json:"require"`
	}

	if err := json.Unmarshal(data, &composer); err != nil {
		return err
	}

	for name, version := range composer.Require {
		result.Dependencies[name] = version
	}

	return nil
}

// checkDocker checks for Docker configuration
func (s *Scanner) checkDocker() *DockerInfo {
	info := &DockerInfo{}

	if s.fileExists("Dockerfile") {
		info.HasDockerfile = true
		// Parse Dockerfile for base image and ports
		s.parseDockerfile(info)
	}

	if s.fileExists("docker-compose.yml") || s.fileExists("docker-compose.yaml") {
		info.HasDockerCompose = true
		// Parse docker-compose for services
		s.parseDockerCompose(info)
	}

	if !info.HasDockerfile && !info.HasDockerCompose {
		return nil
	}

	return info
}

// parseDockerfile extracts information from Dockerfile
func (s *Scanner) parseDockerfile(info *DockerInfo) {
	data, err := os.ReadFile(filepath.Join(s.rootPath, "Dockerfile"))
	if err != nil {
		return
	}

	// Normalize to UTF-8
	content := normalizeToUTF8(data)
	lines := strings.Split(content, "\n")
	for _, line := range lines {
		line = strings.TrimSpace(line)

		// Extract FROM instruction
		if strings.HasPrefix(line, "FROM ") {
			parts := strings.Fields(line)
			if len(parts) >= 2 {
				info.BaseImage = parts[1]
			}
		}

		// Extract EXPOSE instruction
		if strings.HasPrefix(line, "EXPOSE ") {
			parts := strings.Fields(line)
			if len(parts) >= 2 {
				info.ExposedPorts = append(info.ExposedPorts, parts[1])
			}
		}
	}
}

// parseDockerCompose extracts services from docker-compose
func (s *Scanner) parseDockerCompose(info *DockerInfo) {
	// Simple parsing - look for service definitions
	files := []string{"docker-compose.yml", "docker-compose.yaml"}

	for _, file := range files {
		data, err := os.ReadFile(filepath.Join(s.rootPath, file))
		if err != nil {
			continue
		}

		// Normalize to UTF-8
		content := normalizeToUTF8(data)
		lines := strings.Split(content, "\n")
		inServices := false

		for _, line := range lines {
			trimmed := strings.TrimSpace(line)

			if trimmed == "services:" {
				inServices = true
				continue
			}

			if inServices && strings.HasSuffix(trimmed, ":") && !strings.HasPrefix(trimmed, " ") {
				// This is a service name
				serviceName := strings.TrimSuffix(trimmed, ":")
				if serviceName != "" {
					info.Services = append(info.Services, serviceName)
				}
			}
		}

		break
	}
}

// checkEnvFile checks for .env.example or similar files
func (s *Scanner) checkEnvFile() bool {
	envFiles := []string{".env.example", ".env.sample", ".env.template"}
	for _, file := range envFiles {
		if s.fileExists(file) {
			return true
		}
	}
	return false
}

// normalizeToUTF8 converts raw bytes to valid UTF-8 string
func normalizeToUTF8(data []byte) string {
	// Strip UTF-8 BOM if present
	if len(data) >= 3 && data[0] == 0xEF && data[1] == 0xBB && data[2] == 0xBF {
		data = data[3:]
	}

	// Check for UTF-16 BOM (LE or BE)
	if len(data) >= 2 {
		if data[0] == 0xFF && data[1] == 0xFE {
			// UTF-16 LE BOM
			utf16Decoder := unicode.UTF16(unicode.LittleEndian, unicode.UseBOM).NewDecoder()
			decoded, _, err := transform.Bytes(utf16Decoder, data)
			if err == nil {
				return string(decoded)
			}
		} else if data[0] == 0xFE && data[1] == 0xFF {
			// UTF-16 BE BOM
			utf16Decoder := unicode.UTF16(unicode.BigEndian, unicode.UseBOM).NewDecoder()
			decoded, _, err := transform.Bytes(utf16Decoder, data)
			if err == nil {
				return string(decoded)
			}
		}
	}

	// Check if data contains NUL bytes
	if hasNUL(data) {
		// Presence of NUL bytes suggests UTF-16 encoding
		// Try UTF-16 LE (most common on Windows)
		utf16LEDecoder := unicode.UTF16(unicode.LittleEndian, unicode.IgnoreBOM).NewDecoder()
		decoded, _, err := transform.Bytes(utf16LEDecoder, data)
		if err == nil && utf8.Valid(decoded) && !hasNUL(decoded) {
			return string(decoded)
		}

		// Try UTF-16 BE
		utf16BEDecoder := unicode.UTF16(unicode.BigEndian, unicode.IgnoreBOM).NewDecoder()
		decoded, _, err = transform.Bytes(utf16BEDecoder, data)
		if err == nil && utf8.Valid(decoded) && !hasNUL(decoded) {
			return string(decoded)
		}

		// Fallback: strip all NUL bytes
		return stripNUL(data)
	}

	// No NUL bytes and valid UTF-8: return as-is
	if utf8.Valid(data) {
		return string(data)
	}

	// Final fallback: ensure valid UTF-8
	return strings.ToValidUTF8(string(data), "")
}

// hasNUL checks if byte slice contains any NUL (0x00) bytes
func hasNUL(data []byte) bool {
	for _, b := range data {
		if b == 0x00 {
			return true
		}
	}
	return false
}

// stripNUL removes all NUL bytes from data and returns as string
func stripNUL(data []byte) string {
	result := make([]byte, 0, len(data))
	for _, b := range data {
		if b != 0x00 {
			result = append(result, b)
		}
	}
	return string(result)
}

// parseEnvExample parses environment variable names from .env.example
func (s *Scanner) parseEnvExample() []string {
	envFiles := []string{".env.example", ".env.sample", ".env.template"}

	for _, file := range envFiles {
		data, err := os.ReadFile(filepath.Join(s.rootPath, file))
		if err != nil {
			continue
		}

		// Normalize to UTF-8
		content := normalizeToUTF8(data)

		var vars []string
		lines := strings.Split(content, "\n")

		for _, line := range lines {
			// Remove NUL bytes and BOM from each line
			line = strings.ReplaceAll(line, "\x00", "")
			line = strings.TrimSpace(strings.TrimPrefix(line, "\uFEFF"))

			// Skip comments and empty lines
			if line == "" || strings.HasPrefix(line, "#") {
				continue
			}

			// Extract variable name
			parts := strings.SplitN(line, "=", 2)
			if len(parts) >= 1 {
				varName := strings.TrimSpace(parts[0])
				// Ensure only valid ASCII characters
				if varName != "" && isValidEnvVarName(varName) {
					vars = append(vars, varName)
				}
			}
		}

		return vars
	}

	return []string{}
}

// isValidEnvVarName checks if a string is a valid environment variable name
func isValidEnvVarName(name string) bool {
	if name == "" {
		return false
	}
	for _, ch := range name {
		// Allow alphanumeric and underscore only
		if !((ch >= 'A' && ch <= 'Z') || (ch >= 'a' && ch <= 'z') || (ch >= '0' && ch <= '9') || ch == '_') {
			return false
		}
	}
	return true
}

// SanitizeForMarkdown removes NUL bytes and ensures valid UTF-8
// This prevents binary corruption in markdown files
func SanitizeForMarkdown(s string) string {
	// Remove all NUL bytes
	s = strings.ReplaceAll(s, "\x00", "")
	// Strip BOM
	s = strings.TrimPrefix(s, "\uFEFF")
	// Ensure valid UTF-8
	if !utf8.ValidString(s) {
		s = strings.ToValidUTF8(s, "")
	}
	return s
}

// fileExists checks if a file exists in the root path
func (s *Scanner) fileExists(filename string) bool {
	path := filepath.Join(s.rootPath, filename)
	_, err := os.Stat(path)
	return err == nil
}

// isExcluded checks if a path should be excluded
func (s *Scanner) isExcluded(path string) bool {
	for _, excluded := range s.excludeDirs {
		if strings.Contains(path, excluded) {
			return true
		}
	}
	return false
}
