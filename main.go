package main

import (
	"net/http"
	"os"
	"path/filepath"
	"strings"
)

func main() {
	// Cambia "public" por la carpeta donde tienes tus archivos (o "." si están en la raíz)
	staticDir := "."
	fs := http.FileServer(http.Dir(staticDir))

	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		path := filepath.Join(staticDir, r.URL.Path)

		// Si la ruta no termina en "/" y el archivo no existe tal cual...
		if !strings.HasSuffix(r.URL.Path, "/") {
			if _, err := os.Stat(path); os.IsNotExist(err) {
				// Comprobamos si existe añadiendo ".html"
				if _, err := os.Stat(path + ".html"); err == nil {
					r.URL.Path += ".html"
				}
			}
		}

		fs.ServeHTTP(w, r)
	})

	// Railway asigna el puerto mediante la variable de entorno PORT
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	http.ListenAndServe(":"+port, nil)
}
