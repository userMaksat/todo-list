package main

import (
	"embed"
	"log"
	"os"
	"path/filepath"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"

	"todo-list/internal/store"
)

//go:embed all:frontend/dist
var assets embed.FS

func main() {
	s := store.New(dataFilePath())
	if err := s.Load(); err != nil {
		// Better to fail fast than to start with an empty list and
		// overwrite data the user could still recover.
		log.Fatalf("Failed to load tasks: %v", err)
	}

	err := wails.Run(&options.App{
		Title:  "To Do List",
		Width:  1024,
		Height: 768,
		AssetServer: &assetserver.Options{
			Assets: assets,
		},
		Bind: []interface{}{
			NewApp(s),
		},
	})
	if err != nil {
		log.Fatalf("Failed to run app: %v", err)
	}
}

// dataFilePath returns the task file location inside the user's
// configuration directory, falling back to the working directory when
// that directory cannot be determined.
func dataFilePath() string {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "data.json"
	}
	return filepath.Join(dir, "todo-list", "tasks.json")
}
