package main

import (
	"context"
	"fmt"
	tea "github.com/charmbracelet/bubbletea"
	"os"

	"rex-jira/ui"
	"rex-jira/workspace"
)

func run() error {
	if len(os.Args) == 4 && os.Args[1] == "--agent" {
		b, err := workspace.Read(os.Args[2])
		if err != nil {
			return err
		}
		return workspace.Launch(os.Args[3], b)
	}
	if len(os.Args) == 3 && os.Args[1] == "--brief" {
		b, err := workspace.Read(os.Args[2])
		if err != nil {
			return err
		}
		_, err = tea.NewProgram(ui.NewBrief(context.Background(), b), tea.WithAltScreen()).Run()
		return err
	}
	if len(os.Args) == 2 && (os.Args[1] == "--settings-read" || os.Args[1] == "--settings-save") {
		return configure(os.Args[1] == "--settings-save")
	}
	if len(os.Args) == 2 && os.Args[1] == "--settings" {
		saved, err := editSettings()
		if saved {
			fmt.Println("Đã lưu cấu hình Jira. Mở lại sidebar để áp dụng.")
		}
		return err
	}
	sidebar := len(os.Args) == 2 && os.Args[1] == "--sidebar"
	client, err := configuredClient(sidebar)
	if sidebar && err != nil {
		saved, editErr := editSettings()
		if editErr != nil || !saved {
			return editErr
		}
		client, err = configuredClient(true)
	}
	if err != nil {
		return err
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	_, err = tea.NewProgram(ui.New(ctx, client), tea.WithAltScreen()).Run()
	return err
}
func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
