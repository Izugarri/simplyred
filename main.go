package main

import (
	"embed"
	"io/fs"
	"net/http"
	"os"
	"strings"
)

// Cambia "public" por tu carpeta (o usa "*.html" si están en la raíz)
//go:embed .html
var staticFiles embed.FS

func main() {
	// Subcarpeta donde están los HTML (si usaste "//go:embed *.html", usa staticFiles directamente)
	subFS, _ := fs.Sub(staticFiles)
	fileServer := http.FileServer(http.FS(subFS))

	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		cleanPath := strings.TrimPrefix(r.URL.Path, "/")

		// Si no es la raíz y no termina en "/", probamos si existe con .html
		if cleanPath != "" && !strings.HasSuffix(cleanPath, "/") {
			if _, err := fs.Stat(subFS, cleanPath); err != nil {
				if _, err := fs.Stat(subFS, cleanPath+".html"); err == nil {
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
