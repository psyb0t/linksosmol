package server

import (
	"bytes"
	_ "embed"
	"fmt"
	"net/http"

	"github.com/psyb0t/aichteeteapee"
	"github.com/psyb0t/ctxscope"
	"github.com/psyb0t/linksosmol/internal/pkg/http/api"
)

//go:embed redirect.html.tpl
var redirectHTML string

func (h handler) redirect(w http.ResponseWriter, r *http.Request) {
	w.Header().Set(cacheControl, noStore)

	link, err := h.links.Get(r.Context(), r.PathValue(codeParam))
	if err != nil {
		writeError(w, r, err)

		return
	}

	if link.Redirect.Mode == api.RedirectHTTP {
		http.Redirect(w, r, link.TargetURL, link.Redirect.StatusCode)

		return
	}

	var body bytes.Buffer
	if err := h.page.Execute(&body, link); err != nil {
		writeError(w, r, err)

		return
	}

	w.Header().Set("Content-Type", aichteeteapee.ContentTypeHTMLUTF8)

	if _, err := body.WriteTo(w); err != nil {
		ctxscope.GetLogger(r.Context()).Debug(
			"redirect client disconnected", "error_type", errorType(err),
		)
	}
}

func errorType(err error) string {
	return fmt.Sprintf("%T", err)
}
