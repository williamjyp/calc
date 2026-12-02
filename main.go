package main

import (
	"calc/src/handler"
	"calc/src/repository"
	"calc/src/service"
	"context"
	"fmt"
	"net/http"
	"os"

	"github.com/jackc/pgx/v5"
)

func main() {
	dsn := "postgres://postgres:siuik@localhost:5432/calc?sslmode=disable"

	conn, err := pgx.Connect(context.Background(), dsn)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Unable to connect to database: %v\n", err)
		os.Exit(1)
	}
	defer conn.Close(context.Background())

	fmt.Println("Berhasil terhubung ke PostgreSQL!")

	router := http.NewServeMux()
	asetRepo := repository.NewAsetRepo(conn)
	asetService := service.NewAsetService(asetRepo)
	asetHandler := handler.NewAsetHandler(asetRepo, asetService)
	kategoriRepo := repository.NewKategoriRepo(conn)
	kategoriService := service.NewKategoriService(kategoriRepo)
	kategoriHandler := handler.NewKategoriHandler(kategoriRepo, kategoriService)
	pemakaianRepo := repository.NewPemakaianRepo(conn)
	pemakaianService := service.NewPemakaianService(pemakaianRepo)
	pemakaianHandler := handler.NewPemakaianHandler(pemakaianRepo, pemakaianService)
	router.HandleFunc("GET /aset", asetHandler.GetAllAset)
	router.HandleFunc("POST /aset", asetHandler.CreateAset)
	router.HandleFunc("GET /kategori", kategoriHandler.GetAllKategori)
	router.HandleFunc("POST /kategori", kategoriHandler.CreateKategori)
	router.HandleFunc("GET /pemakaian", pemakaianHandler.GetAllPemakaian)
	router.HandleFunc("POST /pemakaian", pemakaianHandler.CreatePemakaian)

}
