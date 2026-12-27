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
		// A variable that is not defined is told apart from the
		// other mistakes: the user has to know which one, and
		// where it would come from.
		var undef *httpclient.ErrUndefined
		if errors.As(err, &undef) {
			return model.SendResult{Response: result.Response}, errors.New(h.App.undefinedMessage(undef.Names))
		}
		return model.SendResult{Response: result.Response}, errors.New("请求发不出去：" + err.Error())
	}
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
