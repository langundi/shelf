package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestDirExists(t *testing.T) {
	// Make a temporary directory and file
	dir := t.TempDir()
	file := filepath.Join(dir, "file.txt")
	if err := os.WriteFile(file, nil, 0o644); err != nil {
		t.Fatal(err)
	}

	// Table based testing
	tests := []struct {
		name string // testname
		path string
		want bool
	}{
		{"existing dir", dir, true},
		{"missing path", filepath.Join(dir, "nope"), false},
		{"path is a file", file, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := dirExists(tt.path)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tt.want {
				t.Errorf("dirExists(%q) = %v, want %v", tt.path, got, tt.want)
			}
		})
	}
}

func TestCreateEnv(t *testing.T) {
	project := t.TempDir()

	if err := createEnv(project); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(project, string(EnvFile))); err != nil {
		t.Fatalf(".env was not created: %v", err)
	}
}

func TestCreateDockerCompose(t *testing.T) {
	project := t.TempDir()

	if err := createDockerCompose(project); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(project, string(DockerFile))); err != nil {
		t.Fatalf("docker-compose.yml was not created: %v", err)
	}
}

func TestCreateMakefile(t *testing.T) {
	project := t.TempDir()

	if err := createMakefile(project); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(project, string(MakeFile))); err != nil {
		t.Fatalf("makefile was not created: %v", err)
	}
}
