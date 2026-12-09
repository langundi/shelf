package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"path/filepath"

	"github.com/urfave/cli/v3"
)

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

	api := filepath.Join(name, "cmd", "api")
	if err := os.MkdirAll(api, 0755); err != nil {
		return err
	}
	migrate := filepath.Join(name, "cmd", "migrate")
	if err := os.MkdirAll(migrate, 0755); err != nil {
		return err
	}
	services := filepath.Join(name, "internal", "services")
	if err := os.MkdirAll(services, 0755); err != nil {
		return err
	}
	handlers := filepath.Join(name, "internal", "handlers")
	if err := os.MkdirAll(handlers, 0755); err != nil {
		return err
	}
	middlewares := filepath.Join(name, "internal", "middlewares")
	if err := os.MkdirAll(middlewares, 0755); err != nil {
		return err
	}
	db := filepath.Join(name, "internal", "db")
	if err := os.MkdirAll(db, 0755); err != nil {
		return err
	}
	bin := filepath.Join(name, "bin")
	if err := os.MkdirAll(bin, 0755); err != nil {
		return err
	}

	fmt.Println("created project", name)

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
