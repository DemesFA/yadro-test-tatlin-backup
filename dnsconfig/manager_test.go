package dnsconfig

import (
	"os"
	"path/filepath"
	"testing"
)

func tempManager(t *testing.T) (*Manager, string) {
	t.Helper()
	dir := t.TempDir()
	path := filepath.Join(dir, "resolv.conf")
	return NewManager(path), path
}

func tempManagerWithContent(t *testing.T, content string) (*Manager, string) {
	t.Helper()
	m, path := tempManager(t)
	if err := os.WriteFile(path, []byte(content), 0644); err != nil {
		t.Fatal(err)
	}
	return m, path
}

func TestAddServer(t *testing.T) {
	m, _ := tempManager(t)

	if err := m.AddServer("8.8.8.8"); err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	servers, err := m.ListServers()
	if err != nil {
		t.Fatal(err)
	}
	if len(servers) != 1 || servers[0] != "8.8.8.8" {
		t.Fatalf("expected [8.8.8.8], got %v", servers)
	}
}

func TestAddServerDuplicate(t *testing.T) {
	m, _ := tempManager(t)

	_ = m.AddServer("8.8.8.8")
	err := m.AddServer("8.8.8.8")
	if err == nil {
		t.Fatal("expected error for duplicate, got nil")
	}
}

func TestAddServerInvalidIP(t *testing.T) {
	m, _ := tempManager(t)

	err := m.AddServer("not-an-ip")
	if err == nil {
		t.Fatal("expected error for invalid IP, got nil")
	}
}

func TestAddServerEmptyIP(t *testing.T) {
	m, _ := tempManager(t)

	err := m.AddServer("")
	if err == nil {
		t.Fatal("expected error for empty IP, got nil")
	}
}

func TestRemoveServer(t *testing.T) {
	m, _ := tempManager(t)

	_ = m.AddServer("8.8.8.8")
	_ = m.AddServer("1.1.1.1")

	if err := m.RemoveServer("8.8.8.8"); err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	servers, _ := m.ListServers()
	if len(servers) != 1 || servers[0] != "1.1.1.1" {
		t.Fatalf("expected [1.1.1.1], got %v", servers)
	}
}

func TestRemoveServerNotFound(t *testing.T) {
	m, _ := tempManager(t)

	err := m.RemoveServer("8.8.8.8")
	if err == nil {
		t.Fatal("expected error, got nil")
	}
}

func TestRemoveServerInvalidIP(t *testing.T) {
	m, _ := tempManager(t)

	err := m.RemoveServer("invalid")
	if err == nil {
		t.Fatal("expected error for invalid IP, got nil")
	}
}

func TestListServersEmpty(t *testing.T) {
	m, _ := tempManager(t)

	servers, err := m.ListServers()
	if err != nil {
		t.Fatal(err)
	}
	if len(servers) != 0 {
		t.Fatalf("expected empty list, got %v", servers)
	}
}

func TestListServersPreservesOtherLines(t *testing.T) {
	content := `# random line
search example.com
nameserver 8.8.8.8
nameserver 1.1.1.1
`
	m, path := tempManagerWithContent(t, content)

	servers, err := m.ListServers()
	if err != nil {
		t.Fatal(err)
	}
	if len(servers) != 2 {
		t.Fatalf("expected 2 servers, got %v", servers)
	}

	_ = m.AddServer("9.9.9.9")

	data, _ := os.ReadFile(path)
	fileContent := string(data)
	if !contains(fileContent, "# random line") {
		t.Fatal("comment line was lost")
	}
	if !contains(fileContent, "search example.com") {
		t.Fatal("search line was lost")
	}
}

func TestAddIPv6Server(t *testing.T) {
	m, _ := tempManager(t)

	if err := m.AddServer("2001:4860:4860::8888"); err != nil {
		t.Fatalf("expected no error for IPv6, got %v", err)
	}

	servers, _ := m.ListServers()
	if len(servers) != 1 || servers[0] != "2001:4860:4860::8888" {
		t.Fatalf("expected [2001:4860:4860::8888], got %v", servers)
	}
}

func TestMultipleOperations(t *testing.T) {
	m, _ := tempManager(t)

	_ = m.AddServer("8.8.8.8")
	_ = m.AddServer("1.1.1.1")
	_ = m.AddServer("9.9.9.9")
	_ = m.RemoveServer("1.1.1.1")

	servers, _ := m.ListServers()
	if len(servers) != 2 {
		t.Fatalf("expected 2 servers, got %d", len(servers))
	}
	if servers[0] != "8.8.8.8" || servers[1] != "9.9.9.9" {
		t.Fatalf("expected [8.8.8.8 9.9.9.9], got %v", servers)
	}
}

func contains(s, substr string) bool {
	return len(s) >= len(substr) && searchSubstring(s, substr)
}

func searchSubstring(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}
