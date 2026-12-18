package server

import (
	"encoding/json"
	"net/http"
	"path/filepath"
	"strings"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/psyb0t/ctxerrors"
	"github.com/psyb0t/linksosmol/internal/pkg/http/api"
	"github.com/psyb0t/linksosmol/internal/pkg/links"
	"github.com/stretchr/testify/require"
)

const (
	mcpTestPath = links.APIPrefix + mcpPath
	testTarget  = "https://example.com/"
)

type mcpTestTransport struct{}

func (mcpTestTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	authenticated := req.Clone(req.Context())
	authenticated.Header.Set(apiKeyHeader, testAPIKey)

	res, err := http.DefaultTransport.RoundTrip(authenticated)
	if err != nil {
		return nil, ctxerrors.Wrap(err, "send test MCP request")
	}

	return res, nil
}

func TestSQLiteMCP(t *testing.T) {
	t.Parallel()

	database := openSQLite(t, filepath.Join(t.TempDir(), "mcp.db"))
	srv := startTestServer(t, database)
	exerciseMCP(t, srv)
	testMCPRequestPolicy(t, srv)
}

func exerciseMCP(t *testing.T, srv testServer) {
	t.Helper()

	client := mcp.NewClient(&mcp.Implementation{
		Name: "linksosmol-test", Version: mcpAPIVersion,
	}, nil)
	session, err := client.Connect(t.Context(), &mcp.StreamableClientTransport{
		Endpoint: srv.base + mcpTestPath,
		HTTPClient: &http.Client{
			Transport: mcpTestTransport{}, Timeout: srv.client.Timeout,
		},
		DisableStandaloneSSE: true,
	}, nil)
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, session.Close()) })

	tools, err := session.ListTools(t.Context(), nil)
	require.NoError(t, err)

	names := make([]string, 0, len(tools.Tools))
	for _, tool := range tools.Tools {
		names = append(names, tool.Name)
	}

	require.ElementsMatch(t, []string{
		createLinkTool, getLinkTool, listLinksTool, updateLinkTool, deleteLinkTool,
	}, names)
	testMCPCRUD(t, srv, session)
}

func testMCPCRUD(t *testing.T, srv testServer, session *mcp.ClientSession) {
	t.Helper()

	args := map[string]any{"code": "mcp", "targetUrl": testTarget}
	callMCP(t, session, createLinkTool, args, false)
	callMCP(t, session, createLinkTool, args, true)
	callMCP(t, session, createLinkTool, map[string]any{"targetUrl": "file:///etc/hosts"}, true)

	redirect := srv.request(t, http.MethodGet, mcpPath, "")
	require.Equal(t, http.StatusFound, redirect.status)
	require.Equal(t, testTarget, redirect.header.Get("Location"))

	created := callMCP(t, session, createLinkTool, map[string]any{"targetUrl": testTarget}, false)

	var link api.Link
	decodeMCPResult(t, created, &link)
	require.NotEmpty(t, link.Code)
	generatedCode := link.Code

	page := callMCP(t, session, listLinksTool, map[string]any{"limit": 1}, false)

	var linksPage api.LinkPage
	decodeMCPResult(t, page, &linksPage)
	require.Len(t, linksPage.Items, 1)
	require.True(t, linksPage.HasMore)

	page = callMCP(t, session, listLinksTool, map[string]any{"limit": 1, "offset": 1}, false)
	decodeMCPResult(t, page, &linksPage)
	require.Len(t, linksPage.Items, 1)
	require.False(t, linksPage.HasMore)
	callMCP(t, session, listLinksTool, map[string]any{"limit": 0}, true)

	code := map[string]any{"code": "mcp"}
	callMCP(t, session, getLinkTool, code, false)
	callMCP(t, session, updateLinkTool, code, true)

	updated := callMCP(t, session, updateLinkTool, map[string]any{
		"code": "mcp",
		"redirect": map[string]any{
			"mode": "html", "delaySeconds": 5, "message": "Opening the destination.",
		},
	}, false)
	decodeMCPResult(t, updated, &link)
	require.Equal(t, api.RedirectHTML, link.Redirect.Mode)
	require.Equal(t, testTarget, link.TargetURL)

	waitPage := srv.request(t, http.MethodGet, mcpPath, "")
	require.Equal(t, http.StatusOK, waitPage.status)
	require.Contains(t, waitPage.body, "Opening the destination.")

	callMCP(t, session, deleteLinkTool, code, false)
	callMCP(t, session, deleteLinkTool, map[string]any{"code": generatedCode}, false)
	callMCP(t, session, getLinkTool, code, true)
	require.Equal(t, http.StatusNotFound, srv.request(t, http.MethodGet, mcpPath, "").status)
}

func callMCP(
	t *testing.T, session *mcp.ClientSession, name string, args map[string]any, isError bool,
) *mcp.CallToolResult {
	t.Helper()

	result, err := session.CallTool(t.Context(), &mcp.CallToolParams{Name: name, Arguments: args})
	require.NoError(t, err)
	require.Equal(t, isError, result.IsError, "%+v", result.Content)

	return result
}

func decodeMCPResult(t *testing.T, result *mcp.CallToolResult, target any) {
	t.Helper()

	data, err := json.Marshal(result.StructuredContent)
	require.NoError(t, err)
	require.NoError(t, json.Unmarshal(data, target))
}

func testMCPRequestPolicy(t *testing.T, srv testServer) {
	t.Helper()

	const body = `{"jsonrpc":"2.0","id":1,"method":"tools/list"}`
	for _, method := range []string{http.MethodGet, http.MethodPost, http.MethodDelete} {
		require.Equal(t, http.StatusUnauthorized, srv.request(t, method, mcpTestPath, body).status)
	}

	duplicate := srv.request(t, http.MethodPost, mcpTestPath, body, testAPIKey, testAPIKey)
	require.Equal(t, http.StatusUnauthorized, duplicate.status)

	req, err := http.NewRequestWithContext(
		t.Context(), http.MethodPost, srv.base+mcpTestPath, strings.NewReader(body),
	)
	require.NoError(t, err)
	req.Header.Set(apiKeyHeader, testAPIKey)
	req.Header.Set("Origin", "https://example.org")

	res, err := srv.client.Do(req)
	require.NoError(t, err)

	defer func() { require.NoError(t, res.Body.Close()) }()

	require.Equal(t, http.StatusForbidden, res.StatusCode)
}
