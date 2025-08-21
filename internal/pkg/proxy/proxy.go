package proxy

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

type MCPProxy struct {
	remotes map[string]*RemoteServers
	context context.Context
	tools   []*mcp.ListToolsResult
}

type RemoteServers struct {
	id      string
	client  *mcp.Client
	session *mcp.ClientSession
	tools   *mcp.ListToolsResult
}

func NewProxy(ctx context.Context) *MCPProxy {
	proxy := MCPProxy{
		context: ctx,
	}
	proxy.remotes = make(map[string]*RemoteServers)
	return &proxy
}

func (prxy *MCPProxy) AddRemote(id string, client *mcp.Client, session *mcp.ClientSession) (err error) {
	if _, ok := prxy.remotes[id]; ok {
		return fmt.Errorf("remote server/resource is allrary configure: %s", id)
	}
	prxy.remotes[id] = &RemoteServers{
		id:      id,
		client:  client,
		session: session,
	}
	tools, err := session.ListTools(prxy.context, nil)
	if err != nil {
		return fmt.Errorf("failed to get tools for remote %s: %w", id, err)
	}
	prxy.remotes[id].tools = tools
	prxy.tools = append(prxy.tools, tools)
	slog.Debug("Added remote %s with %d tools", id, len(tools.Tools))
	return nil
}

/*
// GetTools implements mcp.ToolHandler
func (prxy *MCPProxy) GetTools(ctx context.Context) ([]*mcp.Tool, error) {
	return prxy.tools, nil
}

// ExecuteTool implements mcp.ToolHandler
func (prxy *MCPProxy) ExecuteTool(ctx context.Context, req *mcp.ExecuteToolRequest) (*mcp.ExecuteToolResponse, error) {
	for _, remote := range prxy.remotes {
		for _, tool := range remote.tools {
			if tool.Name == req.ToolName {
				log.Printf("Executing tool %s on remote %s", req.ToolName, remote.id)
				return remote.session.ExecuteTool(ctx, req)
			}
		}
	}
	return nil, fmt.Errorf("tool not found: %s", req.ToolName)
}

func (prxy *MCPProxy) ListenAndServe(addr string) error {
	server := mcp.NewServer(&mcp.Implementation{ToolHandler: prxy}, nil)
	log.Printf("Starting MCP proxy server on %s", addr)
	return http.ListenAndServe(addr, server)
}

*/
