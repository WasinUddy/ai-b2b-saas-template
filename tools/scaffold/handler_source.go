package scaffold

import "fmt"

func buildHandlerSource(opts Options, routeBase string) (string, error) {
	n := opts.Names
	mod := opts.Module
	raw := fmt.Sprintf(`package handler

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"

	"%[1]s/internal/model"
	"%[1]s/internal/service"
)

type %[2]sResponse struct {
	ID        string    `+"`json:\"id\"`"+`
	Name      string    `+"`json:\"name\"`"+`
	CreatedAt time.Time `+"`json:\"createdAt\"`"+`
	UpdatedAt time.Time `+"`json:\"updatedAt\"`"+`
}

type List%[4]sResponse struct {
	Items         []%[2]sResponse `+"`json:\"items\"`"+`
	NextPageToken string          `+"`json:\"nextPageToken\"`"+`
}

type Create%[2]sRequest struct {
	Name string `+"`json:\"name\" validate:\"required\"`"+`
}

type %[2]sIDParams struct {
	ID string `+"`params:\"%[6]s\" validate:\"required\"`"+`
}

type List%[4]sParams struct {
	PageSize  int    `+"`query:\"pageSize\" validate:\"omitempty,min=1,max=100\"`"+`
	PageToken string `+"`query:\"pageToken\" validate:\"omitempty\"`"+`
}

type %[7]sService interface {
	Create(ctx context.Context, input model.Create%[2]sInput) (model.%[2]s, error)
	GetByID(ctx context.Context, id string) (model.%[2]s, error)
	List(ctx context.Context, input model.List%[4]sInput) (model.%[2]sPage, error)
	Delete(ctx context.Context, id string) error
}

type %[2]sHandler struct {
	svc %[7]sService
}

func New%[2]sHandler(svc *service.%[2]sService) *%[2]sHandler {
	return &%[2]sHandler{svc: svc}
}

//	@Summary		Create a %[3]s
//	@Description	Creates a %[3]s.
//	@Tags			%[5]s
//	@ID				create%[2]s
//	@Accept			json
//	@Produce		json
//	@Param			body	body		Create%[2]sRequest	true	"%[2]s payload"
//	@Success		201		{object}	%[2]sResponse
//	@Failure		400		{object}	ErrorResponse
//	@Router			%[8]s [post]
func (h *%[2]sHandler) Create(c *fiber.Ctx) error {
	var req Create%[2]sRequest
	if err := bindJSON(c, &req); err != nil {
		return err
	}
	created, err := h.svc.Create(c.UserContext(), model.Create%[2]sInput{Name: req.Name})
	if err != nil {
		return map%[2]sError(err)
	}
	return respond(c, fiber.StatusCreated, to%[2]sResponse(created))
}

//	@Summary		List %[5]s
//	@Description	Returns a cursor page of %[5]s.
//	@Tags			%[5]s
//	@ID				list%[4]s
//	@Produce		json
//	@Param			pageSize	query		int		false	"Page size"	minimum(1)	maximum(100)
//	@Param			pageToken	query		string	false	"Page token"
//	@Success		200			{object}	List%[4]sResponse
//	@Failure		400			{object}	ErrorResponse
//	@Router			%[8]s [get]
func (h *%[2]sHandler) List(c *fiber.Ctx) error {
	var params List%[4]sParams
	if err := bindQuery(c, &params); err != nil {
		return err
	}
	afterCreatedAt, afterID, err := decode%[2]sPageToken(params.PageToken)
	if err != nil {
		return err
	}
	page, err := h.svc.List(c.UserContext(), model.List%[4]sInput{
		PageSize:       clampPageSize(params.PageSize),
		AfterCreatedAt: afterCreatedAt,
		AfterID:        afterID,
	})
	if err != nil {
		return map%[2]sError(err)
	}
	return respond(c, fiber.StatusOK, toList%[4]sResponse(page))
}

//	@Summary		Get a %[3]s
//	@Description	Returns one %[3]s by id.
//	@Tags			%[5]s
//	@ID				get%[2]s
//	@Produce		json
//	@Param			%[6]s	path		string	true	"%[2]s id"
//	@Success		200		{object}	%[2]sResponse
//	@Failure		404		{object}	ErrorResponse
//	@Router			%[8]s/{%[6]s} [get]
func (h *%[2]sHandler) Get(c *fiber.Ctx) error {
	var params %[2]sIDParams
	if err := bindParams(c, &params); err != nil {
		return err
	}
	item, err := h.svc.GetByID(c.UserContext(), params.ID)
	if err != nil {
		return map%[2]sError(err)
	}
	return respond(c, fiber.StatusOK, to%[2]sResponse(item))
}

//	@Summary		Delete a %[3]s
//	@Description	Deletes one %[3]s by id.
//	@Tags			%[5]s
//	@ID				delete%[2]s
//	@Param			%[6]s	path	string	true	"%[2]s id"
//	@Success		204		"deleted"
//	@Failure		404		{object}	ErrorResponse
//	@Router			%[8]s/{%[6]s} [delete]
func (h *%[2]sHandler) Delete(c *fiber.Ctx) error {
	var params %[2]sIDParams
	if err := bindParams(c, &params); err != nil {
		return err
	}
	if err := h.svc.Delete(c.UserContext(), params.ID); err != nil {
		return map%[2]sError(err)
	}
	return noContent(c)
}

func to%[2]sResponse(item model.%[2]s) %[2]sResponse {
	return %[2]sResponse{
		ID:        item.ID,
		Name:      item.Name,
		CreatedAt: item.CreatedAt,
		UpdatedAt: item.UpdatedAt,
	}
}

func toList%[4]sResponse(page model.%[2]sPage) List%[4]sResponse {
	items := make([]%[2]sResponse, 0, len(page.Items))
	for _, item := range page.Items {
		items = append(items, to%[2]sResponse(item))
	}
	resp := List%[4]sResponse{Items: items}
	if page.NextCursor != "" {
		sortVal, id, ok := strings.Cut(page.NextCursor, "|")
		if ok {
			resp.NextPageToken = encodePageToken(sortVal, id)
		}
	}
	return resp
}

func decode%[2]sPageToken(token string) (time.Time, string, error) {
	sortVal, id, err := decodePageToken(token)
	if err != nil {
		return time.Time{}, "", err
	}
	if sortVal == "" {
		return time.Time{}, id, nil
	}
	createdAt, parseErr := time.Parse(time.RFC3339Nano, sortVal)
	if parseErr != nil {
		return time.Time{}, "", invalidArgument(parseErr)
	}
	return createdAt, id, nil
}

func map%[2]sError(err error) error {
	if errors.Is(err, model.Err%[2]sNotFound) {
		return newAPIError(http.StatusNotFound, "%[3]s not found", err)
	}
	return err
}
`,
		mod,
		n.PascalSingular, n.SingularKebab, n.PascalPlural, n.PluralKebab,
		n.ParamID, n.CamelSingular, routeBase,
	)
	return BuildGo(n.SingularSnake+".go", raw)
}
