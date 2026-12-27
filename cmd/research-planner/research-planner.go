package main

import (
	"embed"
	"io/fs"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"

	"research-planner/internal/data"
	"research-planner/internal/items"
)

//go:embed all:web-build
var webAssets embed.FS

func main() {
	var executablePath string
	var err error
	executablePath, err = os.Executable()
	if err != nil {
		log.Fatal(err)
	}

	var executableDirectory string = filepath.Dir(executablePath)
	var dataDirectory string = filepath.Join(executableDirectory, "data")
	var store *data.Store
	store, err = data.NewStore(dataDirectory)
	if err != nil {
		log.Fatal(err)
	}

	var itemService *items.Service = items.NewService(store)
	var app *application.App = application.New(application.Options{
		Name:        "research-planner",
		Description: "Local research item manager",
		Services: []application.Service{
			application.NewService(itemService),
		},
		Assets: application.AssetOptions{
			Handler: createAssetHandler(store),
		},
	})

	var window *application.WebviewWindow = app.Window.NewWithOptions(application.WebviewWindowOptions{
		Title:          "Research Planner",
		Width:          1080,
		Height:         760,
		MinWidth:       720,
		MinHeight:      520,
		EnableFileDrop: true,
		URL:            "/",
		Permissions: map[application.PermissionType]application.Permission{
			application.PermissionClipboardRead: application.PermissionAllow,
		},
		KeyBindings: map[string]func(window application.Window){
			"F12": func(window application.Window) {
				window.OpenDevTools()
			},
		},
	})

	window.OnWindowEvent(events.Common.WindowFilesDropped, func(event *application.WindowEvent) {
		var droppedFiles []string = event.Context().DroppedFiles()
		var targetID string = event.Context().DropTargetDetails().ElementID
		app.Event.Emit("research:files-dropped", map[string]interface{}{
			"files":  droppedFiles,
			"target": targetID,
		})
	})

	if err = app.Run(); err != nil {
		log.Fatal(err)
	}
}

func createAssetHandler(store *data.Store) http.Handler {
	var embeddedWebFS fs.FS
	var err error
	embeddedWebFS, err = fs.Sub(webAssets, "web-build")
	if err != nil {
		log.Fatal(err)
	}

	var staticHandler http.Handler = http.FileServer(http.FS(embeddedWebFS))
	return http.HandlerFunc(func(response http.ResponseWriter, request *http.Request) {
		const imageRoutePrefix string = "/research-images/"
		if strings.HasPrefix(request.URL.Path, imageRoutePrefix) {
			var imageID string = strings.TrimPrefix(request.URL.Path, imageRoutePrefix)
			var imagePath string
			var imageErr error
			imagePath, imageErr = store.ImagePath(imageID)
			if imageErr != nil {
				http.NotFound(response, request)
				return
			}
			http.ServeFile(response, request, imagePath)
			return
		}

		var assetPath string = strings.TrimPrefix(filepath.ToSlash(request.URL.Path), "/")
		if assetPath == "" {
			assetPath = "index.html"
		}
		if _, assetErr := fs.Stat(embeddedWebFS, assetPath); assetErr != nil {
			http.ServeFileFS(response, request, embeddedWebFS, "index.html")
			return
		}
		staticHandler.ServeHTTP(response, request)
	})
}
