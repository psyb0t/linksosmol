package links

import (
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"unicode"

	"github.com/psyb0t/ctxerrors"
	"github.com/psyb0t/ctxerrors/commerr"
	"github.com/psyb0t/linksosmol/internal/pkg/http/api"
)

const (
	HealthPath = "/healthz"
	APIPrefix  = "/v1"

	maxTargetBytes  = 4096
	maxDelay        = 3600
	maxMessageBytes = 2000
)

var codePattern = regexp.MustCompile(`^[a-z0-9][a-z0-9_-]{0,63}$`)

func validateCode(code string) error {
	if !codePattern.MatchString(code) || "/"+code == HealthPath || "/"+code == APIPrefix {
		return ctxerrors.Wrap(commerr.ErrInvalidArgument, "invalid or reserved link code")
	}

	return nil
}

func validateTarget(target string) error {
	if len(target) > maxTargetBytes || strings.ContainsFunc(target, invalidURLRune) {
		return ctxerrors.Wrap(commerr.ErrInvalidArgument, "invalid target URL characters or length")
	}

	parsed, err := url.Parse(target)
	if err != nil || parsed.Hostname() == "" || parsed.User != nil ||
		(parsed.Scheme != "https" && parsed.Scheme != "http") {
		return ctxerrors.Wrap(
			commerr.ErrInvalidArgument, "target must be an absolute HTTP(S) URL without user info",
		)
	}

	return nil
}

func invalidURLRune(character rune) bool {
	return character == '\\' || unicode.IsControl(character) || unicode.IsSpace(character)
}

func normalizeRedirect(redirect api.Redirect) (api.Redirect, error) {
	switch redirect.Mode {
	case api.RedirectHTTP:
		if redirect.StatusCode == 0 {
			redirect.StatusCode = http.StatusFound
		}

		if redirect.DelaySeconds == 0 && redirect.Message == "" &&
			validStatus(redirect.StatusCode) {
			return redirect, nil
		}
	case api.RedirectHTML:
		if validHTMLRedirect(redirect) {
			return redirect, nil
		}
	}

	return api.Redirect{}, ctxerrors.Wrap(commerr.ErrInvalidArgument, "invalid redirect settings")
}

func validHTMLRedirect(redirect api.Redirect) bool {
	return redirect.StatusCode == 0 && redirect.DelaySeconds >= 0 &&
		redirect.DelaySeconds <= maxDelay && len(redirect.Message) <= maxMessageBytes
}

func validStatus(status int) bool {
	switch status {
	case http.StatusMovedPermanently, http.StatusFound, http.StatusSeeOther,
		http.StatusTemporaryRedirect, http.StatusPermanentRedirect:
		return true
	default:
		return false
	}
}
