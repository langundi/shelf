package main

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/urfave/cli/v3"
)

const mainGo = `package main

func main() {
}
`

const helpMsg = `usage:
shelf <project-name> [flags]

help:
shelf --help, -h`

func main() {
	cli.VersionFlag = &cli.BoolFlag{
		Name:    "version",
		Aliases: []string{"v"},
		Usage:   "show version",
	}

	cmd := &cli.Command{
		Name:      "shelf",
		Usage:     "generate folder structure for go backend",
		Version:   "0.1.0",
		ArgsUsage: "<project-name>",
		Flags: []cli.Flag{
			&cli.BoolFlag{
				Name:    "all",
				Aliases: []string{"a"},
				Usage:   "enable all options (i, e, d, m)",
			},
			&cli.BoolFlag{
				Name:    "init",
				Aliases: []string{"i"},
				Usage:   "initialize go mod file",
			},
			&cli.BoolFlag{
				Name:    "env",
				Aliases: []string{"e"},
				Usage:   "create .env",
			},
			&cli.BoolFlag{
				Name:    "docker",
				Aliases: []string{"d"},
				Usage:   "create docker compose",
			},
			&cli.BoolFlag{
				Name:    "makefile",
				Aliases: []string{"m"},
				Usage:   "create makefile",
			},
		},
		Action: run,
	}

	if err := cmd.Run(context.Background(), os.Args); err != nil {
		fmt.Println(err)
	}
}

func run(ctx context.Context, c *cli.Command) error {
	if c.NArg() != 1 {
		return cli.Exit(helpMsg, 2)
	}

	project := c.Args().First()

	// Checks if the directory already exists
	exists, err := dirExists(project)
	if err != nil {
		fmt.Println("error checking directory:", err)
		return nil
	}
	if exists {
		fmt.Printf("directory %s already exists, use another name\n", project)
		return nil
	}

	dirs := []string{
		"cmd/api",
		"cmd/migrate",
		"internal/services",
		"internal/handlers",
		"internal/middlewares",
		"internal/db",
		"bin",
	}

	for _, d := range dirs {
		p := filepath.Join(project, d)
		if err := os.MkdirAll(p, 0o755); err != nil {
			return err
		}
	}

	// Write main.go file
	path := filepath.Join(project, dirs[0], "main.go")
	if err := os.WriteFile(path, []byte(mainGo), 0o644); err != nil {
		return err
	}

	if c.Bool("all") {
		if err := initialize(project); err != nil {
			// Removes project directory when error occured
			rm := exec.Command("rm", "-rf", project)
			rm.CombinedOutput()
			return err
		}
		if err := createEnv(project); err != nil {
			return err
		}
		if err := createDockerCompose(project); err != nil {
			return err
		}
		if err := createMakefile(project); err != nil {
			return err
		}
		// Prevent doing the other flags
		return nil
	}
	if c.Bool("init") {
		if err := initialize(project); err != nil {
			// Removes project directory when error occured
			rm := exec.Command("rm", "-rf", project)
			rm.CombinedOutput()
			return err
		}
	}
	if c.Bool("env") {
		if err := createEnv(project); err != nil {
			return err
		}
	}
	if c.Bool("docker") {
		if err := createDockerCompose(project); err != nil {
			return err
		}
	}
	if c.Bool("makefile") {
		if err := createMakefile(project); err != nil {
			return err
		}
	}
	return nil
}

// Checks if the directory already exists
func dirExists(path string) (bool, error) {
	info, err := os.Stat(path)
	if err == nil {
		return info.IsDir(), nil
	}
	if errors.Is(err, os.ErrNotExist) {
		return false, nil
	}
	return false, err
}

// Execute go mod init for the project
func initialize(project string) error {
	reader := bufio.NewReader(os.Stdin)
	fmt.Print("enter your github name: ")
	name, err := reader.ReadString('\n')
	if err != nil {
		return err
	}

	// Removes new line
	name = strings.TrimSpace(name)
	if strings.Contains(name, " ") {
		err := errors.New("error: name cannot have spaces")
		return err
	}

	cmd := exec.Command("go", "mod", "init", fmt.Sprintf("github.com/%s/%s", name, project))
	// Command runs on the current directory, this changes the directory
	// execution to the target project directory.
	cmd.Dir = project
	_, err = cmd.CombinedOutput()
	if err != nil {
		return err
	}
	fmt.Println("- go mod initialized")
	return nil
}

// Create .env
func createEnv(project string) error {
	path := filepath.Join(project, ".env")
	if err := os.WriteFile(path, nil, 0o644); err != nil {
		return err
	}
	fmt.Println("- .env created")
	return nil
}

// Create docker compose
func createDockerCompose(project string) error {
	path := filepath.Join(project, "docker-compose.yml")
	if err := os.WriteFile(path, nil, 0o644); err != nil {
		return err
	}
	fmt.Println("- docker compose created")
	return nil
}

// Create makefile
func createMakefile(project string) error {
	path := filepath.Join(project, "Makefile")
	if err := os.WriteFile(path, nil, 0o644); err != nil {
		return err
	}
	fmt.Println("- makefile created")
	return nil
}
