package main

type step struct {
	flag string
	exec func(project string) error
}

type file string
