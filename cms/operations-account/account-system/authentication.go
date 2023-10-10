package authentication

import (
	"encoding/json"
	"fmt"
	"github.com/nbd-wtf/go-nostr"
	"net/http"
)

func loginHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	decoder := json.NewDecoder(r.Body)
	defer r.Body.Close()

	var evt nostr.Event
	if err := decoder.Decode(&evt); err != nil {
		http.Error(w, "Failed to parse request body", http.StatusBadRequest)
		return
	}

	isValid, err := evt.CheckSignature()
	if isValid {
		w.WriteHeader(http.StatusOK)
		fmt.Fprintf(w, "Login successful!")
	} else {
		w.WriteHeader(http.StatusUnauthorized)
		if err != nil {
			fmt.Fprintf(w, "Login failed! %v", err)
		} else {
			fmt.Fprintf(w, "Login failed!")
		}
	}
}
