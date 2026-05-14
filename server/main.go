package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"github.com/DemesFA/yadro-test-tatlin-backup/dnsconfig"
)

type APIResponse struct {
	Success bool        `json:"success"`
	Data    interface{} `json:"data,omitempty"`
	Error   string      `json:"error,omitempty"`
}

type AddRemoveRequest struct {
	IP string `json:"ip"`
}

func main() {
	addr := flag.String("addr", ":8080", "listen address (host:port)")
	resolvPath := flag.String("resolv-conf", "/etc/resolv.conf", "path to resolv.conf")
	flag.Parse()

	manager := dnsconfig.NewManager(*resolvPath)

	mux := http.NewServeMux()

	mux.HandleFunc("/dns", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")

		switch r.Method {
		case http.MethodGet:
			handleList(w, manager)
		case http.MethodPost:
			handleAdd(w, r, manager)
		case http.MethodDelete:
			handleRemove(w, r, manager)
		default:
			w.WriteHeader(http.StatusMethodNotAllowed)
			json.NewEncoder(w).Encode(APIResponse{
				Success: false,
				Error:   "method not allowed",
			})
		}
	})

	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(APIResponse{Success: true, Data: "ok"})
	})

	go func() {
		sigCh := make(chan os.Signal, 1)
		signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)
		sig := <-sigCh
		log.Printf("Received signal %v, shutting down...", sig)
		os.Exit(0)
	}()

	fmt.Printf("DNS Manager server starting on %s\n", *addr)
	if err := http.ListenAndServe(*addr, mux); err != nil {
		log.Fatalf("Server failed: %v", err)
	}
}

func handleList(w http.ResponseWriter, manager *dnsconfig.Manager) {
	servers, err := manager.ListServers()
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(APIResponse{
			Success: false,
			Error:   err.Error(),
		})
		return
	}

	json.NewEncoder(w).Encode(APIResponse{
		Success: true,
		Data:    servers,
	})
}

func handleAdd(w http.ResponseWriter, r *http.Request, manager *dnsconfig.Manager) {
	var req AddRemoveRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(APIResponse{
			Success: false,
			Error:   "invalid request body: " + err.Error(),
		})
		return
	}

	if err := manager.AddServer(req.IP); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(APIResponse{
			Success: false,
			Error:   err.Error(),
		})
		return
	}

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(APIResponse{
		Success: true,
		Data:    fmt.Sprintf("DNS server %s added", req.IP),
	})
}

func handleRemove(w http.ResponseWriter, r *http.Request, manager *dnsconfig.Manager) {
	var req AddRemoveRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(APIResponse{
			Success: false,
			Error:   "invalid request body: " + err.Error(),
		})
		return
	}

	if err := manager.RemoveServer(req.IP); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(APIResponse{
			Success: false,
			Error:   err.Error(),
		})
		return
	}

	json.NewEncoder(w).Encode(APIResponse{
		Success: true,
		Data:    fmt.Sprintf("DNS server %s removed", req.IP),
	})
}
