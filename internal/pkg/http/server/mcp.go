package server

import (
	"context"
	"errors"
	"net/http"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/psyb0t/aichteeteapee/serbewr"
	emseepee "github.com/psyb0t/aichteeteapee/serbewr/em-see-pee"
	"github.com/psyb0t/ctxerrors"
	"github.com/psyb0t/ctxerrors/commerr"
	"github.com/psyb0t/ctxscope"
	"github.com/psyb0t/linksosmol/internal/pkg/http/api"
)

const (
	mcpPath        = "/mcp"
	mcpAPIVersion  = "1.0.0"
	createLinkTool = "create_link"
	getLinkTool    = "get_link"
	listLinksTool  = "list_links"
	updateLinkTool = "update_link"
	deleteLinkTool = "delete_link"
)

var (
	errInvalidLinkInput = errors.New("invalid link input, check the tool arguments")
	errLinkNotFound     = errors.New("link not found")
	errLinkConflict     = errors.New("link code already exists")
	errLinkOperation    = errors.New("link operation failed")
)

type mcpRedirect struct {
	Mode         api.RedirectMode `json:"mode"                   jsonschema:"http or html"`
	StatusCode   int              `json:"statusCode,omitempty"   jsonschema:"HTTP status"`
	DelaySeconds int              `json:"delaySeconds,omitempty" jsonschema:"HTML wait: 0 to 3600s"`
	Message      string           `json:"message,omitempty"      jsonschema:"Waiting page text"`
}

type mcpCreateInput struct {
	Code      string       `json:"code,omitempty"     jsonschema:"Omit to generate a code."`
	TargetURL string       `json:"targetUrl"          jsonschema:"Absolute HTTP(S) destination"`
	Redirect  *mcpRedirect `json:"redirect,omitempty" jsonschema:"Defaults to HTTP 302."`
}

type mcpCodeInput struct {
	Code string `json:"code" jsonschema:"Short link code"`
}

type mcpListInput struct {
	Limit  *int `json:"limit,omitempty"  jsonschema:"Page size from 1 to 100. Defaults to 50."`
	Offset int  `json:"offset,omitempty" jsonschema:"Number of links to skip, starting at 0"`
}

type mcpUpdateInput struct {
	Code      string       `json:"code"                jsonschema:"Short link code"`
	TargetURL *string      `json:"targetUrl,omitempty" jsonschema:"New HTTP or HTTPS destination"`
	Redirect  *mcpRedirect `json:"redirect,omitempty"  jsonschema:"Replacement redirect settings"`
}

type mcpDeleteResult struct {
	Code    string `json:"code"`
	Deleted bool   `json:"deleted"`
}

func (h handler) mcpRoute() (serbewr.RouteConfig, error) {
	protocol := mcp.NewServer(&mcp.Implementation{Name: serviceName, Version: mcpAPIVersion}, nil)

	mcp.AddTool(protocol, &mcp.Tool{
		Name:        createLinkTool,
		Description: "Create a short link with an immediate or timed redirect.",
		Annotations: &mcp.ToolAnnotations{DestructiveHint: new(false), OpenWorldHint: new(false)},
	}, h.mcpCreate)
	mcp.AddTool(protocol, &mcp.Tool{
		Name:        getLinkTool,
		Description: "Get the destination and redirect settings for one short link.",
		Annotations: &mcp.ToolAnnotations{ReadOnlyHint: true, OpenWorldHint: new(false)},
	}, h.mcpGet)
	mcp.AddTool(protocol, &mcp.Tool{
		Name:        listLinksTool,
		Description: "List short links ordered by code. Use hasMore to page.",
		Annotations: &mcp.ToolAnnotations{ReadOnlyHint: true, OpenWorldHint: new(false)},
	}, h.mcpList)
	mcp.AddTool(protocol, &mcp.Tool{
		Name:        updateLinkTool,
		Description: "Change a short link's destination, redirect settings, or both.",
		Annotations: &mcp.ToolAnnotations{DestructiveHint: new(true), OpenWorldHint: new(false)},
	}, h.mcpUpdate)
	mcp.AddTool(protocol, &mcp.Tool{
		Name:        deleteLinkTool,
		Description: "Delete a short link by code. Its public URL stops working.",
		Annotations: &mcp.ToolAnnotations{DestructiveHint: new(true), OpenWorldHint: new(false)},
	}, h.mcpDelete)

	route, err := emseepee.NewRoute(mcpPath, func(*http.Request) *mcp.Server { return protocol },
		emseepee.WithAllowedOrigins(),
		emseepee.WithSDKOptions(mcp.StreamableHTTPOptions{
			JSONResponse: true, MaxRequestBodyBytes: maxRequestBytes,
		}),
	)
	if err != nil {
		return serbewr.RouteConfig{}, ctxerrors.Wrap(err, "create MCP transport")
	}

	return route, nil
}

func (h handler) mcpCreate(
	ctx context.Context, _ *mcp.CallToolRequest, input mcpCreateInput,
) (*mcp.CallToolResult, api.Link, error) {
	link, err := h.links.Create(ctx, api.CreateLink{
		Code: input.Code, TargetURL: input.TargetURL, Redirect: (*api.Redirect)(input.Redirect),
	})

	return nil, link, mcpToolError(ctx, createLinkTool, err)
}

func (h handler) mcpGet(
	ctx context.Context, _ *mcp.CallToolRequest, input mcpCodeInput,
) (*mcp.CallToolResult, api.Link, error) {
	link, err := h.links.Get(ctx, input.Code)

	return nil, link, mcpToolError(ctx, getLinkTool, err)
}

func (h handler) mcpList(
	ctx context.Context, _ *mcp.CallToolRequest, input mcpListInput,
) (*mcp.CallToolResult, api.LinkPage, error) {
	limit := api.DefaultLimit
	if input.Limit != nil {
		limit = *input.Limit
	}

	if limit < 1 || limit > api.MaxLimit || input.Offset < 0 || input.Offset > api.MaxOffset {
		return nil, api.LinkPage{}, errInvalidLinkInput
	}

	page, err := h.links.List(ctx, limit, input.Offset)

	return nil, page, mcpToolError(ctx, listLinksTool, err)
}

func (h handler) mcpUpdate(
	ctx context.Context, _ *mcp.CallToolRequest, input mcpUpdateInput,
) (*mcp.CallToolResult, api.Link, error) {
	link, err := h.links.Patch(ctx, input.Code, api.PatchLink{
		TargetURL: input.TargetURL, Redirect: (*api.Redirect)(input.Redirect),
	})

	return nil, link, mcpToolError(ctx, updateLinkTool, err)
}

func (h handler) mcpDelete(
	ctx context.Context, _ *mcp.CallToolRequest, input mcpCodeInput,
) (*mcp.CallToolResult, mcpDeleteResult, error) {
	err := h.links.Delete(ctx, input.Code)

	return nil, mcpDeleteResult{Code: input.Code, Deleted: err == nil},
		mcpToolError(ctx, deleteLinkTool, err)
}

func mcpToolError(ctx context.Context, tool string, err error) error {
	switch {
	case err == nil:
		return nil
	case errors.Is(err, commerr.ErrInvalidArgument):
		return errInvalidLinkInput
	case errors.Is(err, commerr.ErrNotFound):
		return errLinkNotFound
	case errors.Is(err, commerr.ErrConflict):
		return errLinkConflict
	default:
		ctxscope.GetLogger(ctx).Error(
			"MCP link operation failed", "tool", tool, "error_type", errorType(err),
		)

		return errLinkOperation
	}
}
