package panelserve

import (
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"ganigeorgiev.com/pocketbase/pocketbase/apis"
	"ganigeorgiev.com/pocketbase/pocketbase/core"
	"ganigeorgiev.com/pocketbase/pocketbase/tools/hook"
)

// panelCorsMiddlewareId must differ from apis.DefaultCorsMiddlewareId ("pbCors").
// Unbind(pbCors) marks the id excluded on all child router groups; rebinding with
// the same id only clears exclusion on the root, so /api/* routes would skip CORS.
const panelCorsMiddlewareId = "panelCors"

var panelCorsAllowMethods = strings.Join([]string{
	http.MethodGet,
	http.MethodHead,
	http.MethodPut,
	http.MethodPatch,
	http.MethodPost,
	http.MethodDelete,
}, ",")

// activeCORS holds the origins and Max-Age for the current serve invocation
// (set in the serve command RunE before apis.Serve, read from OnServe).
var activeCORS struct {
	origins []string
	maxAge  int
}

// SetActiveCORS records CORS settings for the upcoming apis.Serve call.
func SetActiveCORS(origins []string, maxAge int) {
	activeCORS.origins = origins
	activeCORS.maxAge = maxAge
}

// ApplyCORS replaces PocketBase's default CORS middleware with panel CORS settings.
// Explicit configured origins and loopback origins (in default wildcard mode) receive
// Access-Control-Allow-Credentials: true so HttpOnly auth cookies work across ports
// in local development and across configured sibling origins, without reflecting
// arbitrary internet origins with credentials.
func ApplyCORS(se *core.ServeEvent) {
	origins := activeCORS.origins
	if len(origins) == 0 {
		origins = []string{"*"}
	}

	se.Router.Unbind(apis.DefaultCorsMiddlewareId)
	se.Router.Bind(newPanelCORSMiddleware(origins, activeCORS.maxAge))
}

func newPanelCORSMiddleware(origins []string, maxAge int) *hook.Handler[*core.RequestEvent] {
	hasWildcard := false
	explicit := make(map[string]struct{}, len(origins))
	for _, o := range origins {
		if o == "*" {
			hasWildcard = true
		} else {
			explicit[o] = struct{}{}
		}
	}

	return &hook.Handler[*core.RequestEvent]{
		Id:       panelCorsMiddlewareId,
		Priority: apis.DefaultCorsMiddlewarePriority,
		Func: func(e *core.RequestEvent) error {
			req := e.Request
			res := e.Response
			origin := req.Header.Get("Origin")
			res.Header().Add("Vary", "Origin")

			preflight := req.Method == http.MethodOptions
			if origin == "" {
				if !preflight {
					return e.Next()
				}
				return e.NoContent(http.StatusNoContent)
			}

			allowOrigin, allowCredentials := resolveCORSOrigin(origin, explicit, hasWildcard)
			if allowOrigin == "" {
				if !preflight {
					return e.Next()
				}
				return e.NoContent(http.StatusNoContent)
			}

			res.Header().Set("Access-Control-Allow-Origin", allowOrigin)
			if allowCredentials {
				res.Header().Set("Access-Control-Allow-Credentials", "true")
			}

			if !preflight {
				return e.Next()
			}

			res.Header().Add("Vary", "Access-Control-Request-Method")
			res.Header().Add("Vary", "Access-Control-Request-Headers")
			res.Header().Set("Access-Control-Allow-Methods", panelCorsAllowMethods)
			if reqHeaders := req.Header.Get("Access-Control-Request-Headers"); reqHeaders != "" {
				res.Header().Set("Access-Control-Allow-Headers", reqHeaders)
			}
			if maxAge > 0 {
				res.Header().Set("Access-Control-Max-Age", strconv.Itoa(maxAge))
			}
			return e.NoContent(http.StatusNoContent)
		},
	}
}

func resolveCORSOrigin(origin string, explicit map[string]struct{}, hasWildcard bool) (string, bool) {
	if _, ok := explicit[origin]; ok {
		return origin, true
	}
	if !hasWildcard {
		return "", false
	}
	if isLoopbackOrigin(origin) {
		return origin, true
	}
	return "*", false
}

func isLoopbackOrigin(origin string) bool {
	u, err := url.Parse(origin)
	if err != nil {
		return false
	}
	if u.Scheme != "http" && u.Scheme != "https" {
		return false
	}
	host := u.Hostname()
	return host == "localhost" || host == "127.0.0.1" || host == "::1"
}
