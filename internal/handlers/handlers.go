package handlers

import (
	"encoding/json"
	"fmt"
	"link-checker/internal/checker"
	"link-checker/internal/models"
	"link-checker/internal/pdf"
	"link-checker/internal/storage"
	"log"
	"net/http"
	"sync"
)

type Handler struct {
	storage *storage.Storage
	wg 		*sync.WaitGroup
}

func NewHandler(storage *storage.Storage) *Handler {
	return &Handler{
		storage: storage,
		wg: &sync.WaitGroup{},
	}
}

func (h *Handler) CheckLinks(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}
	var links models.ReqLinks
	if err := json.NewDecoder(r.Body).Decode(&links); err != nil {
		w.WriteHeader(http.StatusBadGateway)
		return
	}
	result := checker.CheckLinks(links.Links, h.wg)
	h.storage.CreateList(links.Links, result)
	resp := models.RespLinks{
		Result: result,
		LinksId: h.storage.GetNextid()-1,
	}
	
	b, _ := json.MarshalIndent(resp, " ", "	")
	w.Write(b)
}

func (h *Handler) GetList(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	} 
	var listsId models.ReqLists
	if err := json.NewDecoder(r.Body).Decode(&listsId); err != nil {
		w.WriteHeader(http.StatusBadGateway)
		return
	}

	lists := h.storage.GetList(listsId.ListId)
	b, err := pdf.GenerateReport(lists)
	if err != nil {
		log.Println(err)
		return
	}
	w.Header().Set("Content-Type", "application/pdf")
	w.Header().Set("Content-Disposition", "attachment; filename=links.pdf")
	w.Header().Set("Content-Length", fmt.Sprintf("%d", len(b)))
	w.Write(b)

}