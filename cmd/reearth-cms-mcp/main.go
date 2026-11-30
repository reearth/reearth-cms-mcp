package main

import (
	"context"
	"log"
	"os"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/reearth/reearth-cms-mcp/internal/handler"
	"github.com/reearth/reearth-cms-mcp/internal/logging"
	"github.com/reearth/reearth-cms-mcp/internal/version"
)

const defaultBaseURL = "https://api.cms.reearth.io/api"

func main() {
	cfg := handler.Config{
		Token:       os.Getenv("REEARTH_CMS_TOKEN"),
		BaseURL:     os.Getenv("REEARTH_CMS_BASE_URL"),
		WorkspaceID: os.Getenv("REEARTH_CMS_WORKSPACE_ID"),
	}
	if cfg.BaseURL == "" {
		cfg.BaseURL = defaultBaseURL
	}

	h, err := handler.New(cfg)
	if err != nil {
		log.Fatalf("failed to create handler: %v", err)
	}

	server := mcp.NewServer(&mcp.Implementation{
		Name:    version.Name,
		Title:   version.Title,
		Version: version.Version,
	}, nil)

	handler.Register(server, h)

	var transport mcp.Transport = &mcp.StdioTransport{}
	if logging.IsDebugEnabled() {
		transport = logging.NewLoggingTransport(transport, os.Stderr)
	}

	if err := server.Run(context.Background(), transport); err != nil {
		log.Fatal(err)
	}
}
