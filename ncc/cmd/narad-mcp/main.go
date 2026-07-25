package main

import (
	"os"

	"github.com/algoiq/narad/ncc/internal/mcp"
)

func main() {
	nccURL := os.Getenv("NARAD_NCC_URL")
	if nccURL == "" {
		nccURL = "http://localhost:9099"
	}

	nccToken := os.Getenv("NARAD_NCC_TOKEN")

	server := mcp.New(nccURL, nccToken)
	server.Run()
}
