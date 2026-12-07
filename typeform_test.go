package typeform_test

import (
	"errors"
	"net/url"
	"reflect"
	"testing"

	laravel "go.laravel.com"
	"go.laravel.com/httpclienttest"
	"go.laravel.com/laraveltest"

	"github.com/jeffersongoncalves/laravel-go-typeform"
)

func client() *typeform.Client {
	cfg := typeform.DefaultConfig()
	cfg.APIKey = "tfp_key"
	return typeform.WithConfig(cfg)
}

func TestCallsTheAPI(t *testing.T) {
	app := laraveltest.New(t, laravel.Options{Packages: []laravel.Package{typeform.New()}})
	http := httpclienttest.New(app).Respond("*", httpclienttest.JSON(map[string]any{"items": []any{}}))
	ctx := app.Context()
	tf := client()

	must := func(_ map[string]any, err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	must(tf.Forms(ctx, typeform.Listing{PageSize: 10, Search: "NPS"}))
	must(tf.CreateForm(ctx, "Feedback", "ws1"))
	must(tf.Responses(ctx, "f1", url.Values{"since": {"2026-12-01T00:00:00Z"}, "completed": {"true"}}))
	must(tf.DeleteResponses(ctx, "f1", "r1", "r2"))
	must(tf.CreateWebhook(ctx, "f1", "crm", "https://acme.com/hook", true))

	sent := http.Sent()
	if sent[0].URL != "https://api.typeform.com/forms?page_size=10&search=NPS" || !sent[0].HasHeader("Authorization", "Bearer tfp_key") {
		t.Errorf("sent[0] = %s %v", sent[0].URL, sent[0].Header)
	}
	if body, _ := sent[1].JSON[map[string]any](); !reflect.DeepEqual(body, map[string]any{
		"title": "Feedback", "workspace": map[string]any{"href": "https://api.typeform.com/workspaces/ws1"}}) {
		t.Errorf("sent[1] = %v", body)
	}
	if sent[2].URL != "https://api.typeform.com/forms/f1/responses?completed=true&since=2026-12-01T00%3A00%3A00Z" {
		t.Errorf("sent[2] = %s", sent[2].URL)
	}
	if sent[3].Method != "DELETE" || sent[3].URL != "https://api.typeform.com/forms/f1/responses?included_response_ids=r1%2Cr2" {
		t.Errorf("sent[3] = %s %s", sent[3].Method, sent[3].URL)
	}
	if body, _ := sent[4].JSON[map[string]any](); sent[4].Method != "PUT" ||
		!reflect.DeepEqual(body, map[string]any{"url": "https://acme.com/hook", "enabled": true}) {
		t.Errorf("sent[4] = %s %v", sent[4].Method, body)
	}
}

func TestErrors(t *testing.T) {
	app := laraveltest.New(t, laravel.Options{})
	httpclienttest.New(app).Respond("*", httpclienttest.JSON(map[string]any{
		"code": "FORM_NOT_FOUND", "description": "Non existing form with uid x"}).WithStatus(404))

	_, err := client().Form(app.Context(), "x")
	var api *typeform.APIError
	if !errors.As(err, &api) || api.Status != 404 || api.Message != "Non existing form with uid x" {
		t.Errorf("err = %v", err)
	}
}
