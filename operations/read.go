package operations

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"io"
	"log"
	"net/http"
	"strings"
	"sync"
)

var mu sync.Mutex

func LoadFromURL(url string) *canvas.Image {
	mu.Lock()
	defer mu.Unlock()
	resp, err := http.Get(url)
	if err != nil {
		log.Fatal(err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil
	}

	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil
	}

	parts := strings.Split(url, "/")
	name := parts[len(parts)-1]

	resource := fyne.NewStaticResource(name, data)
	image := canvas.NewImageFromResource(resource)
	return image
}
