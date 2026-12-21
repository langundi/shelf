package main

import (
	"context"
	"os"
	"path"
	"path/filepath"
	"testing"

	"github.com/urfave/cli/v3"
)

func runApp(t *testing.T, args ...string) error {
	t.Helper()
	app := newApp()
	app.ExitErrHandler = func(context.Context, *cli.Command, error) {}
	return app.Run(context.Background(), append([]string{"shelf"}, args...))
}

func exists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

func TestFlags(t *testing.T) {
	tests := []struct {
		name    string
		args    []string
		want    []string
		notWant []string
	}{
		{
			name:    "no flags",
			args:    []string{"app"},
			want:    []string{"cmd/api/main.go", "internal/db", "bin"},
			notWant: []string{string(EnvFile), string(DockerFile), string(MakeFile)},
		},
		{
			name:    "env only",
			args:    []string{"-e", "app"},
			want:    []string{string(EnvFile)},
			notWant: []string{string(DockerFile), string(MakeFile)},
		},
		{
			name:    "docker and makefile",
			args:    []string{"-d", "-m", "app"},
			want:    []string{string(DockerFile), string(MakeFile)},
			notWant: []string{string(EnvFile)},
		},
		{
			name:    "long names",
			args:    []string{"--env", "--makefile", "app"},
			want:    []string{string(EnvFile), string(MakeFile)},
			notWant: []string{string(DockerFile)},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Chdir(t.TempDir())

			if err := runApp(t, tt.args...); err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			for _, p := range tt.want {
				if !exists(path.Join("app", p)) {
					t.Errorf("expected %s to exists", p)
				}
			}
			for _, p := range tt.notWant {
				if exists(path.Join("app", p)) {
					t.Errorf("expected %s to NOT exists", p)
				}
			}
		})
	}
}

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
