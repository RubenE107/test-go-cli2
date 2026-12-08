package main

import (
	"database/sql"
	"log"
	"net/http"
	"os"

	_ "github.com/lib/pq"
)

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	dbURL := os.Getenv("DATABASE_URL")
	var db *sql.DB
	var err error
//XD
	// Intentar conectar a la base de datos si la variable existe
	if dbURL != "" {
		db, err = sql.Open("postgres", dbURL)
		if err != nil {
			log.Printf("Error al preparar la conexión a BD: %v", err)
		} else {
			defer db.Close()
			if err = db.Ping(); err != nil {
				log.Printf("No se pudo conectar a la BD (¿está lista?): %v", err)
			} else {
				log.Println("Conectado a PostgreSQL exitosamente")
			}
		}
	}

	// Endpoint de Healthcheck (para Uptime Kuma)
	http.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("OK"))
	})

	// Endpoint principal (Prueba de vida y BD)
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		status := "¡Hola desde tu backend en Go en Atlas!"
		if db != nil {
			status += "\n\nConectado a la base de datos."
		} else {
			status += "\n\nSin base de datos configurada."
		}
		w.Write([]byte(status))
	})

	log.Printf("🚀 Servidor escuchando en el puerto %s", port)
	if err := http.ListenAndServe(":"+port, nil); err != nil {
		log.Fatal(err)
	}
}
