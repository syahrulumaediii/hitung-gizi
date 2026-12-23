package repository

import (
	"context"
	"database/sql"
	"errors"
	"strings"

	"hitung-gizi-api/internal/model"
)

type CalculatorRepository struct {
	db *sql.DB
}

func NewCalculatorRepository(db *sql.DB) *CalculatorRepository {
	return &CalculatorRepository{db: db}
}

func (r *CalculatorRepository) List(ctx context.Context, q, category string, includeInactive bool) ([]model.CalculatorMeta, error) {
	var (
		conds []string
		args  []any
	)

	if !includeInactive {
		conds = append(conds, "is_active = TRUE")
	}
	if category != "" {
		conds = append(conds, "category = ?")
		args = append(args, category)
	}
	if q != "" {
		conds = append(conds, "(name LIKE ? OR slug LIKE ? OR short_desc LIKE ?)")
		like := "%" + q + "%"
		args = append(args, like, like, like)
	}

	where := ""
	if len(conds) > 0 {
		where = "WHERE " + strings.Join(conds, " AND ")
	}

	query := `
		SELECT id, slug, name, category, short_desc, icon_name, is_active, sort_order, created_at, updated_at
		FROM calculators
		` + where + `
		ORDER BY category ASC, sort_order ASC, name ASC
	`

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := make([]model.CalculatorMeta, 0)
	for rows.Next() {
		var c model.CalculatorMeta
		if err := rows.Scan(
			&c.ID, &c.Slug, &c.Name, &c.Category, &c.ShortDesc, &c.IconName,
			&c.IsActive, &c.SortOrder, &c.CreatedAt, &c.UpdatedAt,
		); err != nil {
			return nil, err
		}
		items = append(items, c)
	}
	return items, rows.Err()
}

func (r *CalculatorRepository) FindBySlug(ctx context.Context, slug string) (*model.CalculatorMeta, error) {
	query := `
		SELECT id, slug, name, category, short_desc, icon_name, is_active, sort_order,
		       form_schema_json, references_json, created_at, updated_at
		FROM calculators
		WHERE slug = ?
		LIMIT 1
	`
	var c model.CalculatorMeta
	err := r.db.QueryRowContext(ctx, query, slug).Scan(
		&c.ID, &c.Slug, &c.Name, &c.Category, &c.ShortDesc, &c.IconName,
		&c.IsActive, &c.SortOrder, &c.FormSchemaJSON, &c.ReferencesJSON,
		&c.CreatedAt, &c.UpdatedAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &c, nil
}

func (r *CalculatorRepository) Create(ctx context.Context, c *model.CalculatorMeta) error {
	query := `
		INSERT INTO calculators (slug, name, category, short_desc, icon_name, is_active, sort_order, form_schema_json, references_json)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)
	`
	res, err := r.db.ExecContext(ctx, query,
		c.Slug, c.Name, c.Category, c.ShortDesc, c.IconName, c.IsActive, c.SortOrder,
		string(c.FormSchemaJSON), string(c.ReferencesJSON),
	)
	if err != nil {
		return err
	}
	id, err := res.LastInsertId()
	if err != nil {
		return err
	}
	c.ID = uint32(id)
	return nil
}

func (r *CalculatorRepository) UpdateStatus(ctx context.Context, slug string, isActive bool) error {
	res, err := r.db.ExecContext(ctx, `UPDATE calculators SET is_active = ? WHERE slug = ?`, isActive, slug)
	if err != nil {
		return err
	}
	affected, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if affected == 0 {
		return ErrNotFound
	}
	return nil
}
