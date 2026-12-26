package app

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"gopkg.in/yaml.v3"

	"mowen/internal/model"
)

// ImportExport service: brings requests in, takes them out.
type ImportExport struct{ App *App }

// ImportCurl turns a curl command into a request.
func (ie ImportExport) ImportCurl(curl string) (model.Request, error) {
	req := model.Request{Method: "GET", Body: model.Body{Type: model.BodyNone}, Auth: model.Auth{Type: model.AuthNone}}
	fields, err := splitCurl(curl)
	if err != nil {
		return req, err
	}
	var data, rawData string
	methodSet := false
	for i := 0; i < len(fields); i++ {
		f := fields[i]
		if i == 0 && (f == "curl" || f == "curlie") {
			continue
		}
		next := func() string {
			if i+1 < len(fields) {
				i++
				return fields[i]
			}
			return ""
		}
		switch {
		case f == "-X" || f == "--request":
			req.Method = strings.ToUpper(next())
			methodSet = true
		case strings.HasPrefix(f, "-X") && len(f) > 2:
			req.Method = strings.ToUpper(strings.TrimPrefix(f, "-X"))
			methodSet = true
		case f == "-H" || f == "--header":
			key, value, ok := strings.Cut(next(), ":")
			if ok {
				req.Headers = append(req.Headers, model.KeyValue{Key: strings.TrimSpace(key), Value: strings.TrimSpace(value), Enabled: true})
			}
		case f == "-d" || f == "--data" || f == "--data-raw" || f == "--data-binary":
			data = next()
		case f == "--data-urlencode":
			data = next()
		case f == "-u" || f == "--user":
			user, pass, _ := strings.Cut(next(), ":")
			req.Auth.Type = model.AuthBasic
			req.Auth.Username = user
			req.Auth.Password = pass
		case f == "-b" || f == "--cookie":
			req.Headers = append(req.Headers, model.KeyValue{Key: "Cookie", Value: next(), Enabled: true})
		case f == "--url":
			req.URL = next()
		case strings.HasPrefix(f, "-"):
			// an option with a value we do not use, skip its value
			if len(f) > 1 && !strings.HasPrefix(f, "--") && len(f) == 2 {
				next()
			}
		default:
			if req.URL == "" {
				req.URL = f
			}
		}
	}
	rawData = data
	if rawData != "" {
		contentType := "application/json"
		for _, h := range req.Headers {
			if strings.EqualFold(h.Key, "Content-Type") {
				contentType = h.Value
			}
		}
		if strings.Contains(contentType, "json") {
			req.Body.Type = model.BodyJSON
		} else if strings.Contains(contentType, "x-www-form-urlencoded") {
			req.Body.Type = model.BodyURLEncoded
			values := map[string]string{}
			for _, pair := range strings.Split(rawData, "&") {
				k, v, _ := strings.Cut(pair, "=")
				values[k] = v
			}
			for k, v := range values {
				req.Body.Form = append(req.Body.Form, model.KeyValue{Key: k, Value: v, Enabled: true})
			}
			req.Body.Content = ""
		} else {
			req.Body.Type = model.BodyRaw
		}
		if req.Body.Type == model.BodyJSON {
			var pretty any
			if err := json.Unmarshal([]byte(rawData), &pretty); err == nil {
				if out, err := json.MarshalIndent(pretty, "", "  "); err == nil {
					req.Body.Content = string(out)
				}
			} else {
				req.Body.Content = rawData
			}
		} else if req.Body.Type == model.BodyRaw {
			req.Body.Content = rawData
		}
	}
	if req.URL == "" {
		return req, fmt.Errorf("curl 命令里没有 URL")
	}
	// 带了数据却没有写 -X 时，curl 自己会发 POST。
	if !methodSet && rawData != "" {
		req.Method = "POST"
	}
	if req.Method == "" {
		req.Method = "GET"
	}
	req.Name = guessName(req.URL)
	return req, nil
}

func guessName(rawURL string) string {
	u := strings.TrimSuffix(rawURL, "/")
	if idx := strings.LastIndex(u, "/"); idx >= 0 && idx+1 < len(u) {
		return u[idx+1:]
	}
	return u
}

func splitCurl(curl string) ([]string, error) {
	var out []string
	var cur strings.Builder
	inQuote := rune(0)
	escaped := false
	started := false
	for _, r := range curl {
		switch {
		case escaped:
			cur.WriteRune(r)
			escaped = false
		case r == '\\' && inQuote == '\'':
			escaped = true
		case inQuote != 0:
			if r == inQuote {
				inQuote = 0
			} else {
				cur.WriteRune(r)
			}
		case r == '\'' || r == '"':
			inQuote = r
			started = true
		case r == ' ' || r == '\t' || r == '\n':
			if cur.Len() > 0 || started {
				out = append(out, cur.String())
				cur.Reset()
				started = false
			}
		default:
			cur.WriteRune(r)
		}
	}
	if cur.Len() > 0 || started {
		out = append(out, cur.String())
	}
	return out, nil
}

// ImportHAR turns a HAR file into requests.
func (ie ImportExport) ImportHAR(text string) ([]model.Request, error) {
	var har struct {
		Log struct {
			Entries []struct {
				Request struct {
					Method      string `json:"method"`
					URL         string `json:"url"`
					Headers     []struct {
						Name  string `json:"name"`
						Value string `json:"value"`
					} `json:"headers"`
					QueryString []struct {
						Name  string `json:"name"`
						Value string `json:"value"`
					} `json:"queryString"`
					PostData struct {
						MimeType string `json:"mimeType"`
						Text     string `json:"text"`
					} `json:"postData"`
				} `json:"request"`
			} `json:"entries"`
		} `json:"log"`
	}
	if err := json.Unmarshal([]byte(text), &har); err != nil {
		return nil, fmt.Errorf("读不了 HAR 文件：%w", err)
	}
	var out []model.Request
	for _, e := range har.Log.Entries {
		req := model.Request{
			Method: e.Request.Method,
			URL:    e.Request.URL,
			Body:   model.Body{Type: model.BodyNone},
			Auth:   model.Auth{Type: model.AuthNone},
			Name:   guessName(e.Request.URL),
		}
		for _, h := range e.Request.Headers {
			req.Headers = append(req.Headers, model.KeyValue{Key: h.Name, Value: h.Value, Enabled: true})
		}
		for _, q := range e.Request.QueryString {
			req.Params = append(req.Params, model.KeyValue{Key: q.Name, Value: q.Value, Enabled: true})
		}
		if e.Request.PostData.Text != "" {
			if strings.Contains(e.Request.PostData.MimeType, "json") {
				req.Body.Type = model.BodyJSON
			} else {
				req.Body.Type = model.BodyRaw
			}
			req.Body.Content = e.Request.PostData.Text
		}
		out = append(out, req)
	}
	return out, nil
}

// ImportOpenAPI turns an OpenAPI 3 document into requests.
func (ie ImportExport) ImportOpenAPI(text string) ([]model.Request, error) {
	var doc map[string]any
	if err := json.Unmarshal([]byte(text), &doc); err != nil {
		if err := yaml.Unmarshal([]byte(text), &doc); err != nil {
			return nil, fmt.Errorf("读不了 OpenAPI 文档：%w", err)
		}
	}
	servers, _ := doc["servers"].([]any)
	base := ""
	if len(servers) > 0 {
		if s, ok := servers[0].(map[string]any); ok {
			base, _ = s["url"].(string)
		}
	}
	paths, _ := doc["paths"].(map[string]any)
	// The paths of a map have no order: sort them, so the same document
	// always gives the same requests in the same order.
	names := make([]string, 0, len(paths))
	for path := range paths {
		names = append(names, path)
	}
	sort.Strings(names)
	var out []model.Request
	for _, path := range names {
		item := paths[path]
		operations, ok := item.(map[string]any)
		if !ok {
			continue
		}
		methods := make([]string, 0, len(operations))
		for method := range operations {
			switch method {
			case "get", "post", "put", "patch", "delete", "head", "options":
				methods = append(methods, method)
			}
		}
		sort.Strings(methods)
		for _, method := range methods {
			op := operations[method]
			opMap, ok := op.(map[string]any)
			if !ok {
				continue
			}
			req := model.Request{
				Method: strings.ToUpper(method),
				URL:    base + path,
				Body:   model.Body{Type: model.BodyNone},
				Auth:   model.Auth{Type: model.AuthNone},
				Name:   fmt.Sprintf("%s %s", strings.ToUpper(method), path),
			}
			if summary, ok := opMap["summary"].(string); ok && summary != "" {
				req.Name = summary
			}
			if params, ok := opMap["parameters"].([]any); ok {
				for _, p := range params {
					pm, ok := p.(map[string]any)
					if !ok {
						continue
					}
					name, _ := pm["name"].(string)
					in, _ := pm["in"].(string)
					row := model.KeyValue{Key: name, Value: example(pm), Enabled: true}
					if in == "query" {
						req.Params = append(req.Params, row)
					} else if in == "header" {
						req.Headers = append(req.Headers, row)
					}
				}
			}
			if body, ok := opMap["requestBody"].(map[string]any); ok {
				if content, ok := body["content"].(map[string]any); ok {
					for ct, media := range content {
						mm, ok := media.(map[string]any)
						if !ok {
							continue
						}
						req.Body.Type = model.BodyRaw
						if strings.Contains(ct, "json") {
							req.Body.Type = model.BodyJSON
						}
						if exampleValue, ok := mm["example"]; ok {
							if data, err := json.MarshalIndent(exampleValue, "", "  "); err == nil {
								req.Body.Content = string(data)
							}
						}
						break
					}
				}
			}
			out = append(out, req)
		}
	}
	return out, nil
}

func example(spec map[string]any) string {
	if v, ok := spec["example"]; ok {
		if s, ok := v.(string); ok {
			return s
		}
		if data, err := json.Marshal(v); err == nil {
			return string(data)
		}
	}
	if schema, ok := spec["schema"].(map[string]any); ok {
		if v, ok := schema["example"]; ok {
			if s, ok := v.(string); ok {
				return s
			}
		}
		if def, ok := schema["default"]; ok {
			if s, ok := def.(string); ok {
				return s
			}
		}
	}
	return ""
}

// ExportCollection returns the JSON of a whole collection.
func (ie ImportExport) ExportCollection(collection string) (string, error) {
	tree, err := ie.App.store.Tree(collection)
	if err != nil {
		return "", err
	}
	var requests []model.Request
	var walk func(nodes []model.TreeNode)
	walk = func(nodes []model.TreeNode) {
		for _, n := range nodes {
			if n.Type == model.NodeRequest {
				if req, err := ie.App.store.LoadRequest(collection, n.Path); err == nil {
					req = stripSecrets(req)
					requests = append(requests, req)
				}
				continue
			}
			walk(n.Children)
		}
	}
	walk(tree)
	data, err := json.MarshalIndent(map[string]any{
		"name":       collection,
		"exportedAt": nowISO(),
		"requests":   requests,
	}, "", "  ")
	if err != nil {
		return "", err
	}
	return string(data), nil
}

// stripSecrets removes the credentials of a request, so an export never
// carries a secret into another machine.
func stripSecrets(req model.Request) model.Request {
	out := req
	if out.Auth.Password != "" {
		out.Auth.Password = ""
	}
	if out.Auth.Token != "" {
		out.Auth.Token = ""
	}
	if out.Auth.Type == model.AuthAPIKey && out.Auth.Value != "" {
		out.Auth.Value = ""
	}
	for i := range out.Headers {
		if aiIsSensitive(out.Headers[i].Key) {
			out.Headers[i].Value = ""
		}
	}
	return out
}

// ExportOpenAPI returns an OpenAPI 3 document of a collection.
func (ie ImportExport) ExportOpenAPI(collection string) (string, error) {
	tree, err := ie.App.store.Tree(collection)
	if err != nil {
		return "", err
	}
	paths := map[string]any{}
	var walk func(nodes []model.TreeNode)
	walk = func(nodes []model.TreeNode) {
		for _, n := range nodes {
			if n.Type == model.NodeRequest {
				req, err := ie.App.store.LoadRequest(collection, n.Path)
				if err != nil {
					continue
				}
				path := pathOf(req.URL)
				item, _ := paths[path].(map[string]any)
				if item == nil {
					item = map[string]any{}
					paths[path] = item
				}
				operation := map[string]any{
					"summary":   req.Name,
					"responses": map[string]any{"200": map[string]any{"description": "the response"}},
				}
				if len(req.Params) > 0 {
					var params []any
					for _, p := range req.Params {
						params = append(params, map[string]any{
							"name": p.Key, "in": "query", "required": p.Enabled,
							"schema": map[string]any{"type": "string"},
						})
					}
					operation["parameters"] = params
				}
				if req.Body.Type == model.BodyJSON && req.Body.Content != "" {
					operation["requestBody"] = map[string]any{
						"content": map[string]any{
							"application/json": map[string]any{"schema": map[string]any{"type": "object"}},
						},
					}
				}
				item[strings.ToLower(req.Method)] = operation
				continue
			}
			walk(n.Children)
		}
	}
	walk(tree)
	doc := map[string]any{
		"openapi": "3.0.3",
		"info":    map[string]any{"title": collection, "version": "1.0.0"},
		"paths":   paths,
	}
	data, err := json.MarshalIndent(doc, "", "  ")
	if err != nil {
		return "", err
	}
	return string(data), nil
}

// ExportMarkdown returns a Markdown document of a collection.
func (ie ImportExport) ExportMarkdown(collection string) (string, error) {
	tree, err := ie.App.store.Tree(collection)
	if err != nil {
		return "", err
	}
	var b strings.Builder
	fmt.Fprintf(&b, "# %s\n\n", collection)
	var walk func(nodes []model.TreeNode, depth int)
	walk = func(nodes []model.TreeNode, depth int) {
		for _, n := range nodes {
			if n.Type == model.NodeRequest {
				req, err := ie.App.store.LoadRequest(collection, n.Path)
				if err != nil {
					continue
				}
				fmt.Fprintf(&b, "%s### %s %s\n\n", strings.Repeat("#", depth+2), req.Method, req.Name)
				fmt.Fprintf(&b, "- URL: `%s`\n", req.URL)
				if len(req.Params) > 0 {
					b.WriteString("\n| parameter | value |\n| --- | --- |\n")
					for _, p := range req.Params {
						fmt.Fprintf(&b, "| %s | %s |\n", p.Key, p.Value)
					}
					b.WriteString("\n")
				}
				if len(req.Assertions) > 0 {
					b.WriteString("| assertion | expected |\n| --- | --- |\n")
					for _, a := range req.Assertions {
						fmt.Fprintf(&b, "| %s | %s %s |\n", a.Type, a.Value, a.Path)
					}
					b.WriteString("\n")
				}
				continue
			}
			walk(n.Children, depth+1)
		}
	}
	walk(tree, 0)
	return b.String(), nil
}

// WriteDoc writes a document into the docs folder of the workspace.
func (ie ImportExport) WriteDoc(name, content string) (string, error) {
	dir := ie.App.store.DocsDir()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	safe := regexp.MustCompile(`[^a-zA-Z0-9._-]+`).ReplaceAllString(name, "-")
	if !strings.HasSuffix(safe, ".md") {
		safe += ".md"
	}
	path := filepath.Join(dir, safe)
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		return "", err
	}
	return path, nil
}

// ReadDoc reads a document of the workspace.
func (ie ImportExport) ReadDoc(name string) (string, error) {
	data, err := os.ReadFile(filepath.Join(ie.App.store.DocsDir(), name))
	return string(data), err
}

// ListDocs lists the documents of the workspace.
func (ie ImportExport) ListDocs() []string {
	entries, err := os.ReadDir(ie.App.store.DocsDir())
	if err != nil {
		return nil
	}
	var out []string
	for _, e := range entries {
		if !e.IsDir() {
			out = append(out, e.Name())
		}
	}
	return out
}

func pathOf(rawURL string) string {
	s := rawURL
	if i := strings.Index(s, "://"); i >= 0 {
		s = s[i+3:]
		if j := strings.Index(s, "/"); j >= 0 {
			s = s[j:]
		} else {
			s = "/"
		}
	}
	if i := strings.Index(s, "?"); i >= 0 {
		s = s[:i]
	}
	if s == "" {
		return "/"
	}
	return s
}
