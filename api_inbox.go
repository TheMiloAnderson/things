package main

import (
	"encoding/json"
	"net/http"
)

type inboxUpdateJSON struct {
	Inbox string `json:"inbox"`
}

func (a *App) apiInboxHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, apiJSONResponse{OK: false, Error: "method not allowed"})
		return
	}

	userID := userIDFromRequest(r)
	var body inboxUpdateJSON
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeJSON(w, http.StatusBadRequest, apiJSONResponse{OK: false, Error: "invalid JSON"})
		return
	}
	if err := a.Data.UpdateUserInbox(userID, body.Inbox); err != nil {
		writeJSON(w, http.StatusInternalServerError, apiJSONResponse{OK: false, Error: err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, apiJSONResponse{OK: true})
}
