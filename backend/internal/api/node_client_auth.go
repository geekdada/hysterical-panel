package api

import (
	"bytes"
	"io"
	"log"
	"net/http"
	"strings"
	"time"

	"ganigeorgiev.com/pocketbase/pocketbase/apis"
	"ganigeorgiev.com/pocketbase/pocketbase/core"

	"hysterical-panel/internal/subscriptions"
	"hysterical-panel/internal/token"
)

// HTTP auth callbacks for node clients. Hysteria 2 and anytls share the same
// request/response contract (see nodeClientAuthRequest and handleNodeClientAuth);
// they differ only in how the client sends credentials and how we look up users.
//
//   - Hysteria: clients send the raw Auth String; we match the Current credential.
//   - AnyTLS: clients send hex(sha256(password)); we match the Current credential's
//     derived hash (password is the same Auth String).
//
// Both endpoints return the matched User ID as the stable Node Client ID. The
// credential is therefore never retained by the Node as its accounting key.

// maxLoggedBodyBytes bounds what an unauthenticated caller can write to the log.
const maxLoggedBodyBytes = 2000

// nodeClientAuthRequest matches Hysteria 2's HTTP auth payload:
// https://v2.hysteria.network/docs/advanced/Auth/#http
// anytls sends the same shape plus an extra "variant" field, which BindBody ignores.
type nodeClientAuthRequest struct {
	Addr string `json:"addr"`
	Auth string `json:"auth"`
	Tx   int64  `json:"tx"`
}

// handleNodeClientAuth implements the shared HTTP-auth contract. lookup resolves
// the user from the request's auth value; the response always uses user.id as
// the stable identifier consumed by the Node's stats and kick APIs.
//
// Every rejection answers {"ok":false} as the Hysteria contract requires, while
// keeping a descriptive status code for logs. The PocketBase request log keeps
// the request body, credential included. Stdout only gets addr and the reason.
func (h *Handlers) handleNodeClientAuth(
	e *core.RequestEvent,
	logPrefix string,
	lookup func(string) (*core.Record, error),
) error {
	logRequestBody(e)
	var in nodeClientAuthRequest
	if err := e.BindBody(&in); err != nil {
		return rejectNodeClient(e, http.StatusBadRequest, logPrefix, in.Addr, "invalid body")
	}
	if in.Auth == "" {
		return rejectNodeClient(e, http.StatusBadRequest, logPrefix, in.Addr, "auth required")
	}

	decision, err := h.resolveNodeClientAuth(logPrefix, in.Auth, lookup)
	if err != nil {
		return rejectNodeClient(e, http.StatusInternalServerError, logPrefix, in.Addr, "subscription check failed")
	}
	if !decision.Allowed {
		return rejectNodeClient(e, decision.Status, logPrefix, in.Addr, decision.Reason)
	}

	userID := decision.UserID
	clientIP, hasClientIP := clientIPFromHysteriaAddr(in.Addr)
	go func() {
		rec, err := h.app.FindRecordById("users", userID)
		if err != nil {
			log.Printf("[%s] connection metadata update: user %s not found: %v", logPrefix, userID, err)
			return
		}
		now := time.Now().UTC()
		rec.Set("last_connected_at", now)
		if hasClientIP && !h.isConnectionIPIgnored(clientIP) {
			if err := updateRecentConnections(rec, clientIP, now); err != nil {
				log.Printf("[%s] recent connections update failed for user %s: %v", logPrefix, userID, err)
				return
			}
		}
		if err := h.app.Save(rec); err != nil {
			log.Printf("[%s] connection metadata update failed for user %s: %v", logPrefix, userID, err)
		}
	}()

	return ok(e, map[string]any{
		"ok": true,
		"id": userID,
	})
}

func (h *Handlers) resolveNodeClientAuth(
	logPrefix string,
	rawAuth string,
	lookup func(string) (*core.Record, error),
) (nodeAuthDecision, error) {
	// Hash the credential before using it as a cache key so raw secrets are not
	// retained as map keys in memory.
	keyInput := rawAuth
	if logPrefix == "anytls-auth" {
		keyInput = strings.ToLower(rawAuth)
	}
	key := logPrefix + ":" + token.Sha256Hex(keyInput)
	load := func() (nodeAuthDecision, time.Duration, error) {
		return h.evaluateNodeClientAuth(logPrefix, key, rawAuth, lookup)
	}
	if h.cache == nil {
		decision, _, err := load()
		return decision, err
	}
	return h.cache.nodeAuth.GetOrLoad(key, key, load)
}

func (h *Handlers) evaluateNodeClientAuth(
	logPrefix string,
	cacheKey string,
	rawAuth string,
	lookup func(string) (*core.Record, error),
) (nodeAuthDecision, time.Duration, error) {
	user, err := lookup(rawAuth)
	if err != nil || user == nil {
		return nodeAuthDecision{
			Status: http.StatusUnauthorized,
			Reason: "unknown auth",
		}, cacheNodeAuthDeniedTTL, nil
	}
	h.cache.registerNodeAuthKey(user.Id, cacheKey)

	if user.GetString("status") != "active" {
		return nodeAuthDecision{
			UserID: user.Id,
			Status: http.StatusForbidden,
			Reason: "account disabled",
		}, cacheNodeAuthDeniedTTL, nil
	}
	if !user.GetBool("verified") {
		return nodeAuthDecision{
			UserID: user.Id,
			Status: http.StatusForbidden,
			Reason: "email not verified",
		}, cacheNodeAuthDeniedTTL, nil
	}

	ttl := cacheNodeAuthAllowedTTL
	if user.GetBool("subscription_required") {
		now := h.cacheNow()
		state, err := subscriptions.Current(h.app, user.Id, now)
		if err != nil {
			log.Printf("[%s] subscription check failed for user %s: %v", logPrefix, user.Id, err)
			return nodeAuthDecision{}, 0, err
		}
		if state == nil || state.Remaining <= 0 {
			return nodeAuthDecision{
				UserID: user.Id,
				Status: http.StatusForbidden,
				Reason: "no available subscription",
			}, cacheNodeAuthDeniedTTL, nil
		}
		if untilEnd := state.Grant.GetDateTime("ends_at").Time().Sub(now); untilEnd < ttl {
			ttl = untilEnd
		}
	}

	return nodeAuthDecision{
		Allowed: true,
		UserID:  user.Id,
		Status:  http.StatusOK,
	}, ttl, nil
}

// logRequestBody adds the raw body to the PocketBase request log as
// data.meta.body and leaves it readable for the handler.
func logRequestBody(e *core.RequestEvent) {
	body, err := io.ReadAll(e.Request.Body)
	if err != nil {
		log.Printf("read request body for the log: %v", err)
	}
	e.Request.Body = io.NopCloser(bytes.NewReader(body))
	logged := string(body[:min(len(body), maxLoggedBodyBytes)])
	e.Set(apis.RequestEventKeyLogMeta, map[string]any{"body": logged})
}

// rejectNodeClient logs the reason and answers with the {"ok":false} body that
// Hysteria and anytls expect for a refused client.
func rejectNodeClient(e *core.RequestEvent, status int, logPrefix, addr, reason string) error {
	log.Printf("[%s] reject addr=%s: %s", logPrefix, addr, reason)
	return e.JSON(status, map[string]any{"ok": false})
}
