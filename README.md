![Laravel Go Typeform](banners/laravel-go-typeform.png)

# Laravel Go Typeform

[![Release](https://img.shields.io/github/v/release/jeffersongoncalves/laravel-go-typeform?style=flat-square)](https://github.com/jeffersongoncalves/laravel-go-typeform/releases)
[![Tests](https://img.shields.io/github/actions/workflow/status/jeffersongoncalves/laravel-go-typeform/tests.yml?branch=main&label=tests&style=flat-square)](https://github.com/jeffersongoncalves/laravel-go-typeform/actions/workflows/tests.yml)
[![License](https://img.shields.io/github/license/jeffersongoncalves/laravel-go-typeform?style=flat-square)](LICENSE.md)

[Typeform](https://www.typeform.com/developers/) API client for [Laravel for Go](https://go.laravel.com): forms, responses, webhooks, themes, images and workspaces.

Go port of [jeffersongoncalves/laravel-typeform](https://github.com/jeffersongoncalves/laravel-typeform).

> Laravel for Go is in beta (0.x). This module follows it and may break with it until 1.0.

## Installation

```bash
go get github.com/jeffersongoncalves/laravel-go-typeform
```

```go
import typeform "github.com/jeffersongoncalves/laravel-go-typeform"

laravel.Options{
	Packages: []laravel.Package{typeform.New()},
}
```

| Env | Default | |
|---|---|---|
| `TYPEFORM_API_KEY` | | Personal access token |
| `TYPEFORM_BASE_URL` | `https://api.typeform.com` | `https://api.eu.typeform.com` for EU data residency |

## Usage

```go
tf := typeform.From(ctx)

forms, err := tf.Forms(ctx, typeform.Listing{PageSize: 10, Search: "NPS"})
tf.Form(ctx, "f1")
tf.CreateForm(ctx, "Feedback", "ws1") // "" = default workspace
tf.UpdateForm(ctx, "f1", definition)  // replaces the whole form
tf.DeleteForm(ctx, "f1")

tf.Responses(ctx, "f1", url.Values{"since": {"2026-12-01T00:00:00Z"}, "completed": {"true"}})
tf.DeleteResponses(ctx, "f1", "r1", "r2")

tf.Webhooks(ctx, "f1")
tf.CreateWebhook(ctx, "f1", "crm", "https://acme.com/hook", true) // creates or updates
tf.DeleteWebhook(ctx, "f1", "crm")

tf.Themes(ctx, typeform.Listing{})
tf.CreateTheme(ctx, "Brand", "Karla")
tf.Images(ctx)
tf.Workspaces(ctx, typeform.Listing{Page: 2})
```

Results are the decoded JSON (`map[string]any`; nil for `204 No Content`). Errors come back as `error`: `*APIError` with Typeform's description, status and body, or the HTTP error. `typeform.WithConfig(cfg)` builds a client without the env.

## Testing

```bash
go test ./...
```

## License

The MIT License (MIT). See [LICENSE](LICENSE.md).
