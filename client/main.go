package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"time"

	"github.com/spf13/cobra"
)

type APIResponse struct {
	Success bool            `json:"success"`
	Data    json.RawMessage `json:"data,omitempty"`
	Error   string          `json:"error,omitempty"`
}

type AddRemoveRequest struct {
	IP string `json:"ip"`
}

var serverURL string

func main() {
	rootCmd := &cobra.Command{
		Use:   "dns-client",
		Short: "CLI client for DNS Manager server",
		Long:  "CLI client for DNS Manager server",
	}

	rootCmd.PersistentFlags().StringVarP(&serverURL, "server", "s", "http://localhost:8080", "DNS Manager server URL")

	addCmd := &cobra.Command{
		Use:   "add [ip]",
		Short: "Add a DNS server",
		Long:  "Add a DNS server",
		Args:  cobra.ExactArgs(1),
		Run: func(cmd *cobra.Command, args []string) {
			ip := args[0]
			body, _ := json.Marshal(AddRemoveRequest{IP: ip})
			resp, err := doRequest("POST", serverURL+"/dns", body)
			if err != nil {
				fmt.Fprintf(os.Stderr, "Error: %v\n", err)
				os.Exit(1)
			}
			printResponse(resp)
		},
	}

	removeCmd := &cobra.Command{
		Use:   "remove [ip]",
		Short: "Remove a DNS server",
		Long:  "Remove a DNS server",
		Args:  cobra.ExactArgs(1),
		Run: func(cmd *cobra.Command, args []string) {
			ip := args[0]
			body, _ := json.Marshal(AddRemoveRequest{IP: ip})
			resp, err := doRequest("DELETE", serverURL+"/dns", body)
			if err != nil {
				fmt.Fprintf(os.Stderr, "Error: %v\n", err)
				os.Exit(1)
			}
			printResponse(resp)
		},
	}

	listCmd := &cobra.Command{
		Use:   "list",
		Short: "List all DNS servers",
		Long:  "List all DNS servers",
		Args:  cobra.NoArgs,
		Run: func(cmd *cobra.Command, args []string) {
			resp, err := doRequest("GET", serverURL+"/dns", nil)
			if err != nil {
				fmt.Fprintf(os.Stderr, "Error: %v\n", err)
				os.Exit(1)
			}
			if resp.Success {
				var servers []string
				if err := json.Unmarshal(resp.Data, &servers); err == nil {
					if len(servers) == 0 {
						fmt.Println("No DNS servers configured.")
					} else {
						fmt.Println("DNS Servers:")
						for i, s := range servers {
							fmt.Printf("  %d. %s\n", i+1, s)
						}
					}
					return
				}
			}
			printResponse(resp)
		},
	}

	rootCmd.AddCommand(addCmd, removeCmd, listCmd)

	if err := rootCmd.Execute(); err != nil {
		os.Exit(1)
	}
}

func doRequest(method, url string, body []byte) (*APIResponse, error) {
	client := &http.Client{Timeout: 10 * time.Second}

	var bodyReader io.Reader
	if body != nil {
		bodyReader = bytes.NewReader(body)
	}

	req, err := http.NewRequest(method, url, bodyReader)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to server: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	var apiResp APIResponse
	if err := json.Unmarshal(respBody, &apiResp); err != nil {
		return nil, fmt.Errorf("failed to parse response: %s", string(respBody))
	}

	return &apiResp, nil
}

func printResponse(resp *APIResponse) {
	if resp.Success {
		var msg string
		if err := json.Unmarshal(resp.Data, &msg); err == nil {
			fmt.Println(msg)
		} else {
			fmt.Println("Success")
		}
	} else {
		fmt.Fprintf(os.Stderr, "Error: %s\n", resp.Error)
		os.Exit(1)
	}
}
