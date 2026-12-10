package main

import (
	"embed"
	"io/fs"
	"net/http"
	"os"
	"strings"
)

// El asterisco (*) es obligatorio para incluir todos los .html de la raíz
//go:embed *.html
var staticFiles embed.FS

func main() {
	// Usamos staticFiles directamente sin fs.Sub
	fileServer := http.FileServer(http.FS(staticFiles))

	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		cleanPath := strings.TrimPrefix(r.URL.Path, "/")

		// Si no es la raíz y no termina en "/", probamos si existe con .html
		if cleanPath != "" && !strings.HasSuffix(cleanPath, "/") {
			if _, err := fs.Stat(staticFiles, cleanPath); err != nil {
				if _, err := fs.Stat(staticFiles, cleanPath+".html"); err == nil {
					r.URL.Path += ".html"
				}
			}
		}

		fileServer.ServeHTTP(w, r)
	})

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	http.ListenAndServe(":"+port, nil)
}
