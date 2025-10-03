package main

import (
	"fmt"
	"net/http"
	"os"

	"github.com/julienschmidt/httprouter"
	"github.com/joho/godotenv"
	"github.com/syrlramadhan/pendaftaran-coc/config"
	"github.com/syrlramadhan/pendaftaran-coc/controller"
	"github.com/syrlramadhan/pendaftaran-coc/repository"
	"github.com/syrlramadhan/pendaftaran-coc/service"
)

func main() {
	if err := godotenv.Load(); err != nil {
		fmt.Println("Warning: .env file not found")
	}

	appPort := os.Getenv("APP_PORT")
	if appPort == "" {
		appPort = "8000"
	}
	fmt.Println("Listening on port", appPort)

	db, err := config.ConnectToDatabase()
	if err != nil {
		panic(fmt.Errorf("database connection failed: %w", err))
	}
	defer db.Close()

	pendaftarRepository := repository.NewPendaftarRepository()
	pendaftarService := service.NewPendaftarService(pendaftarRepository, db)
	pendaftarController := controller.NewPendaftarController(pendaftarService)

	router := httprouter.New()
	router.POST("/api/pendaftar/add", pendaftarController.CreatePendaftar)
	router.POST("/api/admin/login", pendaftarController.LoginAdmin)
	router.GET("/api/pendaftar/get", pendaftarController.ReadPendaftar)
	router.ServeFiles("/api/pendaftar/uploads/*filepath", http.Dir("uploads"))
	router.ServeFiles("/api/pendaftar/database/*filepath", http.Dir("database"))

	// Bungkus router dengan CORS middleware
	handler := corsMiddleware(router)

	server := http.Server{
		Addr:    fmt.Sprintf(":%s", appPort),
		Handler: handler,
	}

	fmt.Println("Server started successfully")
	if err := server.ListenAndServe(); err != nil {
		panic(fmt.Errorf("server failed: %w", err))
	}
}

func corsMiddleware(next http.Handler) http.Handler {
	frontendURL := os.Getenv("FRONTEND_URL")
	if frontendURL == "" {
		frontendURL = "https://pendaftaran-seminar.vercel.app" 
	}

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", frontendURL)
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
		w.Header().Set("Access-Control-Allow-Credentials", "true") 

		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusOK)
			return
		}

		next.ServeHTTP(w, r)
	})
}