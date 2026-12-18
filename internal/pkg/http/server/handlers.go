package server

import (
	"encoding/json"
	"errors"
	"io"
	"mime"
	"net/http"
	"net/url"
	"strconv"

	"github.com/psyb0t/aichteeteapee"
	"github.com/psyb0t/ctxerrors/commerr"
	"github.com/psyb0t/ctxscope"
	"github.com/psyb0t/linksosmol/internal/pkg/http/api"
	"github.com/psyb0t/linksosmol/internal/pkg/links"
)

const (
	maxRequestBytes = 32 * 1024
	codeParam       = "code"
	limitParam      = "limit"
	offsetParam     = "offset"
)

func (h handler) create(w http.ResponseWriter, r *http.Request) {
	input, ok := readJSON[api.CreateLink](w, r)
	if !ok {
		return
	}

	link, err := h.links.Create(r.Context(), *input)
	if err != nil {
		writeError(w, r, err)

		return
	}

	w.Header().Set("Location", links.APIPrefix+linksPath+"/"+link.Code)
	aichteeteapee.WriteJSON(w, http.StatusCreated, link)
}

func (h handler) get(w http.ResponseWriter, r *http.Request) {
	link, err := h.links.Get(r.Context(), r.PathValue(codeParam))
	writeResult(w, r, link, err)
}

func (h handler) list(w http.ResponseWriter, r *http.Request) {
	query, err := url.ParseQuery(r.URL.RawQuery)
	if err != nil {
		writeValidationError(w)

		return
	}

	limit, validLimit := pageParam(query, limitParam, api.DefaultLimit, 1, api.MaxLimit)

	offset, validOffset := pageParam(query, offsetParam, 0, 0, api.MaxOffset)
	if !validLimit || !validOffset {
		writeValidationError(w)

		return
	}

	page, err := h.links.List(r.Context(), limit, offset)
	writeResult(w, r, page, err)
}

func pageParam(query url.Values, key string, fallback, minimum, maximum int) (int, bool) {
	values, exists := query[key]
	if !exists {
		return fallback, true
	}

	if len(values) != 1 {
		return 0, false
	}

	value, err := strconv.Atoi(values[0])

	return value, err == nil && value >= minimum && value <= maximum
}

func (h handler) patch(w http.ResponseWriter, r *http.Request) {
	input, ok := readJSON[api.PatchLink](w, r)
	if !ok {
		return
	}

	link, err := h.links.Patch(r.Context(), r.PathValue(codeParam), *input)
	writeResult(w, r, link, err)
}

func (h handler) delete(w http.ResponseWriter, r *http.Request) {
	if err := h.links.Delete(r.Context(), r.PathValue(codeParam)); err != nil {
		writeError(w, r, err)

		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func readJSON[T any](w http.ResponseWriter, r *http.Request) (*T, bool) {
	mediaType, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if err != nil || mediaType != aichteeteapee.ContentTypeJSON {
		aichteeteapee.WriteJSON(
			w, http.StatusUnsupportedMediaType, aichteeteapee.ErrorResponseUnsupportedContentType,
		)

		return nil, false
	}

	r.Body = http.MaxBytesReader(w, r.Body, maxRequestBytes)
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	var input *T

	err = decoder.Decode(&input)
	if err == nil {
		err = decoder.Decode(new(json.RawMessage))
		if errors.Is(err, io.EOF) && input != nil {
			return input, true
		}
	}

	var tooLarge *http.MaxBytesError
	if errors.As(err, &tooLarge) {
		aichteeteapee.WriteJSON(
			w, http.StatusRequestEntityTooLarge, aichteeteapee.ErrorResponsePayloadTooLarge,
		)

		return nil, false
	}

	writeValidationError(w)

	return nil, false
}

func writeResult(w http.ResponseWriter, r *http.Request, result any, err error) {
	if err != nil {
		writeError(w, r, err)

		return
	}

	aichteeteapee.WriteJSON(w, http.StatusOK, result)
}

func writeValidationError(w http.ResponseWriter) {
	aichteeteapee.WriteJSON(w, http.StatusBadRequest, aichteeteapee.ErrorResponseValidationFailed)
}

func writeError(w http.ResponseWriter, r *http.Request, err error) {
	switch {
	case errors.Is(err, commerr.ErrInvalidArgument):
		writeValidationError(w)
	case errors.Is(err, commerr.ErrNotFound):
		aichteeteapee.WriteJSON(w, http.StatusNotFound, aichteeteapee.ErrorResponseNotFound)
	case errors.Is(err, commerr.ErrConflict):
		aichteeteapee.WriteJSON(w, http.StatusConflict, aichteeteapee.ErrorResponseConflict)
	default:
		ctxscope.GetLogger(r.Context()).Error(
			"link operation failed", "method", r.Method, "error_type", errorType(err),
		)
		aichteeteapee.WriteJSON(
			w, http.StatusInternalServerError, aichteeteapee.ErrorResponseInternalServerError,
		)
	}
}
