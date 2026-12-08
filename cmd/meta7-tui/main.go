package main

import (
	"flag"
	"fmt"
	"os"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/widnyana/meta7-tui/internal/discover"
	"github.com/widnyana/meta7-tui/internal/tui"
)

var version = "dev"

func versionLine() string { return "meta7-tui " + version }

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "meta7-tui:", err)
		os.Exit(1)
	}
}

func run() error {
	refresh := flag.Duration("refresh", tui.DefaultRefresh, "auto refresh interval, 0 disables")
	showVersion := flag.Bool("version", false, "print the version and exit")
	flag.Parse()
	if *showVersion {
		fmt.Println(versionLine())
		return nil
	}
	if *refresh < 0 {
		return fmt.Errorf("refresh must not be negative: %s", *refresh)
	}
	cwd, err := os.Getwd()
	if err != nil {
		return err
	}
	root, err := discover.FindRoot(cwd)
	if err != nil {
		return fmt.Errorf("%w (searched upward from %s)", err, cwd)
	}
	entries, err := discover.Entries(root)
	if err != nil {
		return err
	}
	_, err = tea.NewProgram(tui.New(root, entries, tui.Config{Refresh: *refresh, Cwd: cwd}), tea.WithAltScreen()).Run()
	return err
}
