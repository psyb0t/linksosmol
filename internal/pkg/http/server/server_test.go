package server

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/psyb0t/aichteeteapee"
	"github.com/psyb0t/linksosmol/internal/pkg/db"
	"github.com/psyb0t/linksosmol/internal/pkg/http/api"
	"github.com/psyb0t/linksosmol/internal/pkg/links"
	"github.com/stretchr/testify/require"
)

const testAPIKey = "EXAMPLE-DO-NOT-USE-LOCAL-TESTS"

type testServer struct {
	base   string
	client *http.Client
}

type response struct {
	status int
	header http.Header
	body   string
}

func startTestServer(t *testing.T, database db.Database) testServer {
	t.Helper()

	ctx, cancel := context.WithCancel(t.Context())
	t.Cleanup(cancel)

	srv, err := New(ctx, "127.0.0.1:0")
	require.NoError(t, err)

	done := make(chan error, 1)

	router, err := Router(links.New(database.Gorm), testAPIKey)
	require.NoError(t, err)

	go func() { done <- srv.Start(ctx, router) }()

	t.Cleanup(func() {
		cancel()

		select {
		case err := <-done:
			if !errors.Is(err, context.Canceled) {
				require.NoError(t, err)
			}
		case <-time.After(5 * time.Second):
			t.Error("HTTP server did not stop")
		}
	})

	require.Eventually(t, func() bool {
		return srv.GetHTTPListenerAddr() != nil
	}, 5*time.Second, 10*time.Millisecond)

	return testServer{
		base: "http://" + srv.GetHTTPListenerAddr().String(),
		client: &http.Client{
			Timeout: 5 * time.Second,
			CheckRedirect: func(_ *http.Request, _ []*http.Request) error {
				return http.ErrUseLastResponse
			},
		},
	}
}

func (s testServer) request(t *testing.T, method, path, body string, keys ...string) response {
	t.Helper()

	req, err := http.NewRequestWithContext(
		t.Context(), method, s.base+path, strings.NewReader(body),
	)
	require.NoError(t, err)

	if len(body) > 0 {
		req.Header.Set("Content-Type", aichteeteapee.ContentTypeJSON)
	}

	for _, key := range keys {
		req.Header.Add(apiKeyHeader, key)
	}

	result, err := s.client.Do(req)
	require.NoError(t, err)

	defer func() { require.NoError(t, result.Body.Close()) }()

	contents, err := io.ReadAll(result.Body)
	require.NoError(t, err)

	return response{status: result.StatusCode, header: result.Header, body: string(contents)}
}

func openSQLite(t *testing.T, path string) db.Database {
	t.Helper()

	database, err := db.Open(t.Context(), db.SQLite, path)
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, database.Close()) })

	return database
}

func TestSQLiteAPI(t *testing.T) { //nolint:tparallel // Scenarios share one database in order.
	t.Parallel()
	database := openSQLite(t, filepath.Join(t.TempDir(), "links.db"))
	exerciseAPI(t, startTestServer(t, database))
}

func exerciseAPI(t *testing.T, srv testServer) {
	t.Helper()

	t.Run("protected CRUD and public redirect", func(t *testing.T) {
		const (
			path       = "/v1/links"
			promo      = path + "/promo"
			createBody = `{
				"code":"promo","targetUrl":"https://example.com/a?from=link&style=small"
			}`
		)

		for _, method := range []string{http.MethodGet, http.MethodPatch, http.MethodDelete} {
			require.Equal(t, http.StatusUnauthorized, srv.request(t, method, promo, "").status)
		}

		require.Equal(t, http.StatusUnauthorized, srv.request(t, http.MethodGet, path, "").status)
		require.Equal(t, http.StatusUnauthorized,
			srv.request(t, http.MethodPost, path, createBody, "wrong").status,
		)
		require.Equal(t, http.StatusUnauthorized,
			srv.request(t, http.MethodPost, path, createBody, testAPIKey, testAPIKey).status)

		created := srv.request(t, http.MethodPost, path, createBody, testAPIKey)
		require.Equal(t, http.StatusCreated, created.status, created.body)
		require.Equal(t, promo, created.header.Get("Location"))
		require.Equal(t, http.StatusConflict,
			srv.request(t, http.MethodPost, path, createBody, testAPIKey).status,
		)
		require.Equal(t, http.StatusOK,
			srv.request(t, http.MethodGet, promo, "", testAPIKey).status,
		)

		temporary := srv.request(t, http.MethodGet, "/promo", "")
		require.Equal(t, http.StatusFound, temporary.status)
		require.Equal(t,
			"https://example.com/a?from=link&style=small", temporary.header.Get("Location"),
		)
		require.Equal(t, noStore, temporary.header.Get(cacheControl))

		for _, status := range []int{301, 302, 303, 307, 308} {
			payload, err := json.Marshal(api.PatchLink{
				Redirect: &api.Redirect{Mode: api.RedirectHTTP, StatusCode: status},
			})
			require.NoError(t, err)
			require.Equal(t, http.StatusOK,
				srv.request(t, http.MethodPatch, promo, string(payload), testAPIKey).status,
			)
			require.Equal(t, status, srv.request(t, http.MethodHead, "/promo", "").status)
		}

		pageBody := `{
			"redirect":{"mode":"html","delaySeconds":3,"message":"<script>alert(1)</script>"}
		}`
		require.Equal(t, http.StatusOK,
			srv.request(t, http.MethodPatch, promo, pageBody, testAPIKey).status,
		)
		page := srv.request(t, http.MethodGet, "/promo", "")
		require.Equal(t, http.StatusOK, page.status, page.body)
		require.Contains(t, page.header.Get("Content-Type"), "text/html")
		require.Equal(t, "no-referrer", page.header.Get("Referrer-Policy"))
		require.NotContains(t, page.body, "<script>")
		require.Contains(t, page.body, "&lt;script&gt;alert(1)&lt;/script&gt;")
		require.Contains(t, page.body, "3;url=https://example.com/a?from=link&amp;style=small")
		require.Contains(t, page.body, `href="https://example.com/a?from=link&amp;style=small"`)
		require.Contains(t, page.body, "If you're not redirected in 3 seconds")
		require.Empty(t, srv.request(t, http.MethodHead, "/promo", "").body)

		require.Equal(t, http.StatusNoContent,

			srv.request(t, http.MethodDelete, promo, "", testAPIKey).status,
		)
		require.Equal(t, http.StatusNotFound, srv.request(t, http.MethodGet, "/promo", "").status)
		require.Equal(t, http.StatusNotFound,
			srv.request(t, http.MethodDelete, promo, "", testAPIKey).status,
		)
	})

	t.Run("validation and pagination", func(t *testing.T) {
		const path = "/v1/links"

		for _, body := range []string{
			`null`,
			`{"targetUrl":"javascript:alert(1)"}`,
			`{"targetUrl":"//example.com"}`,
			`{"targetUrl":"https://user@example.com"}`,
			`{"targetUrl":"https://example.com\\@other.example"}`,
			`{"code":"healthz","targetUrl":"https://example.com"}`,
			`{"code":"v1","targetUrl":"https://example.com"}`,
			`{"code":"../admin","targetUrl":"https://example.com"}`,
			`{"targetUrl":"https://example.com","redirect":{"mode":"http","statusCode":304}}`,
			`{"targetUrl":"https://example.com","redirect":{"mode":"html","delaySeconds":-1}}`,
			`{"targetUrl":"https://example.com","redirect":{"mode":"html","delaySeconds":3601}}`,
			`{"targetUrl":"https://example.com","redirect":{"mode":"html","statusCode":302}}`,
			`{"targetUrl":"https://example.com","extra":false}`,
			`{"targetUrl":"https://example.com"}{}`,
		} {
			result := srv.request(t, http.MethodPost, path, body, testAPIKey)
			require.Equal(t, http.StatusBadRequest, result.status, body)
		}

		big := `{"targetUrl":"https://example.com/` + strings.Repeat("x", maxRequestBytes) + `"}`
		require.Equal(t, http.StatusRequestEntityTooLarge,
			srv.request(t, http.MethodPost, path, big, testAPIKey).status,
		)

		for range 3 {
			result := srv.request(
				t, http.MethodPost, path, `{"targetUrl":"https://example.com"}`, testAPIKey,
			)
			require.Equal(t, http.StatusCreated, result.status, result.body)
		}

		var codes []string

		for i, query := range []string{
			"?limit=1&offset=0", "?limit=1&offset=1", "?limit=1&offset=2", "?limit=1&offset=3",
		} {
			result := srv.request(t, http.MethodGet, path+query, "", testAPIKey)
			require.Equal(t, http.StatusOK, result.status, result.body)

			var page api.LinkPage
			require.NoError(t, json.Unmarshal([]byte(result.body), &page))
			require.Equal(t, i, page.Offset)
			require.Equal(t, i < 2, page.HasMore)
			require.NotNil(t, page.Items)

			if i < 3 {
				require.Len(t, page.Items, 1)
				codes = append(codes, page.Items[0].Code)
			} else {
				require.Empty(t, page.Items)
			}
		}

		require.IsIncreasing(t, codes)
		require.Len(t, codes, 3)
		require.NotEqual(t, codes[0], codes[1])
		require.NotEqual(t, codes[1], codes[2])
		require.Equal(t, http.StatusBadRequest,
			srv.request(t, http.MethodGet, path+"?limit=0", "", testAPIKey).status,
		)
		require.Equal(t, http.StatusBadRequest,
			srv.request(t, http.MethodGet, path+"?limit=1&limit=2", "", testAPIKey).status)
		require.Equal(t, http.StatusBadRequest,
			srv.request(t, http.MethodGet, path+"?offset=-1", "", testAPIKey).status,
		)
	})
}

func TestSQLiteReopensStoredLinks(t *testing.T) {
	t.Parallel()

	path := filepath.Join(t.TempDir(), "persist.db")
	first, err := db.Open(t.Context(), db.SQLite, path)
	require.NoError(t, err)
	link, err := links.New(first.Gorm).Create(t.Context(), api.CreateLink{
		Code: "saved", TargetURL: "https://example.com",
	})
	require.NoError(t, first.Close())
	require.NoError(t, err)

	second := openSQLite(t, path)
	actual, err := links.New(second.Gorm).Get(t.Context(), link.Code)
	require.NoError(t, err)
	require.Equal(t, link, actual)
}

func TestClosedStorageReturnsSafeErrors(t *testing.T) {
	t.Parallel()

	database, err := db.Open(t.Context(), db.SQLite, filepath.Join(t.TempDir(), "links.db"))
	require.NoError(t, err)
	require.NoError(t, database.Close())

	srv := startTestServer(t, database)
	for _, trial := range []struct {
		method, path, body string
	}{
		{http.MethodGet, "/broken", ""},
		{http.MethodGet, "/v1/links", ""},
		{http.MethodPost, "/v1/links", `{"code":"broken","targetUrl":"https://example.com"}`},
		{http.MethodPatch, "/v1/links/broken", `{"targetUrl":"https://example.org"}`},
		{http.MethodDelete, "/v1/links/broken", ""},
	} {
		result := srv.request(t, trial.method, trial.path, trial.body, testAPIKey)
		require.Equal(t, http.StatusInternalServerError, result.status, result.body)
		require.NotContains(t, result.body, "database")
		require.Contains(t, result.body, aichteeteapee.ErrorResponseInternalServerError.Code)
	}
}
