package httpapi

import (
	"net/http"
)

func NewRouter() http.Handler {
	mux := http.NewServeMux()                    //создаем маршрутизатор
	mux.HandleFunc("GET /health", HealthHandler) //регистрация маршрута
	return mux
}
