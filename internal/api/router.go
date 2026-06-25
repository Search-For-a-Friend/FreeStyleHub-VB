package api

import (
	"net/http"

	"github.com/gorilla/mux"
)

func NewRouter(mergeHandler *MergeHandler) *mux.Router {
	r := mux.NewRouter()

	r.HandleFunc("/merge", mergeHandler.HandleMerge).Methods("POST")
	r.HandleFunc("/downloads/{job_id}", mergeHandler.HandleDownload).Methods("GET")

	return r
}

func NewServer(addr string, handler http.Handler) *http.Server {
	return &http.Server{
		Addr:    addr,
		Handler: handler,
	}
}
