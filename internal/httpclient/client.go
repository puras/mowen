// Package httpclient sends requests and captures everything the response
// panel shows: status, headers, raw body and timings.
package httpclient

import (
	"bytes"
	"context"
	"crypto/tls"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"

	"mowen/internal/model"
	"mowen/internal/script"
	"mowen/internal/vars"
)

// Options are the transport settings of a request.
type Options struct {
	Timeout         time.Duration
	FollowRedirects bool
	IgnoreSSL       bool
	Proxy           string
	// SetVar keeps a runtime variable for the requests that follow.
	SetVar func(name, value string)
}

// DefaultOptions are used when a request leaves its own settings empty.
func DefaultOptions() Options {
	return Options{Timeout: 30 * time.Second, FollowRedirects: true}
}

// Result is what a sent request returns.
type Result struct {
	Response model.Response
	Missing  []string
}

// ErrUndefined says that the request uses variables that nothing
// defines: the address cannot be built without them.
type ErrUndefined struct {
	// Names are the variables that are not defined.
	Names []string
}

// Error says which variables are not defined.
func (e *ErrUndefined) Error() string {
	return "变量 " + strings.Join(e.Names, "、") + " 没有定义"
}

const maxBody = 20 << 20

// Send runs the request and returns its response.
func Send(ctx context.Context, req model.Request, scope vars.Scope, opts Options) (Result, error) {
	if scope.Runtime == nil {
		scope.Runtime = map[string]string{}
	}
	if req.FollowRedirects != nil {
		opts.FollowRedirects = *req.FollowRedirects
	}
	if req.IgnoreSSL {
		opts.IgnoreSSL = true
	}
	if err := script.Run(req.PreScript, req, nil, scope, opts.SetVar); err != nil {
		return Result{Response: model.Response{Error: "前置脚本出错：" + err.Error()}}, nil
	}
	var missing []string
	collect := func(text string) string {
		out, miss := scope.Resolve(text)
		if len(miss) > 0 {
			missing = append(missing, miss...)
		}
		return out
	}

	method := strings.ToUpper(strings.TrimSpace(req.Method))
	if method == "" {
		method = http.MethodGet
	}
	target := collect(strings.TrimSpace(req.URL))
	if target == "" {
		return Result{}, errors.New("请求没有 URL")
	}

	u, err := url.Parse(target)
	if err != nil {
		return Result{}, fmt.Errorf("URL 不合法：%w", err)
	}
	if u.Scheme == "" {
		// The address has no scheme: it is not whole because a
		// variable in it is not defined. Say which one, instead of
		// a mistake about the scheme.
		if names := vars.Names(target); len(names) > 0 {
			return Result{Missing: missing}, &ErrUndefined{Names: names}
		}
		return Result{Missing: missing}, errors.New("URL 不完整：前面要有 http:// 或 https://")
	}
	query := u.Query()
	for _, p := range req.Params {
		if !p.Enabled || p.Key == "" {
			continue
		}
		query.Set(collect(p.Key), collect(p.Value))
	}
	u.RawQuery = query.Encode()

	var body io.Reader
	sentBody := ""
	contentType := ""
	switch req.Body.Type {
	case model.BodyJSON:
		sentBody = collect(req.Body.Content)
		body = strings.NewReader(sentBody)
		contentType = "application/json"
	case model.BodyRaw:
		sentBody = collect(req.Body.Content)
		body = strings.NewReader(sentBody)
	case model.BodyForm:
		var buf bytes.Buffer
		writer := multipart.NewWriter(&buf)
		for _, f := range req.Body.Form {
			if !f.Enabled || f.Key == "" {
				continue
			}
			key := collect(f.Key)
			value := collect(f.Value)
			if strings.HasPrefix(value, "@") {
				path := strings.TrimPrefix(value, "@")
				data, err := os.ReadFile(path)
				if err != nil {
					return Result{}, fmt.Errorf("读不了 %s：%w", path, err)
				}
				part, err := writer.CreateFormFile(key, filepath.Base(path))
				if err != nil {
					return Result{}, err
				}
				if _, err := part.Write(data); err != nil {
					return Result{}, err
				}
				continue
			}
			if err := writer.WriteField(key, value); err != nil {
				return Result{}, err
			}
		}
		if err := writer.Close(); err != nil {
			return Result{}, err
		}
		sentBody = fmt.Sprintf("<multipart/form-data, %d bytes>", buf.Len())
		body = &buf
		contentType = writer.FormDataContentType()
	case model.BodyURLEncoded:
		form := url.Values{}
		for _, f := range req.Body.Form {
			if !f.Enabled || f.Key == "" {
				continue
			}
			form.Set(collect(f.Key), collect(f.Value))
		}
		sentBody = form.Encode()
		body = strings.NewReader(sentBody)
		contentType = "application/x-www-form-urlencoded"
	case model.BodyBinary:
		if req.Body.BinaryPath == "" {
			return Result{}, errors.New("没有选二进制文件")
		}
		data, err := os.ReadFile(req.Body.BinaryPath)
		if err != nil {
			return Result{}, fmt.Errorf("读不了 %s：%w", req.Body.BinaryPath, err)
		}
		sentBody = fmt.Sprintf("<binary %s, %d bytes>", req.Body.BinaryPath, len(data))
		body = bytes.NewReader(data)
		contentType = "application/octet-stream"
	case model.BodyGraphQL:
		gql := collect(req.Body.GraphQL)
		vars := collect(req.Body.Variables)
		payload := map[string]any{"query": gql}
		if strings.TrimSpace(vars) != "" {
			// The variables are JSON when they can be parsed, and a plain
			// string otherwise.
			var parsed any
			if err := json.Unmarshal([]byte(vars), &parsed); err == nil {
				payload["variables"] = parsed
			} else {
				payload["variables"] = vars
			}
		}
		sentBody = gql
		body = strings.NewReader(string(mustJSON(payload)))
		contentType = "application/json"
	}

	httpReq, err := http.NewRequestWithContext(ctx, method, u.String(), body)
	if err != nil {
		return Result{}, err
	}
	for _, h := range req.Headers {
		if !h.Enabled || h.Key == "" {
			continue
		}
		httpReq.Header.Set(collect(h.Key), collect(h.Value))
	}
	if contentType != "" && httpReq.Header.Get("Content-Type") == "" {
		httpReq.Header.Set("Content-Type", contentType)
	}

	switch req.Auth.Type {
	case model.AuthBasic:
		httpReq.SetBasicAuth(collect(req.Auth.Username), collect(req.Auth.Password))
	case model.AuthBearer:
		httpReq.Header.Set("Authorization", "Bearer "+collect(req.Auth.Token))
	case model.AuthAPIKey:
		key, value := collect(req.Auth.Key), collect(req.Auth.Value)
		switch req.Auth.In {
		case "query":
			q := httpReq.URL.Query()
			q.Set(key, value)
			httpReq.URL.RawQuery = q.Encode()
		default:
			httpReq.Header.Set(key, value)
		}
	}

	timeout := opts.Timeout
	if req.TimeoutMS > 0 {
		timeout = time.Duration(req.TimeoutMS) * time.Millisecond
	}
	if timeout <= 0 {
		timeout = 30 * time.Second
	}

	transport := &http.Transport{
		TLSClientConfig: &tls.Config{InsecureSkipVerify: opts.IgnoreSSL},
	}
	if opts.Proxy != "" {
		if proxyURL, err := url.Parse(opts.Proxy); err == nil {
			transport.Proxy = http.ProxyURL(proxyURL)
		}
	}
	client := &http.Client{Transport: transport, Timeout: timeout}
	if !opts.FollowRedirects {
		client.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	}

	start := time.Now()
	resp, err := client.Do(httpReq)
	if err != nil {
		dur := time.Since(start)
		return Result{Response: model.Response{
			Status: 0, DurationMS: dur.Milliseconds(), Time: time.Now().UTC().Format(time.RFC3339),
			Error: err.Error(), SentBody: sentBody,
		}, Missing: missing}, nil
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(io.LimitReader(resp.Body, maxBody))
	dur := time.Since(start)
	out := model.Response{
		Status:     resp.StatusCode,
		StatusText: http.StatusText(resp.StatusCode),
		Headers:    resp.Header,
		Size:       len(data),
		DurationMS: dur.Milliseconds(),
		Time:       time.Now().UTC().Format(time.RFC3339),
		RemoteAddr: remoteAddr(resp),
		SentBody:   sentBody,
		FinalURL:   resp.Request.URL.String(),
	}
	if err != nil {
		out.Error = err.Error()
	}
	contentTypeHeader := resp.Header.Get("Content-Type")
	if isTextual(contentTypeHeader) || looksTextual(data) {
		out.Body = string(data)
	} else {
		out.BodyBase64 = base64.StdEncoding.EncodeToString(data)
		out.Body = fmt.Sprintf("<binary %d bytes>", len(data))
	}
	if err := script.Run(req.PostScript, req, &out, scope, opts.SetVar); err != nil {
		out.ScriptError = err.Error()
	}
	if int64(len(data)) == maxBody {
		out.Truncated = true
	}
	return Result{Response: out, Missing: missing}, nil
}

func remoteAddr(resp *http.Response) string {
	if resp.Request == nil {
		return ""
	}
	return resp.Request.RemoteAddr
}

func isTextual(contentType string) bool {
	ct := strings.ToLower(contentType)
	return strings.Contains(ct, "json") || strings.Contains(ct, "text") ||
		strings.Contains(ct, "xml") || strings.Contains(ct, "html") ||
		strings.Contains(ct, "javascript") || ct == ""
}

func looksTextual(data []byte) bool {
	limit := len(data)
	if limit > 512 {
		limit = 512
	}
	for _, b := range data[:limit] {
		if b == 0 {
			return false
		}
	}
	return true
}

func mustJSON(v any) []byte {
	data, err := json.Marshal(v)
	if err != nil {
		return []byte("{}")
	}
	return data
}
