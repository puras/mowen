package app

import (
	"context"
	"errors"
	"time"

	"mowen/internal/assert"
	"mowen/internal/httpclient"
	"mowen/internal/model"
)

// HTTP service: sends the requests.
type HTTP struct{ App *App }

// Send runs a request and returns its response, with the result of its
// assertions and the variables nothing defines.
func (h HTTP) Send(ctx context.Context, req model.Request) (model.SendResult, error) {
	cfg := h.App.store.LoadConfig()
	opts := httpclient.DefaultOptions()
	opts.IgnoreSSL = req.IgnoreSSL
	opts.Proxy = cfg.Proxy
	opts.SetVar = h.App.SetRuntimeVariable
	if cfg.Timeout > 0 {
		opts.Timeout = time.Duration(cfg.Timeout) * time.Second
	}
	scope := h.App.scope(h.App.currentEnv())
	result, err := httpclient.Send(ctx, req, scope, opts)
	if err != nil {
		return model.SendResult{Response: result.Response}, errors.New("请求发不出去：" + err.Error())
	}
	h.App.store.AppendHistory(model.HistoryItem{
		Time:    time.Now().UTC().Format(time.RFC3339),
		Method:  req.Method,
		URL:     req.URL,
		Name:    req.Name,
		Status:  result.Response.Status,
		OK:      result.Response.Error == "" && result.Response.Status < 400,
		DurMS:   result.Response.DurationMS,
		Request: req,
	})
	return model.SendResult{
		Response:   result.Response,
		Assertions: assert.Evaluate(req, result.Response),
		Missing:    result.Missing,
	}, nil
}

// Missing lists the variables the request uses but no environment defines.
func (h HTTP) Missing(req model.Request) []string {
	scope := h.App.scope(h.App.currentEnv())
	text := req.URL
	for _, p := range req.Params {
		text += " " + p.Key + " " + p.Value
	}
	for _, h := range req.Headers {
		text += " " + h.Key + " " + h.Value
	}
	text += " " + req.Body.Content
	return scope.Undefined(text)
}

// History service: the requests sent before.
type History struct{ App *App }

// List returns the history, newest first.
func (h History) List() []model.HistoryItem { return h.App.store.History() }

// Clear empties the history.
func (h History) Clear() error { return h.App.store.ClearHistory() }

// At returns one entry of the history.
func (h History) At(index int) (model.HistoryItem, error) {
	items := h.App.store.History()
	if index < 0 || index >= len(items) {
		return model.HistoryItem{}, errIndex
	}
	return items[index], nil
}

var errIndex = errorString("历史记录里没有这一条")

type errorString string

func (e errorString) Error() string { return string(e) }
