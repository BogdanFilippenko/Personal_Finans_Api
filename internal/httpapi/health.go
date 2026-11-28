package httpapi

import (
	"log"
	"net/http"
)

// http.ResponseWriter	Интерфейс для записи ответа  *http.Request	Указатель на структуру запроса
func HealthHandler(w http.ResponseWriter, r *http.Request) {
	//Установил заголовок Content-Type со значением application/json
	w.Header().Set("Content-Type", "application/json")
	//Установил HTTP-статус 200 OK через w.WriteHeader(...), используя константу http.StatusOK
	w.WriteHeader(http.StatusOK)

	_, err := w.Write([]byte(`{"status":"ok"}`))
	if err != nil {
		log.Printf("failed to write health response: %v", err)
		return
	}
}
