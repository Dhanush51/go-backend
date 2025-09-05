package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"nodes/dao"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

type Response struct {
	Status  string `json:"status"`
	Message string `json:"message"`
	Data    any    `json:"data"`
	Error   any    `json:"error"`
}

func HandleSuccess(response http.ResponseWriter, statusCode int, message string, data any) {
	payload := Response{Status: "Success", Message: message, Data: data, Error: nil}

	response.Header().Set("Content-Type", "application/json")
	response.WriteHeader(statusCode)

	json.NewEncoder(response).Encode(payload)
}

func main() {
	r := chi.NewRouter()

	dsn := "host=aws-0-ap-south-1.pooler.supabase.com user=postgres.mhxgbxoydlrajrakmauv password=SKtC*9P&!ApdE2g dbname=postgres port=5432 sslmode=disable "
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		fmt.Println("Unable to connect to database")
		panic(1)
	} else {
		fmt.Println("Connected successfully")
	}

	r.Use(middleware.Logger)
	r.Get("/notes", func(w http.ResponseWriter, r *http.Request) {
		var my_notes []dao.Note
		err := db.Table("notes").Find(&my_notes).Error

		if err != nil {
			w.Write([]byte("Something went wrong"))
		} else {
			HandleSuccess(w, http.StatusOK, "Fetched all item", my_notes)
		}
	})

	r.Get("/notes/{id}", func(w http.ResponseWriter, r *http.Request) {
		id := chi.URLParam(r, "id")
		var notes dao.Note
		err := db.Table("notes").Where("id = ?", id).Find(&notes).Error
		if err != nil {
			w.Write([]byte("Something went wrong"))
		} else {
			HandleSuccess(w, http.StatusOK, "Fetched all item", notes)
		}

	})

	r.Post("/notes", func(w http.ResponseWriter, r *http.Request) {
		var note dao.Note

		err := json.NewDecoder(r.Body).Decode(&note)
		if err != nil {
			w.Write([]byte("Something went wrong"))
		} else {
			err := db.Table("notes").Create(&note).Error
			if err != nil {
				w.Write([]byte("Something went wrong"))
			} else {
				HandleSuccess(w, http.StatusCreated, "Data created", note)
			}
		}
	})
	r.Get("/notes/{color}", func(w http.ResponseWriter, r *http.Request) {
		color := chi.URLParam(r, "color")
		var notes dao.Note
		err := db.Table("notes").Where("color = ?", color).Find(&notes).Error

		if err != nil {
			w.Write([]byte("Something went wrong"))
		} else {
			HandleSuccess(w, http.StatusOK, "Fetched all item", notes)
		}
	})

	http.ListenAndServe(":3000", r)
}
