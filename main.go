package main

import "log"

// Oido HubSpot MCP server. The Private App access token is injected by oido-core
// as HUBSPOT_TOKEN from the extension settings; this process consumes it.
func main() {
	log.Println("Starting Oido HubSpot MCP Server v1.0.0...")
	RunMCPServer()
}
