package scaffold

import "fmt"

func genHandlerTest(opts Options) (string, error) {
	n := opts.Names
	routeBase := "/api/v1/" + n.PluralKebab
	raw := handlerTestStubSource(opts.Module, n) + handlerTestCasesSource(n, routeBase)
	return BuildGo(n.SingularSnake+"_test.go", raw)
}

func handlerTestStubSource(mod string, n Names) string {
	return fmt.Sprintf(`package handler

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gofiber/fiber/v2"

	"%[1]s/internal/model"
)

type stub%[2]sService struct {
	item       model.%[2]s
	page       model.%[2]sPage
	err        error
	lastListIn model.List%[3]sInput
}

func (s *stub%[2]sService) Create(_ context.Context, input model.Create%[2]sInput) (model.%[2]s, error) {
	if s.err != nil {
		return model.%[2]s{}, s.err
	}
	now := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	return model.%[2]s{ID: "id-1", Name: input.Name, CreatedAt: now, UpdatedAt: now}, nil
}

func (s *stub%[2]sService) GetByID(_ context.Context, _ string) (model.%[2]s, error) {
	if s.err != nil {
		return model.%[2]s{}, s.err
	}
	return s.item, nil
}

func (s *stub%[2]sService) List(_ context.Context, input model.List%[3]sInput) (model.%[2]sPage, error) {
	s.lastListIn = input
	if s.err != nil {
		return model.%[2]sPage{}, s.err
	}
	return s.page, nil
}

func (s *stub%[2]sService) Delete(_ context.Context, _ string) error {
	return s.err
}
`, mod, n.PascalSingular, n.PascalPlural)
}

func handlerTestCasesSource(n Names, routeBase string) string {
	return handlerTestHelpersSource(n, routeBase) + handlerTestSuitesSource(n, routeBase)
}

func handlerTestHelpersSource(n Names, routeBase string) string {
	return fmt.Sprintf(`
func new%[1]sTestApp(svc %[2]sService) *fiber.App {
	app := fiber.New(fiber.Config{
		DisableStartupMessage: true,
		ErrorHandler:          NewErrorHandler(discardLog()),
	})
	h := &%[1]sHandler{svc: svc}
	app.Post("%[3]s", h.Create)
	app.Get("%[3]s", h.List)
	app.Get("%[3]s/:%[4]s", h.Get)
	app.Delete("%[3]s/:%[4]s", h.Delete)
	return app
}

func do%[1]sReq(t *testing.T, app *fiber.App, method, target, body string) (int, []byte) {
	t.Helper()
	reader := bytes.NewBufferString(body)
	req := httptest.NewRequest(method, target, reader)
	if body != "" {
		req.Header.Set(fiber.HeaderContentType, fiber.MIMEApplicationJSON)
	}
	res, err := app.Test(req)
	if err != nil {
		t.Fatalf("%%s %%s error = %%v", method, target, err)
	}
	return res.StatusCode, readAll(t, res)
}
`, n.PascalSingular, n.CamelSingular, routeBase, n.ParamID)
}

func handlerTestSuitesSource(n Names, routeBase string) string {
	return handlerTestCreateGetSource(n, routeBase) + handlerTestListDeleteSource(n, routeBase)
}

func handlerTestCreateGetSource(n Names, routeBase string) string {
	return fmt.Sprintf(`
func Test%[1]sHandlerCreateAndGet(t *testing.T) {
	t.Parallel()

	if New%[1]sHandler(nil) == nil {
		t.Fatal("New%[1]sHandler(nil) returned nil")
	}

	now := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	app := new%[1]sTestApp(&stub%[1]sService{
		item: model.%[1]s{ID: "id-1", Name: "Alpha", CreatedAt: now, UpdatedAt: now},
	})

	if code, _ := do%[1]sReq(t, app, http.MethodPost, "%[2]s", `+"`{\"name\":\"Alpha\"}`"+`); code != http.StatusCreated {
		t.Fatalf("Create status = %%d, want 201", code)
	}
	if code, _ := do%[1]sReq(t, app, http.MethodPost, "%[2]s", `+"`{}`"+`); code != http.StatusBadRequest {
		t.Fatalf("Create invalid status = %%d, want 400", code)
	}
	if code, _ := do%[1]sReq(t, app, http.MethodGet, "%[2]s/id-1", ""); code != http.StatusOK {
		t.Fatalf("Get status = %%d, want 200", code)
	}

	notFoundApp := new%[1]sTestApp(&stub%[1]sService{err: model.Err%[1]sNotFound})
	if code, _ := do%[1]sReq(t, notFoundApp, http.MethodGet, "%[2]s/missing", ""); code != http.StatusNotFound {
		t.Fatalf("Get missing status = %%d, want 404", code)
	}
}
`, n.PascalSingular, routeBase)
}

func handlerTestListDeleteSource(n Names, routeBase string) string {
	return fmt.Sprintf(`
func Test%[1]sHandlerListAndDelete(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	svc := &stub%[1]sService{
		page: model.%[1]sPage{
			Items:      []model.%[1]s{{ID: "id-1", Name: "Alpha", CreatedAt: now, UpdatedAt: now}},
			NextCursor: now.Format(time.RFC3339Nano) + "|id-1",
		},
	}
	app := new%[1]sTestApp(svc)

	code, raw := do%[1]sReq(t, app, http.MethodGet, "%[3]s?pageSize=10", "")
	if code != http.StatusOK {
		t.Fatalf("List status = %%d, want 200", code)
	}
	var payload List%[2]sResponse
	if err := json.Unmarshal(raw, &payload); err != nil || payload.NextPageToken == "" {
		t.Fatalf("decode List = (%%+v, %%v)", payload, err)
	}

	if c2, _ := do%[1]sReq(t, app, http.MethodGet, "%[3]s?pageToken="+payload.NextPageToken, ""); c2 != http.StatusOK || svc.lastListIn.AfterID != "id-1" {
		t.Fatalf("List(page2) status=%%d afterID=%%q", c2, svc.lastListIn.AfterID)
	}
	if c3, _ := do%[1]sReq(t, app, http.MethodGet, "%[3]s?pageToken="+encodePageToken("bad-ts", "id-1"), ""); c3 != http.StatusBadRequest {
		t.Fatalf("List(badToken) status = %%d, want 400", c3)
	}
	if c4, _ := do%[1]sReq(t, app, http.MethodGet, "%[3]s?pageSize=101", ""); c4 != http.StatusBadRequest {
		t.Fatalf("List(badPageSize) status = %%d, want 400", c4)
	}
	if c5, _ := do%[1]sReq(t, app, http.MethodDelete, "%[3]s/id-1", ""); c5 != http.StatusNoContent {
		t.Fatalf("Delete status = %%d, want 204", c5)
	}

	errApp := new%[1]sTestApp(&stub%[1]sService{err: errors.New("boom")})
	if c6, _ := do%[1]sReq(t, errApp, http.MethodDelete, "%[3]s/id-1", ""); c6 != http.StatusInternalServerError {
		t.Fatalf("Delete(err) status = %%d, want 500", c6)
	}
}
`, n.PascalSingular, n.PascalPlural, routeBase)
}
