package main

import "net/http"

func (c *apiConfig) handleReset(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	c.fileserverHits.Store(0)
}
