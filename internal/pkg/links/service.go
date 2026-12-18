package links

import (
	"context"
	"crypto/rand"
	"errors"
	"strings"
	"time"

	"github.com/psyb0t/ctxerrors"
	"github.com/psyb0t/ctxerrors/commerr"
	"github.com/psyb0t/linksosmol/internal/pkg/db/models"
	"github.com/psyb0t/linksosmol/internal/pkg/db/repositories"
	"github.com/psyb0t/linksosmol/internal/pkg/http/api"
	"gorm.io/gen/field"
	"gorm.io/gorm"
)

const (
	codeLength      = 12
	createAttempts  = 4
	uniqueViolation = "23505"
)

type Service struct {
	query *repositories.Query
}

func New(database *gorm.DB) *Service {
	return &Service{query: repositories.Use(database)}
}

func (s *Service) Create(ctx context.Context, input api.CreateLink) (api.Link, error) {
	if err := validateTarget(input.TargetURL); err != nil {
		return api.Link{}, ctxerrors.Wrap(err, "validate target")
	}

	redirect := api.Redirect{Mode: api.RedirectHTTP}
	if input.Redirect != nil {
		redirect = *input.Redirect
	}

	redirect, err := normalizeRedirect(redirect)
	if err != nil {
		return api.Link{}, ctxerrors.Wrap(err, "validate redirect")
	}

	if input.Code != "" {
		if err := validateCode(input.Code); err != nil {
			return api.Link{}, ctxerrors.Wrap(err, "validate custom code")
		}

		return s.insert(ctx, input.Code, input.TargetURL, redirect)
	}

	for range createAttempts {
		code := strings.ToLower(rand.Text()[:codeLength])

		link, err := s.insert(ctx, code, input.TargetURL, redirect)
		if !errors.Is(err, commerr.ErrConflict) {
			return link, err
		}
	}

	return api.Link{}, ctxerrors.Wrap(commerr.ErrConflict, "could not allocate a unique code")
}

func (s *Service) insert(
	ctx context.Context,
	code, target string,
	redirect api.Redirect,
) (api.Link, error) {
	now := time.Now().UTC().Truncate(time.Microsecond)
	row := models.Link{
		Code: code, TargetURL: target, RedirectMode: string(redirect.Mode),
		StatusCode: redirect.StatusCode, DelaySeconds: redirect.DelaySeconds,
		Message: redirect.Message, CreatedAt: now, UpdatedAt: now,
	}

	if err := s.query.Link.WithContext(ctx).Create(&row); err != nil {
		var sqlState interface{ SQLState() string }
		if errors.Is(err, gorm.ErrDuplicatedKey) ||
			(errors.As(err, &sqlState) && sqlState.SQLState() == uniqueViolation) {
			return api.Link{}, ctxerrors.Wrap(commerr.ErrConflict, "link code already exists")
		}

		return api.Link{}, ctxerrors.Wrap(err, "create link")
	}

	return linkToAPI(&row), nil
}

func (s *Service) Get(ctx context.Context, code string) (api.Link, error) {
	if err := validateCode(code); err != nil {
		return api.Link{}, ctxerrors.Wrap(commerr.ErrNotFound, "unknown link code")
	}

	return findLink(ctx, s.query, code)
}

func findLink(ctx context.Context, query *repositories.Query, code string) (api.Link, error) {
	repo := query.Link

	row, err := repo.WithContext(ctx).Where(repo.Code.Eq(code)).Take()
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return api.Link{}, ctxerrors.Wrap(commerr.ErrNotFound, "link does not exist")
	}

	if err != nil {
		return api.Link{}, ctxerrors.Wrap(err, "read link")
	}

	return linkToAPI(row), nil
}

func (s *Service) List(ctx context.Context, limit, offset int) (api.LinkPage, error) {
	repo := s.query.Link
	list := repo.WithContext(ctx).Order(repo.Code.Asc())

	rows, err := list.Limit(limit).Offset(offset).Find()
	if err != nil {
		return api.LinkPage{}, ctxerrors.Wrap(err, "list links")
	}

	probe, err := list.Select(repo.Code).Limit(1).Offset(offset + limit).Find()
	if err != nil {
		return api.LinkPage{}, ctxerrors.Wrap(err, "probe next link page")
	}

	page := api.LinkPage{
		Items:   make([]api.Link, 0, len(rows)),
		Limit:   limit,
		Offset:  offset,
		HasMore: len(probe) > 0,
	}
	for _, row := range rows {
		page.Items = append(page.Items, linkToAPI(row))
	}

	return page, nil
}

func (s *Service) Patch(ctx context.Context, code string, input api.PatchLink) (api.Link, error) {
	fields, err := patchFields(s.query, input)
	if err != nil {
		return api.Link{}, ctxerrors.Wrap(err, "validate link update")
	}

	var link api.Link

	err = s.query.Transaction(func(tx *repositories.Query) error {
		repo := tx.Link

		result, err := repo.WithContext(ctx).Where(repo.Code.Eq(code)).UpdateColumnSimple(fields...)
		if err != nil {
			return ctxerrors.Wrap(err, "update link")
		}

		if result.RowsAffected == 0 {
			return ctxerrors.Wrap(commerr.ErrNotFound, "link does not exist")
		}

		link, err = findLink(ctx, tx, code)

		return err
	})
	if err != nil {
		return api.Link{}, ctxerrors.Wrap(err, "patch link")
	}

	return link, nil
}

func patchFields(query *repositories.Query, input api.PatchLink) ([]field.AssignExpr, error) {
	if input.TargetURL == nil && input.Redirect == nil {
		return nil, ctxerrors.Wrap(commerr.ErrInvalidArgument, "patch must provide a field")
	}

	repo := query.Link
	fields := []field.AssignExpr{repo.UpdatedAt.Value(time.Now().UTC().Truncate(time.Microsecond))}

	if input.TargetURL != nil {
		if err := validateTarget(*input.TargetURL); err != nil {
			return nil, ctxerrors.Wrap(err, "validate target")
		}

		fields = append(fields, repo.TargetURL.Value(*input.TargetURL))
	}

	if input.Redirect != nil {
		redirect, err := normalizeRedirect(*input.Redirect)
		if err != nil {
			return nil, ctxerrors.Wrap(err, "validate redirect")
		}

		fields = append(fields,
			repo.RedirectMode.Value(string(redirect.Mode)),
			repo.StatusCode.Value(redirect.StatusCode),
			repo.DelaySeconds.Value(redirect.DelaySeconds),
			repo.Message.Value(redirect.Message),
		)
	}

	return fields, nil
}

func (s *Service) Delete(ctx context.Context, code string) error {
	repo := s.query.Link

	result, err := repo.WithContext(ctx).Where(repo.Code.Eq(code)).Delete()
	if err != nil {
		return ctxerrors.Wrap(err, "delete link")
	}

	if result.RowsAffected == 0 {
		return ctxerrors.Wrap(commerr.ErrNotFound, "link does not exist")
	}

	return nil
}
