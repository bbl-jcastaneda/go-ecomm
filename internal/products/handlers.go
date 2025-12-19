package products

import (
	"log"
	"net/http"

	"github.com/jado99kc/ecomm-api/internal/json"
)

type handler struct {
	service Service
}

func NewHandler(service Service) *handler {
	return &handler{
		service: service,
	}
}

func (h *handler) ListProducts(w http.ResponseWriter, r *http.Request) {

	err := h.service.ListProducts(r.Context())
	if err != nil {
		log.Println(err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	products := struct {
		Products []string `json:"products"`
	}{}
	//call service to list products

	// return JSON in http response
	json.Write(w, http.StatusOK, products)
}
