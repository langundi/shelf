package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"os"
	"path/filepath"

	"github.com/urfave/cli/v3"
)

const mainGo = `package main

func main() {
}
`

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
				Name:    "init",
				Aliases: []string{"i"},
				Usage:   "Initialize go mod file",
			},
			&cli.BoolFlag{
				Name:    "env",
				Aliases: []string{"e"},
				Usage:   "Generate .env file",
			},
			&cli.BoolFlag{
				Name:    "docker",
				Aliases: []string{"d"},
				Usage:   "Generate docker compose file",
			},
			&cli.BoolFlag{
				Name:    "makefile",
				Aliases: []string{"m"},
				Usage:   "Generate Makefile",
			},
		},
		Action: run,
	}

	if err := cmd.Run(context.Background(), os.Args); err != nil {
		log.Fatal(err)
	}
}

func run(ctx context.Context, c *cli.Command) error {
	if c.NArg() != 1 {
		return cli.Exit("usage: shelf <project-name> [flags]", 2)
	}

	name := c.Args().First()
	// check if the directory already exists
	exists, err := dirExists(name)
	if err != nil {
		fmt.Println("error checking directory:", err)
		return nil
	}
	if exists {
		fmt.Printf("directory %s already exists, use another name\n", name)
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
		p := filepath.Join(name, d)
		if err := os.MkdirAll(p, 0o755); err != nil {
			return err
		}
	}

	path := filepath.Join(name, dirs[0], "main.go")
	if err := os.WriteFile(path, []byte(mainGo), 0o644); err != nil {
		return err
	}

	if c.Bool("init") {
		if err := initialize(); err != nil {
			return err
		}
	}
	if c.Bool("env") {
		if err := createEnv(); err != nil {
			return err
		}
	}
	if c.Bool("docker") {
		if err := createDockerCompose(); err != nil {
			return err
		}
	}
	if c.Bool("makefile") {
		if err := createMakefile(); err != nil {
			return err
		}
	}
	return nil
}

// Check if the directory already exists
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

func initialize() error {
	fmt.Println("initialize")
	return nil
}

func createEnv() error {
	fmt.Println("create .env file")
	return nil
}

func createDockerCompose() error {
	fmt.Println("create docker compose file")
	return nil
}

func createMakefile() error {
	fmt.Println("create Makefile")
	return nil
}
