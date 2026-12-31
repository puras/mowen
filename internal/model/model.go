// Package model holds the data shapes MoWen stores on disk and sends over the
// bridge to the frontend.
package model

// KeyValue is a row of a query, header or form table.
type KeyValue struct {
	Key         string `json:"key"`
	Value       string `json:"value"`
	Enabled     bool   `json:"enabled"`
	Description string `json:"description,omitempty"`
}

// DefaultHeaders are the headers a new request starts with: what nearly
// every JSON API expects, there to be changed or turned off. The
// Content-Type is not among them: it says what the body of the request
// is, and the body is not chosen yet. It is sent along when the body
// has one.
func DefaultHeaders() []KeyValue {
	return []KeyValue{
		{Key: "Accept", Value: "application/json", Enabled: true},
	}
}

// Body kinds.
const (
	BodyNone       = "none"
	BodyJSON       = "json"
	BodyForm       = "form"
	BodyURLEncoded = "urlencoded"
	BodyRaw        = "raw"
	BodyBinary     = "binary"
	BodyGraphQL    = "graphql"
)

// Body is the request body.
type Body struct {
	Type       string     `json:"type"`
	Content    string     `json:"content,omitempty"`
	Form       []KeyValue `json:"form,omitempty"`
	GraphQL    string     `json:"graphql,omitempty"`
	Variables  string     `json:"variables,omitempty"`
	BinaryPath string     `json:"binaryPath,omitempty"`
	BinaryName string     `json:"binaryName,omitempty"`
}

// Auth kinds.
const (
	AuthNone   = "none"
	AuthBasic  = "basic"
	AuthBearer = "bearer"
	AuthAPIKey = "apikey"
)

// Auth holds the credentials of a request.
type Auth struct {
	Type     string `json:"type"`
	Username string `json:"username,omitempty"`
	Password string `json:"password,omitempty"`
	Token    string `json:"token,omitempty"`
	Key      string `json:"key,omitempty"`
	Value    string `json:"value,omitempty"`
	In       string `json:"in,omitempty"` // header or query, for API keys
}

// Assertion kinds.
const (
	AssertStatus   = "status"
	AssertTime     = "time"
	AssertJSONPath = "jsonpath"
	AssertContains = "contains"
	AssertRegex    = "regex"
	AssertHeader   = "header"
	AssertScript   = "script"
)

// Assertion is one check on a response.
type Assertion struct {
	Type     string `json:"type"`
	Operator string `json:"operator,omitempty"`
	Path     string `json:"path,omitempty"`
	Value    string `json:"value,omitempty"`
	Script   string `json:"script,omitempty"`
	Name     string `json:"name,omitempty"`
	Enabled  bool   `json:"enabled"`
}

// Request is one saved request.
type Request struct {
	ID              string      `json:"id"`
	Name            string      `json:"name"`
	Method          string      `json:"method"`
	URL             string      `json:"url"`
	Params          []KeyValue  `json:"params,omitempty"`
	Headers         []KeyValue  `json:"headers,omitempty"`
	Body            Body        `json:"body"`
	Auth            Auth        `json:"auth"`
	Assertions      []Assertion `json:"assertions,omitempty"`
	PreScript       string      `json:"preScript,omitempty"`
	PostScript      string      `json:"postScript,omitempty"`
	Docs            string      `json:"docs,omitempty"`
	TimeoutMS       int         `json:"timeoutMs,omitempty"`
	FollowRedirects *bool       `json:"followRedirects,omitempty"`
	IgnoreSSL       bool        `json:"ignoreSSL"`
	CreatedAt       string      `json:"createdAt,omitempty"`
	UpdatedAt       string      `json:"updatedAt,omitempty"`
}

// Tree node kinds.
const (
	NodeCollection = "collection"
	NodeFolder     = "folder"
	NodeRequest    = "request"
)

// TreeNode is a node of the collection tree. A node knows the
// collection it is in, so that the collections can be the roots of one
// tree and every node still knows where it belongs.
type TreeNode struct {
	Name       string     `json:"name"`
	Type       string     `json:"type"`
	Path       string     `json:"path"`
	Collection string     `json:"collection,omitempty"`
	Method     string     `json:"method,omitempty"`
	Children   []TreeNode `json:"children,omitempty"`
}

// Environment is a set of variables and secrets.
type Environment struct {
	Name      string            `json:"name"`
	Variables map[string]string `json:"variables,omitempty"`
	UpdatedAt string            `json:"updatedAt,omitempty"`
}

// Config is the workspace wide configuration.
type Config struct {
	AI      AICfg  `json:"ai"`
	Theme   string `json:"theme,omitempty"`
	Redact  bool   `json:"redact"`
	Proxy   string `json:"proxy,omitempty"`
	Timeout int    `json:"timeout,omitempty"`
	// Env is the environment in use: the app comes back with it, so
	// the variables of the requests are the same ones as before.
	Env   string            `json:"env,omitempty"`
	Extra map[string]string `json:"extra,omitempty"`
}

// AICfg configures the AI provider.
type AICfg struct {
	Enabled  bool   `json:"enabled"`
	Provider string `json:"provider"` // openai, anthropic, ollama
	BaseURL  string `json:"baseUrl"`
	Model    string `json:"model"`
	APIKey   string `json:"apiKey,omitempty"`
	Redact   bool   `json:"redact"`
}

// Response is the result of one request.
type Response struct {
	Status      int                 `json:"status"`
	StatusText  string              `json:"statusText"`
	Headers     map[string][]string `json:"headers"`
	Body        string              `json:"body"`
	BodyBase64  string              `json:"bodyBase64,omitempty"`
	Size        int                 `json:"size"`
	DurationMS  int64               `json:"durationMs"`
	Time        string              `json:"time"`
	RemoteAddr  string              `json:"remoteAddr,omitempty"`
	Error       string              `json:"error,omitempty"`
	SentBody    string              `json:"sentBody,omitempty"`
	FinalURL    string              `json:"finalUrl,omitempty"`
	Truncated   bool                `json:"truncated,omitempty"`
	ScriptError string              `json:"scriptError,omitempty"`
}

// SendResult is what one sent request gives back: the response, what its
// assertions said about it, and the variables nothing defines.
type SendResult struct {
	Response   Response          `json:"response"`
	Assertions []AssertionResult `json:"assertions,omitempty"`
	Missing    []string          `json:"missing,omitempty"`
}

// AssertionResult is the outcome of one assertion.
type AssertionResult struct {
	Name     string `json:"name"`
	Type     string `json:"type"`
	Passed   bool   `json:"passed"`
	Detail   string `json:"detail"`
	Expected string `json:"expected,omitempty"`
	Actual   string `json:"actual,omitempty"`
}

// RunResult is the outcome of one request in a run.
type RunResult struct {
	Name       string            `json:"name"`
	Path       string            `json:"path"`
	Method     string            `json:"method"`
	URL        string            `json:"url"`
	Status     int               `json:"status"`
	DurationMS int64             `json:"durationMs"`
	OK         bool              `json:"ok"`
	Error      string            `json:"error,omitempty"`
	Assertions []AssertionResult `json:"assertions,omitempty"`
}

// RunReport is the outcome of a whole run.
type RunReport struct {
	StartedAt  string      `json:"startedAt"`
	DurationMS int64       `json:"durationMs"`
	Total      int         `json:"total"`
	Passed     int         `json:"passed"`
	Failed     int         `json:"failed"`
	Results    []RunResult `json:"results"`
}
