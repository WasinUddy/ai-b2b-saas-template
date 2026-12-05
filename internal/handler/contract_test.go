package handler

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"path/filepath"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"testing"

	"github.com/getkin/kin-openapi/openapi3"
	"github.com/getkin/kin-openapi/openapi3filter"
	"github.com/getkin/kin-openapi/routers"
	"github.com/getkin/kin-openapi/routers/legacy"
	"github.com/gofiber/fiber/v2"

	"github.com/wasinuddy/ai-b2b-saas-template/internal/model"
)

type fakeHealth struct {
	err error
}

func (f fakeHealth) Ready(context.Context) (model.HealthStatus, error) {
	if f.err != nil {
		return model.HealthStatus{}, f.err
	}
	return model.HealthStatus{Status: "ok"}, nil
}

type contractCase struct {
	name   string
	ready  error
	method string
	target string
	body   string
	status int
}

type specOperation struct {
	id        string
	method    string
	path      string
	operation *openapi3.Operation
	pathItem  *openapi3.PathItem
}

type fuzzBody struct {
	name string
	body string
}

func TestRoutesMatchSpec(t *testing.T) {
	t.Parallel()

	doc := loadSpec(t)
	app := newContractApp(fakeHealth{})
	seen := map[string]bool{}
	for _, route := range app.GetRoutes(true) {
		if route.Method == http.MethodHead || route.Path == "" {
			continue
		}
		key := route.Method + " " + route.Path
		seen[key] = true
		item := doc.Paths.Value(route.Path)
		if item == nil || item.GetOperation(route.Method) == nil {
			t.Errorf("route %s is not in the OpenAPI spec", key)
		}
	}
	for path, item := range doc.Paths.Map() {
		for method := range item.Operations() {
			key := method + " " + path
			if !seen[key] {
				t.Errorf("spec operation %s is not registered", key)
			}
		}
	}
}

func TestContractResponses(t *testing.T) {
	t.Parallel()

	doc := loadSpec(t)
	router := mustRouter(t, doc)
	for _, tc := range contractCases() {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			app := newContractApp(fakeHealth{err: tc.ready})
			assertContract(t, router, app, tc.httpRequest(), tc.status)
		})
	}
}

func TestEverySpecOperationHasContractCoverage(t *testing.T) {
	t.Parallel()

	doc := loadSpec(t)
	router := mustRouter(t, doc)
	covered := coveredOperationIDs(t, router, contractCases())
	for _, op := range uncoveredOperations(specOperations(doc), covered) {
		t.Errorf("spec operation %s (%s %s) has no contract case", op.id, op.method, op.path)
	}
}

func TestMalformedJSONBodies(t *testing.T) {
	t.Parallel()

	doc := loadSpec(t)
	ops := jsonWriteOperations(doc)
	if len(ops) == 0 {
		return
	}
	fuzzMalformedJSON(t, mustRouter(t, doc), ops, func() *fiber.App {
		return newContractApp(fakeHealth{})
	})
}

func TestWriteOperationFuzzRejectsMalformedJSON(t *testing.T) {
	t.Parallel()

	doc := widgetSpec()
	router := mustRouter(t, doc)
	ops := jsonWriteOperations(doc)
	if len(ops) != 1 || ops[0].id != "createWidget" {
		t.Fatalf("json write operations = %+v, want createWidget", ops)
	}
	assertContract(t, router, newWidgetApp(), widgetHTTPRequest(`{"name":"widget"}`), http.StatusOK)
	fuzzMalformedJSON(t, router, ops, newWidgetApp)
}

func TestUncoveredOperationIsReported(t *testing.T) {
	t.Parallel()

	doc := healthFixtureSpec()
	router := mustRouter(t, doc)
	covered := coveredOperationIDs(t, router, []contractCase{{
		name:   "live",
		method: http.MethodGet,
		target: "/healthz",
		status: http.StatusOK,
	}})
	missing := uncoveredOperations(specOperations(doc), covered)
	if len(missing) != 1 || missing[0].id != "getReady" {
		t.Fatalf("uncovered = %+v, want getReady", missing)
	}
}

func TestConcretePathFillsParameters(t *testing.T) {
	t.Parallel()

	op := specOperation{
		method: http.MethodPost,
		path:   "/widgets/{widgetId}",
		operation: &openapi3.Operation{
			Parameters: openapi3.Parameters{
				&openapi3.ParameterRef{Value: &openapi3.Parameter{
					Name:   "widgetId",
					In:     openapi3.ParameterInPath,
					Schema: &openapi3.SchemaRef{Value: openapi3.NewUUIDSchema()},
				}},
			},
		},
	}
	const want = "/widgets/00000000-0000-4000-8000-000000000001"
	if got := concretePath(op); got != want {
		t.Fatalf("concretePath() = %q, want %q", got, want)
	}
}

func TestUnknownRoute(t *testing.T) {
	t.Parallel()

	app := newContractApp(fakeHealth{})
	res, err := app.Test(httptest.NewRequest(http.MethodGet, "/missing", nil))
	if err != nil {
		t.Fatalf("Test() error = %v", err)
	}
	body := readAll(t, res)
	if res.StatusCode != http.StatusNotFound {
		t.Fatalf("status = %d, want 404, body %s", res.StatusCode, body)
	}
	var payload ErrorResponse
	if decodeErr := json.Unmarshal(body, &payload); decodeErr != nil {
		t.Fatalf("decode: %v", decodeErr)
	}
	if payload.Error.Code != "NOT_FOUND" || payload.Error.Message != "not found" {
		t.Fatalf("body = %#v", payload.Error)
	}
}

func contractCases() []contractCase {
	return []contractCase{
		{name: "live", method: http.MethodGet, target: "/healthz", status: http.StatusOK},
		{name: "ready", method: http.MethodGet, target: "/readyz", status: http.StatusOK},
		{
			name:   "not ready",
			ready:  errors.New("database down"),
			method: http.MethodGet,
			target: "/readyz",
			status: http.StatusServiceUnavailable,
		},
	}
}

func (tc contractCase) httpRequest() *http.Request {
	var body io.Reader
	if tc.body != "" {
		body = bytes.NewReader([]byte(tc.body))
	}
	req := httptest.NewRequest(tc.method, tc.target, body)
	if tc.body != "" {
		req.Header.Set(fiber.HeaderContentType, fiber.MIMEApplicationJSON)
	}
	return req
}

func assertContract(t *testing.T, router routers.Router, app *fiber.App, req *http.Request, want int) {
	t.Helper()
	route, params := mustFindRoute(t, router, req)
	if err := validateRequest(t, req, route, params); err != nil {
		t.Fatalf("request does not match the spec: %v", err)
	}
	res := perform(t, app, req)
	if res.status != want {
		t.Fatalf("%s %s status = %d, want %d, body %s", req.Method, req.URL.Path, res.status, want, res.body)
	}
	validateResponse(t, req, route, params, res)
}

func fuzzMalformedJSON(t *testing.T, router routers.Router, ops []specOperation, newApp func() *fiber.App) {
	t.Helper()
	for _, op := range ops {
		for _, sample := range malformedJSONBodies() {
			t.Run(op.id+"/"+sample.name, func(t *testing.T) {
				t.Parallel()
				assertMalformedRejected(t, router, newApp(), op, sample.body)
			})
		}
	}
}

func assertMalformedRejected(t *testing.T, router routers.Router, app *fiber.App, op specOperation, raw string) {
	t.Helper()
	req := fuzzRequest(op, raw)
	route, params := mustFindRoute(t, router, req)
	assertRequestBodyRejected(t, req, route, params)
	res := perform(t, app, req)
	if res.status != http.StatusBadRequest {
		t.Fatalf("%s %s malformed JSON status = %d, want 400, body %s", op.method, op.path, res.status, res.body)
	}
	validateResponse(t, req, route, params, res)
	assertErrorCode(t, res.body, "INVALID_ARGUMENT")
}

func malformedJSONBodies() []fuzzBody {
	return []fuzzBody{
		{name: "truncated-object", body: `{"broken":`},
		{name: "not-json", body: "not-json"},
		{name: "unclosed-string", body: `"unterminated`},
		{name: "trailing-comma", body: `{"ok":true,}`},
	}
}

func fuzzRequest(op specOperation, raw string) *http.Request {
	req := httptest.NewRequest(op.method, concretePath(op), bytes.NewReader([]byte(raw)))
	applyRequiredParameters(req, op)
	req.Header.Set(fiber.HeaderContentType, fiber.MIMEApplicationJSON)
	return req
}

func coveredOperationIDs(t *testing.T, router routers.Router, cases []contractCase) map[string]struct{} {
	t.Helper()
	covered := make(map[string]struct{}, len(cases))
	for _, tc := range cases {
		route, _ := mustFindRoute(t, router, tc.httpRequest())
		covered[operationKey(route.Method, route.Path, route.Operation)] = struct{}{}
	}
	return covered
}

func uncoveredOperations(ops []specOperation, covered map[string]struct{}) []specOperation {
	var missing []specOperation
	for _, op := range ops {
		if _, ok := covered[op.id]; !ok {
			missing = append(missing, op)
		}
	}
	return missing
}

func specOperations(doc *openapi3.T) []specOperation {
	if doc == nil || doc.Paths == nil {
		return nil
	}
	ops := make([]specOperation, 0)
	for path, item := range doc.Paths.Map() {
		if item == nil {
			continue
		}
		for method, operation := range item.Operations() {
			ops = append(ops, specOperation{
				id:        operationKey(method, path, operation),
				method:    method,
				path:      path,
				operation: operation,
				pathItem:  item,
			})
		}
	}
	sort.Slice(ops, func(i, j int) bool {
		if ops[i].path != ops[j].path {
			return ops[i].path < ops[j].path
		}
		return ops[i].method < ops[j].method
	})
	return ops
}

func jsonWriteOperations(doc *openapi3.T) []specOperation {
	var writes []specOperation
	for _, op := range specOperations(doc) {
		if isJSONWrite(op) {
			writes = append(writes, op)
		}
	}
	return writes
}

func isJSONWrite(op specOperation) bool {
	if !isWriteMethod(op.method) || op.operation == nil || op.operation.RequestBody == nil {
		return false
	}
	body := op.operation.RequestBody.Value
	if body == nil {
		return false
	}
	return body.Content.Get(fiber.MIMEApplicationJSON) != nil
}

func isWriteMethod(method string) bool {
	switch method {
	case http.MethodPost, http.MethodPut, http.MethodPatch:
		return true
	default:
		return false
	}
}

func operationKey(method, path string, op *openapi3.Operation) string {
	if op != nil && op.OperationID != "" {
		return op.OperationID
	}
	return method + " " + path
}

func concretePath(op specOperation) string {
	path := op.path
	var b strings.Builder
	for {
		start := strings.IndexByte(path, '{')
		if start < 0 {
			b.WriteString(path)
			return b.String()
		}
		endRel := strings.IndexByte(path[start:], '}')
		if endRel < 0 {
			b.WriteString(path)
			return b.String()
		}
		end := start + endRel
		b.WriteString(path[:start])
		name := path[start+1 : end]
		b.WriteString(url.PathEscape(sampleForParam(findParam(op, openapi3.ParameterInPath, name))))
		path = path[end+1:]
	}
}

func findParam(op specOperation, in, name string) *openapi3.Parameter {
	if op.operation != nil {
		if param := namedParam(op.operation.Parameters, in, name); param != nil {
			return param
		}
	}
	if op.pathItem == nil {
		return nil
	}
	return namedParam(op.pathItem.Parameters, in, name)
}

func namedParam(params openapi3.Parameters, in, name string) *openapi3.Parameter {
	for _, ref := range params {
		if ref == nil || ref.Value == nil {
			continue
		}
		if ref.Value.In == in && ref.Value.Name == name {
			return ref.Value
		}
	}
	return nil
}

func applyRequiredParameters(req *http.Request, op specOperation) {
	query := req.URL.Query()
	if op.pathItem != nil {
		setRequiredParameters(req, query, op.pathItem.Parameters)
	}
	if op.operation != nil {
		setRequiredParameters(req, query, op.operation.Parameters)
	}
	req.URL.RawQuery = query.Encode()
}

func setRequiredParameters(req *http.Request, query url.Values, params openapi3.Parameters) {
	for _, ref := range params {
		param := parameterValue(ref)
		if param == nil || !param.Required || param.In == openapi3.ParameterInPath {
			continue
		}
		value := sampleForParam(param)
		switch param.In {
		case openapi3.ParameterInQuery:
			query.Set(param.Name, value)
		case openapi3.ParameterInHeader:
			req.Header.Set(param.Name, value)
		}
	}
}

func parameterValue(ref *openapi3.ParameterRef) *openapi3.Parameter {
	if ref == nil {
		return nil
	}
	return ref.Value
}

func sampleForParam(param *openapi3.Parameter) string {
	if param == nil || param.Schema == nil {
		return "sample"
	}
	return sampleForSchema(param.Schema.Value)
}

func sampleForSchema(schema *openapi3.Schema) string {
	if schema == nil {
		return "sample"
	}
	if text, ok := schemaText(schema.Example); ok {
		return text
	}
	if text, ok := schemaText(schema.Default); ok {
		return text
	}
	if len(schema.Enum) > 0 {
		return fmt.Sprint(schema.Enum[0])
	}
	if text, ok := sampleForFormat(schema.Format); ok {
		return text
	}
	if schema.Type.Is(openapi3.TypeInteger) || schema.Type.Is(openapi3.TypeNumber) {
		return sampleNumber(schema)
	}
	if schema.Type.Is(openapi3.TypeBoolean) {
		return "true"
	}
	if schema.MinLength > 1 {
		return strings.Repeat("a", int(schema.MinLength))
	}
	return "sample"
}

func schemaText(value any) (string, bool) {
	text, ok := value.(string)
	return text, ok && text != ""
}

func sampleForFormat(format string) (string, bool) {
	switch format {
	case "uuid":
		return "00000000-0000-4000-8000-000000000001", true
	case "date":
		return "2026-12-01", true
	case "date-time":
		return "2026-12-01T00:00:00Z", true
	case "email":
		return "user@example.com", true
	default:
		return "", false
	}
}

func sampleNumber(schema *openapi3.Schema) string {
	value := 1.0
	if schema.Min != nil && *schema.Min > value {
		value = *schema.Min
	}
	if schema.Max != nil && value > *schema.Max {
		value = *schema.Max
	}
	if schema.Type.Is(openapi3.TypeInteger) {
		return strconv.FormatInt(int64(value), 10)
	}
	return strconv.FormatFloat(value, 'f', -1, 64)
}

func mustRouter(t *testing.T, doc *openapi3.T) routers.Router {
	t.Helper()
	router, err := legacy.NewRouter(doc)
	if err != nil {
		t.Fatalf("openapi router: %v", err)
	}
	return router
}

func mustFindRoute(t *testing.T, router routers.Router, req *http.Request) (*routers.Route, map[string]string) {
	t.Helper()
	route, params, err := router.FindRoute(req)
	if err != nil {
		t.Fatalf("FindRoute(%s %s): %v", req.Method, req.URL.Path, err)
	}
	return route, params
}

func validateRequest(t *testing.T, req *http.Request, route *routers.Route, params map[string]string) error {
	t.Helper()
	return openapi3filter.ValidateRequest(context.Background(), requestInput(independentRequest(t, req), route, params))
}

func assertRequestBodyRejected(t *testing.T, req *http.Request, route *routers.Route, params map[string]string) {
	t.Helper()
	err := validateRequest(t, req, route, params)
	var reqErr *openapi3filter.RequestError
	if !errors.As(err, &reqErr) || reqErr.RequestBody == nil {
		t.Fatalf("malformed JSON was not rejected as a request body: %v", err)
	}
}

func validateResponse(t *testing.T, req *http.Request, route *routers.Route, params map[string]string, res httpResult) {
	t.Helper()
	if res.header.Get(fiber.HeaderContentType) == "" && len(res.body) > 0 {
		res.header.Set(fiber.HeaderContentType, fiber.MIMEApplicationJSON)
	}
	err := openapi3filter.ValidateResponse(context.Background(), &openapi3filter.ResponseValidationInput{
		RequestValidationInput: requestInput(independentRequest(t, req), route, params),
		Options:                validationOptions(),
		Status:                 res.status,
		Header:                 res.header,
		Body:                   io.NopCloser(bytes.NewReader(res.body)),
	})
	if err != nil {
		t.Fatalf("response does not match the spec: %v\nbody: %s", err, res.body)
	}
}

func requestInput(req *http.Request, route *routers.Route, params map[string]string) *openapi3filter.RequestValidationInput {
	return &openapi3filter.RequestValidationInput{
		Request:    req,
		PathParams: params,
		Route:      route,
		Options:    validationOptions(),
	}
}

func validationOptions() *openapi3filter.Options {
	return &openapi3filter.Options{IncludeResponseStatus: true}
}

type httpResult struct {
	status int
	header http.Header
	body   []byte
}

func perform(t *testing.T, app *fiber.App, req *http.Request) httpResult {
	t.Helper()
	res, err := app.Test(req)
	if err != nil {
		t.Fatalf("Test() error = %v", err)
	}
	return httpResult{status: res.StatusCode, header: res.Header, body: readAll(t, res)}
}

func assertErrorCode(t *testing.T, body []byte, want string) {
	t.Helper()
	var payload ErrorResponse
	if err := json.Unmarshal(body, &payload); err != nil {
		t.Fatalf("decode error response: %v\nbody: %s", err, body)
	}
	if payload.Error.Code != want {
		t.Fatalf("error code = %q, want %q\nbody: %s", payload.Error.Code, want, body)
	}
}

func independentRequest(t *testing.T, req *http.Request) *http.Request {
	t.Helper()
	clone := req.Clone(context.Background())
	if req.Body == nil || req.Body == http.NoBody {
		clone.Body = http.NoBody
		return clone
	}
	data, err := io.ReadAll(req.Body)
	if err != nil {
		t.Fatalf("read request body: %v", err)
	}
	restore := func() (io.ReadCloser, error) {
		return io.NopCloser(bytes.NewReader(data)), nil
	}
	req.Body = io.NopCloser(bytes.NewReader(data))
	req.GetBody = restore
	req.ContentLength = int64(len(data))
	clone.Body = io.NopCloser(bytes.NewReader(data))
	clone.GetBody = restore
	clone.ContentLength = int64(len(data))
	return clone
}

func newContractApp(health fakeHealth) *fiber.App {
	app := fiber.New(fiber.Config{
		DisableStartupMessage: true,
		ErrorHandler:          NewErrorHandler(discardLog()),
	})
	Register(app, Dependencies{
		Health: &HealthHandler{health: health},
		Log:    discardLog(),
	})
	return app
}

func loadSpec(t *testing.T) *openapi3.T {
	t.Helper()
	loader := openapi3.NewLoader()
	doc, err := loader.LoadFromFile(openAPIPath(t))
	if err != nil {
		t.Fatalf("load api/openapi.yaml: %v", err)
	}
	doc.Servers = nil
	if !strings.HasPrefix(doc.OpenAPI, "3.") {
		t.Fatalf("api/openapi.yaml openapi = %q, want 3.x", doc.OpenAPI)
	}
	if validateErr := doc.Validate(context.Background()); validateErr != nil {
		t.Fatalf("api/openapi.yaml: %v", validateErr)
	}
	return doc
}

func openAPIPath(t *testing.T) string {
	t.Helper()
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("runtime.Caller failed")
	}
	return filepath.Join(filepath.Dir(file), "..", "..", "api", "openapi.yaml")
}

type widgetRequest struct {
	Name string `json:"name" validate:"required"`
}

func newWidgetApp() *fiber.App {
	app := fiber.New(fiber.Config{
		DisableStartupMessage: true,
		ErrorHandler:          NewErrorHandler(discardLog()),
	})
	app.Post("/widgets", func(c *fiber.Ctx) error {
		raw := bytes.Clone(c.Body())
		var req widgetRequest
		if err := bindJSON(c, &req); err != nil {
			if len(bytes.TrimSpace(raw)) == 0 || json.Valid(raw) {
				return newAPIError(http.StatusInternalServerError, "expected malformed JSON", nil)
			}
			return err
		}
		return respond(c, fiber.StatusOK, req)
	})
	return app
}

func TestIndependentRequestPreservesBody(t *testing.T) {
	t.Parallel()

	req := widgetHTTPRequest(`{"broken":`)
	clone := independentRequest(t, req)
	if got := readBody(t, req); string(got) != `{"broken":` {
		t.Fatalf("original body = %q", got)
	}
	if got := readBody(t, clone); string(got) != `{"broken":` {
		t.Fatalf("clone body = %q", got)
	}
}

func readBody(t *testing.T, req *http.Request) []byte {
	t.Helper()
	data, err := io.ReadAll(req.Body)
	if err != nil {
		t.Fatalf("read body: %v", err)
	}
	return data
}

func widgetHTTPRequest(body string) *http.Request {
	req := httptest.NewRequest(http.MethodPost, "/widgets", bytes.NewReader([]byte(body)))
	req.Header.Set(fiber.HeaderContentType, fiber.MIMEApplicationJSON)
	return req
}

func widgetSpec() *openapi3.T {
	body := openapi3.NewObjectSchema().
		WithProperty("name", openapi3.NewStringSchema()).
		WithRequired([]string{"name"})
	return &openapi3.T{
		OpenAPI: "3.0.3",
		Info:    &openapi3.Info{Title: "widget fixture", Version: "1.0.0"},
		Paths: openapi3.NewPaths(openapi3.WithPath("/widgets", &openapi3.PathItem{
			Post: &openapi3.Operation{
				OperationID: "createWidget",
				RequestBody: &openapi3.RequestBodyRef{
					Value: openapi3.NewRequestBody().WithRequired(true).WithJSONSchema(body),
				},
				Responses: openapi3.NewResponses(
					openapi3.WithName("200", openapi3.NewResponse().WithDescription("OK").WithJSONSchema(body)),
					openapi3.WithName("400", openapi3.NewResponse().WithDescription("Bad Request").WithJSONSchema(errorEnvelopeSchema())),
				),
			},
		})),
	}
}

func healthFixtureSpec() *openapi3.T {
	return &openapi3.T{
		OpenAPI: "3.0.3",
		Info:    &openapi3.Info{Title: "health fixture", Version: "1.0.0"},
		Paths: openapi3.NewPaths(
			openapi3.WithPath("/healthz", &openapi3.PathItem{
				Get: &openapi3.Operation{OperationID: "getHealth", Responses: emptyOK()},
			}),
			openapi3.WithPath("/readyz", &openapi3.PathItem{
				Get: &openapi3.Operation{OperationID: "getReady", Responses: emptyOK()},
			}),
		),
	}
}

func emptyOK() *openapi3.Responses {
	return openapi3.NewResponses(openapi3.WithName("200", openapi3.NewResponse().WithDescription("OK")))
}

func errorEnvelopeSchema() *openapi3.Schema {
	body := openapi3.NewObjectSchema().
		WithProperty("code", openapi3.NewStringSchema()).
		WithProperty("message", openapi3.NewStringSchema()).
		WithProperty("requestId", openapi3.NewStringSchema()).
		WithRequired([]string{"code", "message"})
	return openapi3.NewObjectSchema().
		WithProperty("error", body).
		WithRequired([]string{"error"})
}
