package dnsconfig

import (
	"fmt"
	"net"
	"os"
	"strings"
	"sync"
)

type Manager struct {
	mu       sync.Mutex
	filePath string
}

func NewManager(filePath string) *Manager {
	return &Manager{filePath: filePath}
}

func (m *Manager) readFile() (string, error) {
	data, err := os.ReadFile(m.filePath)
	if err != nil {
		if os.IsNotExist(err) {
			return "", nil
		}
		return "", fmt.Errorf("failed to read %s: %w", m.filePath, err)
	}
	return string(data), nil
}

func (m *Manager) writeFile(content string) error {
	if err := os.WriteFile(m.filePath, []byte(content), 0644); err != nil {
		return fmt.Errorf("failed to write %s: %w", m.filePath, err)
	}
	return nil
}

func parseDNSServers(content string) (servers []string, otherLines []string) {
	lines := strings.Split(content, "\n")
	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" {
			continue
		}
		if strings.HasPrefix(trimmed, "nameserver") {
			fields := strings.Fields(trimmed)
			if len(fields) >= 2 {
				servers = append(servers, fields[1])
			}
		} else {
			otherLines = append(otherLines, line)
		}
	}
	return
}

func buildContent(servers []string, otherLines []string) string {
	var sb strings.Builder
	for _, line := range otherLines {
		sb.WriteString(line)
		sb.WriteString("\n")
	}
	for _, s := range servers {
		sb.WriteString("nameserver ")
		sb.WriteString(s)
		sb.WriteString("\n")
	}
	return sb.String()
}

func ValidateIP(ip string) error {
	if strings.TrimSpace(ip) == "" {
		return fmt.Errorf("IP address cannot be empty")
	}
	if net.ParseIP(ip) == nil {
		return fmt.Errorf("invalid IP address: %s", ip)
	}
	return nil
}

func (m *Manager) AddServer(ip string) error {
	if err := ValidateIP(ip); err != nil {
		return err
	}

	m.mu.Lock()
	defer m.mu.Unlock()

	content, err := m.readFile()
	if err != nil {
		return err
	}

	servers, otherLines := parseDNSServers(content)

	for _, s := range servers {
		if s == ip {
			return fmt.Errorf("DNS server %s already exists", ip)
		}
	}

	servers = append(servers, ip)
	return m.writeFile(buildContent(servers, otherLines))
}

func (m *Manager) RemoveServer(ip string) error {
	if err := ValidateIP(ip); err != nil {
		return err
	}

	m.mu.Lock()
	defer m.mu.Unlock()

	content, err := m.readFile()
	if err != nil {
		return err
	}

	servers, otherLines := parseDNSServers(content)

	found := false
	var newServers []string
	for _, s := range servers {
		if s == ip {
			found = true
			continue
		}
		newServers = append(newServers, s)
	}

	if !found {
		return fmt.Errorf("DNS server %s not found", ip)
	}

	return m.writeFile(buildContent(newServers, otherLines))
}

func (m *Manager) ListServers() ([]string, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	content, err := m.readFile()
	if err != nil {
		return nil, err
	}

	servers, _ := parseDNSServers(content)
	if servers == nil {
		servers = []string{}
	}
	return servers, nil
}
