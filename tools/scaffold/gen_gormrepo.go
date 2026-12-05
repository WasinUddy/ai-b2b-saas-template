package scaffold

import "fmt"

func genGormRepo(opts Options) (string, error) {
	n := opts.Names
	recordType := n.CamelSingular + "Record"
	raw := fmt.Sprintf(`package gormrepo

import (
	"context"
	"errors"
	"fmt"
	"time"

	"gorm.io/gorm"

	"%[1]s/internal/model"
	"%[1]s/internal/repository"
)

type %[2]s struct {
	ID        string `+"`gorm:\"primaryKey;column:id\"`"+`
	Name      string `+"`gorm:\"column:name\"`"+`
	CreatedAt string `+"`gorm:\"column:created_at\"`"+`
	UpdatedAt string `+"`gorm:\"column:updated_at\"`"+`
}

func (%[2]s) TableName() string { return "%[3]s" }

type %[4]sRepo struct {
	db *gorm.DB
}

func New%[4]sRepo(db *gorm.DB) *%[4]sRepo {
	return &%[4]sRepo{db: db}
}

func (r *%[4]sRepo) Create(ctx context.Context, input model.Create%[4]sInput) (model.%[4]s, error) {
	now := time.Now().UTC()
	record := %[2]s{
		ID:        input.ID,
		Name:      input.Name,
		CreatedAt: now.Format(time.RFC3339Nano),
		UpdatedAt: now.Format(time.RFC3339Nano),
	}
	if err := dbFromContext(ctx, r.db).Create(&record).Error; err != nil {
		return model.%[4]s{}, fmt.Errorf("create %[5]s: %%w", err)
	}
	return to%[4]sModel(record)
}

func (r *%[4]sRepo) GetByID(ctx context.Context, id string) (model.%[4]s, error) {
	var record %[2]s
	err := dbFromContext(ctx, r.db).First(&record, "id = ?", id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return model.%[4]s{}, model.Err%[4]sNotFound
	}
	if err != nil {
		return model.%[4]s{}, fmt.Errorf("get %[5]s: %%w", err)
	}
	return to%[4]sModel(record)
}

func (r *%[4]sRepo) List(ctx context.Context, input model.List%[6]sInput) (model.%[4]sPage, error) {
	limit := input.PageSize
	if limit <= 0 {
		limit = 20
	}

	query := dbFromContext(ctx, r.db).Model(&%[2]s{})
	if !input.AfterCreatedAt.IsZero() || input.AfterID != "" {
		afterAt := input.AfterCreatedAt.UTC().Format(time.RFC3339Nano)
		query = query.Where(
			"(created_at < ? OR (created_at = ? AND id < ?))",
			afterAt, afterAt, input.AfterID,
		)
	}

	var records []%[2]s
	if err := query.Order("created_at DESC, id DESC").Limit(limit + 1).Find(&records).Error; err != nil {
		return model.%[4]sPage{}, fmt.Errorf("list %[7]s: %%w", err)
	}

	page := model.%[4]sPage{Items: make([]model.%[4]s, 0, len(records))}
	for i, record := range records {
		if i >= limit {
			break
		}
		item, mapErr := to%[4]sModel(record)
		if mapErr != nil {
			return model.%[4]sPage{}, mapErr
		}
		page.Items = append(page.Items, item)
	}
	if len(records) > limit {
		last := records[limit-1]
		page.NextCursor = last.CreatedAt + "|" + last.ID
	}
	return page, nil
}

func (r *%[4]sRepo) Delete(ctx context.Context, id string) error {
	result := dbFromContext(ctx, r.db).Delete(&%[2]s{}, "id = ?", id)
	if result.Error != nil {
		return fmt.Errorf("delete %[5]s: %%w", result.Error)
	}
	if result.RowsAffected == 0 {
		return model.Err%[4]sNotFound
	}
	return nil
}

func to%[4]sModel(record %[2]s) (model.%[4]s, error) {
	createdAt, err := time.Parse(time.RFC3339Nano, record.CreatedAt)
	if err != nil {
		return model.%[4]s{}, fmt.Errorf("parse created_at: %%w", err)
	}
	updatedAt, err := time.Parse(time.RFC3339Nano, record.UpdatedAt)
	if err != nil {
		return model.%[4]s{}, fmt.Errorf("parse updated_at: %%w", err)
	}
	return model.%[4]s{
		ID:        record.ID,
		Name:      record.Name,
		CreatedAt: createdAt,
		UpdatedAt: updatedAt,
	}, nil
}

var _ repository.%[4]sRepository = (*%[4]sRepo)(nil)
`,
		opts.Module,
		recordType,
		n.PluralSnake,
		n.PascalSingular,
		n.SingularKebab,
		n.PascalPlural,
		n.PluralKebab,
	)
	return BuildGo(n.SingularSnake+".go", raw)
}
