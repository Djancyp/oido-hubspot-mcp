package main

import (
	"context"
	"fmt"
	"log"
	"sort"
	"strings"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

type handler struct{}

type ListArgs struct {
	ObjectType string `json:"object_type" jsonschema:"HubSpot object type: contacts, companies, deals, notes, tickets, tasks, or a custom object name."`
	Limit      int    `json:"limit" jsonschema:"Max records to return (default 20)"`
	Properties string `json:"properties" jsonschema:"Optional comma-separated property names to include, e.g. firstname,lastname,email. Empty returns HubSpot defaults."`
}

type SearchArgs struct {
	ObjectType string `json:"object_type" jsonschema:"HubSpot object type: contacts, companies, deals, notes, tickets, tasks, or a custom object name."`
	Query      string `json:"query" jsonschema:"Full-text search string (matches across the object's searchable fields)"`
	Limit      int    `json:"limit" jsonschema:"Max records to return (default 20)"`
	Properties string `json:"properties" jsonschema:"Optional comma-separated property names to include"`
}

type GetArgs struct {
	ObjectType string `json:"object_type" jsonschema:"HubSpot object type: contacts, companies, deals, notes, tickets, tasks, or a custom object name."`
	ID         string `json:"id" jsonschema:"Record ID"`
	Properties string `json:"properties" jsonschema:"Optional comma-separated property names to include"`
}

type CreateArgs struct {
	ObjectType string            `json:"object_type" jsonschema:"HubSpot object type: contacts, companies, deals, notes, tickets, tasks, or a custom object name."`
	Properties map[string]string `json:"properties" jsonschema:"Property name/value pairs to set, e.g. {\"email\":\"a@b.com\",\"firstname\":\"Ada\"}. For notes use hs_note_body."`
}

type UpdateArgs struct {
	ObjectType string            `json:"object_type" jsonschema:"HubSpot object type: contacts, companies, deals, notes, tickets, tasks, or a custom object name."`
	ID         string            `json:"id" jsonschema:"Record ID to update"`
	Properties map[string]string `json:"properties" jsonschema:"Property name/value pairs to change"`
}

type DeleteArgs struct {
	ObjectType string `json:"object_type" jsonschema:"HubSpot object type: contacts, companies, deals, notes, tickets, tasks, or a custom object name."`
	ID         string `json:"id" jsonschema:"Record ID to archive"`
}

type AssociateArgs struct {
	FromType string `json:"from_type" jsonschema:"Object type of the source record, e.g. notes or deals"`
	FromID   string `json:"from_id" jsonschema:"Source record ID"`
	ToType   string `json:"to_type" jsonschema:"Object type of the target record, e.g. contacts or companies"`
	ToID     string `json:"to_id" jsonschema:"Target record ID"`
}

func textResult(s string) *mcp.CallToolResult {
	return &mcp.CallToolResult{Content: []mcp.Content{&mcp.TextContent{Text: s}}}
}

func errResult(err error) *mcp.CallToolResult {
	return &mcp.CallToolResult{Content: []mcp.Content{&mcp.TextContent{Text: "Error: " + err.Error()}}, IsError: true}
}

// formatRecords renders records as a stable, readable block: ID plus sorted
// property lines, so the model gets deterministic output.
func formatRecords(recs []Record) string {
	if len(recs) == 0 {
		return "No records found."
	}
	var b strings.Builder
	fmt.Fprintf(&b, "Records (%d):\n", len(recs))
	for _, r := range recs {
		b.WriteString(formatRecord(&r))
	}
	return b.String()
}

func formatRecord(r *Record) string {
	var b strings.Builder
	fmt.Fprintf(&b, "\nid: %s\n", r.ID)
	keys := make([]string, 0, len(r.Properties))
	for k := range r.Properties {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		fmt.Fprintf(&b, "  %s: %s\n", k, r.Properties[k])
	}
	return b.String()
}

func (h *handler) List(ctx context.Context, _ *mcp.CallToolRequest, a ListArgs) (*mcp.CallToolResult, any, error) {
	c, err := newClient()
	if err != nil {
		return errResult(err), nil, nil
	}
	recs, err := c.List(ctx, a.ObjectType, a.Limit, a.Properties)
	if err != nil {
		return errResult(err), nil, nil
	}
	return textResult(formatRecords(recs)), nil, nil
}

func (h *handler) Search(ctx context.Context, _ *mcp.CallToolRequest, a SearchArgs) (*mcp.CallToolResult, any, error) {
	c, err := newClient()
	if err != nil {
		return errResult(err), nil, nil
	}
	recs, err := c.Search(ctx, a.ObjectType, a.Query, a.Limit, a.Properties)
	if err != nil {
		return errResult(err), nil, nil
	}
	return textResult(formatRecords(recs)), nil, nil
}

func (h *handler) Get(ctx context.Context, _ *mcp.CallToolRequest, a GetArgs) (*mcp.CallToolResult, any, error) {
	c, err := newClient()
	if err != nil {
		return errResult(err), nil, nil
	}
	r, err := c.Get(ctx, a.ObjectType, a.ID, a.Properties)
	if err != nil {
		return errResult(err), nil, nil
	}
	return textResult(formatRecord(r)), nil, nil
}

func (h *handler) Create(ctx context.Context, _ *mcp.CallToolRequest, a CreateArgs) (*mcp.CallToolResult, any, error) {
	c, err := newClient()
	if err != nil {
		return errResult(err), nil, nil
	}
	r, err := c.Create(ctx, a.ObjectType, a.Properties)
	if err != nil {
		return errResult(err), nil, nil
	}
	return textResult(fmt.Sprintf("Created %s id %s", a.ObjectType, r.ID)), nil, nil
}

func (h *handler) Update(ctx context.Context, _ *mcp.CallToolRequest, a UpdateArgs) (*mcp.CallToolResult, any, error) {
	c, err := newClient()
	if err != nil {
		return errResult(err), nil, nil
	}
	r, err := c.Update(ctx, a.ObjectType, a.ID, a.Properties)
	if err != nil {
		return errResult(err), nil, nil
	}
	return textResult(fmt.Sprintf("Updated %s id %s", a.ObjectType, r.ID)), nil, nil
}

func (h *handler) Delete(ctx context.Context, _ *mcp.CallToolRequest, a DeleteArgs) (*mcp.CallToolResult, any, error) {
	c, err := newClient()
	if err != nil {
		return errResult(err), nil, nil
	}
	if err := c.Delete(ctx, a.ObjectType, a.ID); err != nil {
		return errResult(err), nil, nil
	}
	return textResult(fmt.Sprintf("Archived %s id %s", a.ObjectType, a.ID)), nil, nil
}

func (h *handler) Associate(ctx context.Context, _ *mcp.CallToolRequest, a AssociateArgs) (*mcp.CallToolResult, any, error) {
	c, err := newClient()
	if err != nil {
		return errResult(err), nil, nil
	}
	if err := c.Associate(ctx, a.FromType, a.FromID, a.ToType, a.ToID); err != nil {
		return errResult(err), nil, nil
	}
	return textResult(fmt.Sprintf("Associated %s/%s → %s/%s", a.FromType, a.FromID, a.ToType, a.ToID)), nil, nil
}

// RunMCPServer registers tools and serves over stdio.
func RunMCPServer() {
	h := &handler{}
	server := mcp.NewServer(&mcp.Implementation{Name: "oido-hubspot", Version: "1.0.0"}, nil)

	mcp.AddTool(server, &mcp.Tool{
		Name:        "hubspot_list",
		Description: "List records of any HubSpot CRM object type (contacts, companies, deals, notes, tickets, tasks, custom objects).",
	}, h.List)
	mcp.AddTool(server, &mcp.Tool{
		Name:        "hubspot_search",
		Description: "Full-text search records of a HubSpot object type.",
	}, h.Search)
	mcp.AddTool(server, &mcp.Tool{
		Name:        "hubspot_get",
		Description: "Get a single HubSpot record by ID.",
	}, h.Get)
	mcp.AddTool(server, &mcp.Tool{
		Name:        "hubspot_create",
		Description: "Create a HubSpot record from property name/value pairs. For a note, use object_type=notes and property hs_note_body.",
	}, h.Create)
	mcp.AddTool(server, &mcp.Tool{
		Name:        "hubspot_update",
		Description: "Update a HubSpot record's properties by ID.",
	}, h.Update)
	mcp.AddTool(server, &mcp.Tool{
		Name:        "hubspot_delete",
		Description: "Archive (delete) a HubSpot record by ID.",
	}, h.Delete)
	mcp.AddTool(server, &mcp.Tool{
		Name:        "hubspot_associate",
		Description: "Link two HubSpot records using the default association, e.g. attach a note to a contact or a deal to a company.",
	}, h.Associate)

	log.Println("Oido HubSpot MCP Server starting on stdio...")
	if err := server.Run(context.Background(), &mcp.StdioTransport{}); err != nil {
		log.Fatalf("server error: %v", err)
	}
}
