package links

import (
	"github.com/psyb0t/linksosmol/internal/pkg/db/models"
	"github.com/psyb0t/linksosmol/internal/pkg/http/api"
)

func linkToAPI(row *models.Link) api.Link {
	return api.Link{
		Code:      row.Code,
		Path:      "/" + row.Code,
		TargetURL: row.TargetURL,
		Redirect: api.Redirect{
			Mode: api.RedirectMode(row.RedirectMode), StatusCode: row.StatusCode,
			DelaySeconds: row.DelaySeconds, Message: row.Message,
		},
		CreatedAt: row.CreatedAt.UTC(),
		UpdatedAt: row.UpdatedAt.UTC(),
	}
}
