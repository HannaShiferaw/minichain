package main

import (
	"encoding/json"
	"log"
	"net/http"
	"os"
	"strings"
)

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}

func decodeShipment(r *http.Request, w http.ResponseWriter) (Shipment, bool) {
	var sh Shipment
	if err := json.NewDecoder(r.Body).Decode(&sh); err != nil {
		writeError(w, http.StatusBadRequest, "bad json")
		return sh, false
	}
	return sh, true
}

func validateShipment(sh Shipment) string {
	if strings.TrimSpace(sh.ID) == "" {
		return "id is required"
	}
	if strings.TrimSpace(sh.FarmerName) == "" {
		return "farmerName is required"
	}
	if strings.TrimSpace(sh.ExporterName) == "" {
		return "exporterName is required"
	}
	if strings.TrimSpace(sh.Destination) == "" {
		return "destination is required"
	}
	if strings.TrimSpace(sh.CropType) == "" {
		return "cropType is required"
	}
	if sh.QuantityKg <= 0 {
		return "quantityKg must be more than 0"
	}
	if sh.ValueUSD < 0 {
		return "valueUSD cannot be negative"
	}
	return ""
}

func newMux(store *Store) http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			writeError(w, http.StatusMethodNotAllowed, "method not allowed")
			return
		}
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok", "service": "minichain"})
	})

	mux.HandleFunc("/chain", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			writeError(w, http.StatusMethodNotAllowed, "method not allowed")
			return
		}
		writeJSON(w, http.StatusOK, store.Chain().Blocks)
	})

	mux.HandleFunc("/chain/validate", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			writeError(w, http.StatusMethodNotAllowed, "method not allowed")
			return
		}
		if err := store.Chain().Validate(); err != nil {
			writeJSON(w, http.StatusOK, map[string]any{"valid": false, "error": err.Error()})
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"valid": true})
	})

	mux.HandleFunc("/api/shipments", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			writeJSON(w, http.StatusOK, store.Chain().Shipments())
		case http.MethodPost:
			sh, ok := decodeShipment(r, w)
			if !ok {
				return
			}
			if msg := validateShipment(sh); msg != "" {
				writeError(w, http.StatusBadRequest, msg)
				return
			}
			sh.Status = "CREATED"
			sh.BankApprovalState = "PENDING"
			if _, err := store.AddShipment(sh); err != nil {
				if err == errDuplicate {
					writeError(w, http.StatusConflict, "shipment already exists")
					return
				}
				writeError(w, http.StatusInternalServerError, "could not save shipment")
				return
			}
			writeJSON(w, http.StatusCreated, sh)
		default:
			writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		}
	})

	mux.HandleFunc("/api/shipments/", func(w http.ResponseWriter, r *http.Request) {
		rest := strings.TrimPrefix(r.URL.Path, "/api/shipments/")
		parts := strings.Split(rest, "/")
		id := parts[0]
		if id == "" {
			writeError(w, http.StatusNotFound, "shipment not found")
			return
		}

		// Approve or reject: POST /api/shipments/{id}/approve or /reject
		if len(parts) == 2 && r.Method == http.MethodPost {
			latest, ok := store.Chain().Latest(id)
			if !ok {
				writeError(w, http.StatusNotFound, "shipment not found")
				return
			}
			switch parts[1] {
			case "approve":
				latest.Status = "BANK_APPROVED"
				latest.BankApprovalState = "APPROVED"
			case "reject":
				latest.Status = "BANK_REJECTED"
				latest.BankApprovalState = "REJECTED"
			default:
				writeError(w, http.StatusNotFound, "shipment not found")
				return
			}
			if _, err := store.UpdateShipment(latest); err != nil {
				writeError(w, http.StatusInternalServerError, "could not save shipment")
				return
			}
			writeJSON(w, http.StatusOK, latest)
			return
		}

		if len(parts) != 1 || r.Method != http.MethodGet {
			writeError(w, http.StatusMethodNotAllowed, "method not allowed")
			return
		}
		latest, ok := store.Chain().Latest(id)
		if !ok {
			writeError(w, http.StatusNotFound, "shipment not found")
			return
		}
		writeJSON(w, http.StatusOK, latest)
	})

	return mux
}

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	chainFile := os.Getenv("CHAIN_FILE")
	if chainFile == "" {
		chainFile = "chain.json"
	}

	store, err := NewStore(chainFile)
	if err != nil {
		log.Fatalf("cannot open chain store: %v", err)
	}

	log.Printf("minichain listening on :%s", port)
	if err := http.ListenAndServe(":"+port, newMux(store)); err != nil {
		log.Fatalf("server failed: %v", err)
	}
}
