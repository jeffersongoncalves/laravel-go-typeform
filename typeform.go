// Package typeform is a Typeform API client for Laravel for Go: forms, responses, webhooks,
// themes, images and workspaces.
package typeform

import (
	"cmp"
	"context"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	laravel "go.laravel.com"
	"go.laravel.com/httpclient"
)

// Config is the client config, read from TYPEFORM_* env vars.
type Config struct {
	// APIKey (TYPEFORM_API_KEY) is a personal access token.
	APIKey string
	// BaseURL (TYPEFORM_BASE_URL), default https://api.typeform.com
	// (https://api.eu.typeform.com for EU data residency).
	BaseURL string
}

// DefaultConfig is the config without env vars.
func DefaultConfig() Config { return Config{BaseURL: "https://api.typeform.com"} }

// APIError is a call Typeform refused: its description (or code), the HTTP status and the whole
// body.
type APIError struct {
	Status  int
	Message string
	Body    map[string]any
}

func (e *APIError) Error() string { return e.Message }

// Client is the package and the client.
type Client struct {
	configure []func(cfg *Config)
	config    Config
}

// New returns the package. configure runs after the env vars.
func New(configure ...func(cfg *Config)) *Client {
	c := &Client{configure: configure, config: DefaultConfig()}
	for _, f := range configure {
		f(&c.config)
	}
	return c
}

// WithConfig returns a client for cfg, without the package's env reading.
func WithConfig(cfg Config) *Client { return &Client{config: cfg} }

// Register reads TYPEFORM_* and installs the client.
func (c *Client) Register(app *laravel.Registrar) error {
	env := app.Env()
	cfg := DefaultConfig()
	cfg.APIKey = env.String("TYPEFORM_API_KEY", "")
	cfg.BaseURL = cmp.Or(env.String("TYPEFORM_BASE_URL", ""), cfg.BaseURL)
	for _, f := range c.configure {
		f(&cfg)
	}
	c.config = cfg
	app.Services(c)
	return nil
}

// From resolves the registered client.
func From(ctx context.Context) *Client { return laravel.ServicesOf[*Client](ctx) }

// Listing holds listing filters; zero ones are not sent.
type Listing struct {
	PageSize, Page int
	Search         string
	// WorkspaceID filters forms only.
	WorkspaceID string
}

func (l Listing) query() url.Values {
	q := url.Values{}
	if l.PageSize > 0 {
		q.Set("page_size", strconv.Itoa(l.PageSize))
	}
	if l.Page > 0 {
		q.Set("page", strconv.Itoa(l.Page))
	}
	if l.WorkspaceID != "" {
		q.Set("workspace_id", l.WorkspaceID)
	}
	if l.Search != "" {
		q.Set("search", l.Search)
	}
	return q
}

func (c *Client) send(ctx context.Context, method, path string, query url.Values, body any) (map[string]any, error) {
	req := httpclient.BaseURL(strings.TrimRight(c.config.BaseURL, "/")).Token(c.config.APIKey).AcceptJSON()
	if len(query) > 0 {
		req = req.Query(query)
	}
	if body != nil {
		req = req.JSON(body)
	}
	res, err := req.Send(ctx, method, path)
	if err != nil {
		return nil, err
	}
	data, _ := res.JSON[map[string]any]()
	if res.Failed() {
		description, _ := data["description"].(string)
		code, _ := data["code"].(string)
		message := cmp.Or(description, code, fmt.Sprintf("Typeform API error (HTTP %d).", res.Status))
		return nil, &APIError{Status: res.Status, Message: message, Body: data}
	}
	return data, nil
}

func (c *Client) Get(ctx context.Context, path string, query url.Values) (map[string]any, error) {
	return c.send(ctx, http.MethodGet, path, query, nil)
}

func (c *Client) Post(ctx context.Context, path string, body any) (map[string]any, error) {
	return c.send(ctx, http.MethodPost, path, nil, body)
}

func (c *Client) Put(ctx context.Context, path string, body any) (map[string]any, error) {
	return c.send(ctx, http.MethodPut, path, nil, body)
}

// Delete returns nil data for Typeform's 204 No Content.
func (c *Client) Delete(ctx context.Context, path string, query url.Values) (map[string]any, error) {
	return c.send(ctx, http.MethodDelete, path, query, nil)
}

// Forms

func (c *Client) Forms(ctx context.Context, l Listing) (map[string]any, error) {
	return c.Get(ctx, "/forms", l.query())
}

func (c *Client) Form(ctx context.Context, id string) (map[string]any, error) {
	return c.Get(ctx, "/forms/"+id, nil)
}

// CreateForm creates a form, in workspaceID when not empty.
func (c *Client) CreateForm(ctx context.Context, title, workspaceID string) (map[string]any, error) {
	body := map[string]any{"title": title}
	if workspaceID != "" {
		body["workspace"] = map[string]any{"href": "https://api.typeform.com/workspaces/" + workspaceID}
	}
	return c.Post(ctx, "/forms", body)
}

// UpdateForm replaces the whole form definition.
func (c *Client) UpdateForm(ctx context.Context, id string, attributes map[string]any) (map[string]any, error) {
	return c.Put(ctx, "/forms/"+id, attributes)
}

func (c *Client) DeleteForm(ctx context.Context, id string) (map[string]any, error) {
	return c.Delete(ctx, "/forms/"+id, nil)
}

// Responses

// Responses takes filters page_size, since, until, after, before, completed, query, ...
func (c *Client) Responses(ctx context.Context, formID string, filters url.Values) (map[string]any, error) {
	return c.Get(ctx, "/forms/"+formID+"/responses", filters)
}

func (c *Client) DeleteResponses(ctx context.Context, formID string, responseIDs ...string) (map[string]any, error) {
	return c.Delete(ctx, "/forms/"+formID+"/responses", url.Values{"included_response_ids": {strings.Join(responseIDs, ",")}})
}

// Webhooks

func (c *Client) Webhooks(ctx context.Context, formID string) (map[string]any, error) {
	return c.Get(ctx, "/forms/"+formID+"/webhooks", nil)
}

func (c *Client) Webhook(ctx context.Context, formID, tag string) (map[string]any, error) {
	return c.Get(ctx, "/forms/"+formID+"/webhooks/"+tag, nil)
}

// CreateWebhook creates or updates the webhook named tag.
func (c *Client) CreateWebhook(ctx context.Context, formID, tag, url string, enabled bool) (map[string]any, error) {
	return c.Put(ctx, "/forms/"+formID+"/webhooks/"+tag, map[string]any{"url": url, "enabled": enabled})
}

func (c *Client) DeleteWebhook(ctx context.Context, formID, tag string) (map[string]any, error) {
	return c.Delete(ctx, "/forms/"+formID+"/webhooks/"+tag, nil)
}

// Themes, images, workspaces

func (c *Client) Themes(ctx context.Context, l Listing) (map[string]any, error) {
	return c.Get(ctx, "/themes", l.query())
}

func (c *Client) Theme(ctx context.Context, id string) (map[string]any, error) {
	return c.Get(ctx, "/themes/"+id, nil)
}

// CreateTheme creates a theme, with font when not empty.
func (c *Client) CreateTheme(ctx context.Context, name, font string) (map[string]any, error) {
	body := map[string]any{"name": name}
	if font != "" {
		body["font"] = font
	}
	return c.Post(ctx, "/themes", body)
}

func (c *Client) DeleteTheme(ctx context.Context, id string) (map[string]any, error) {
	return c.Delete(ctx, "/themes/"+id, nil)
}

func (c *Client) Images(ctx context.Context) (map[string]any, error) {
	return c.Get(ctx, "/images", nil)
}

func (c *Client) Image(ctx context.Context, id string) (map[string]any, error) {
	return c.Get(ctx, "/images/"+id, nil)
}

func (c *Client) Workspaces(ctx context.Context, l Listing) (map[string]any, error) {
	return c.Get(ctx, "/workspaces", l.query())
}

func (c *Client) Workspace(ctx context.Context, id string) (map[string]any, error) {
	return c.Get(ctx, "/workspaces/"+id, nil)
}
