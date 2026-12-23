package openai

import (
	"strings"
	"time"

	"github.com/maximhq/bifrost/core/schemas"
)

// CommandCodeSessionHeader is the header Command Code's provider API requires on
// /v1/chat/completions and /v1/responses requests; without it a gated request
// fails with 400 session_id_required.
const CommandCodeSessionHeader = "CommandCode-Session-Id"

// inferenceAuthHeaders is BearerAuthHeader plus, when the serving provider opted
// in via ProviderConfig.SendCommandCodeSession, a CommandCode-Session-Id header.
// Only the conversation endpoints use it; every other endpoint keeps
// BearerAuthHeader. With the toggle off the only added cost is one context read.
func (provider *OpenAIProvider) inferenceAuthHeaders(ctx *schemas.BifrostContext, key schemas.Key) map[string]string {
	headers := BearerAuthHeader(key)
	if enabled, _ := ctx.Value(schemas.BifrostContextKeySendCommandCodeSession).(bool); enabled {
		if session := ctx.GetOrStoreCommandCodeSession(func() string {
			return commandCodeSession(ctx)
		}); session != "" {
			headers[CommandCodeSessionHeader] = session
		}
	}
	return headers
}

// commandCodeSession derives the CommandCode-Session-Id value for a request:
// the Bifrost-resolved session identity when it is a safe header value,
// otherwise the UTC date; either way prefixed with the virtual key ID, the
// same namespacing as the OpenCode session. It never contains a key secret.
func commandCodeSession(ctx *schemas.BifrostContext) string {
	value := time.Now().UTC().Format("20060102")
	if sessionID, ok := ctx.Value(schemas.BifrostContextKeySessionID).(string); ok && isSafeCommandCodeSessionValue(sessionID) {
		value = sessionID
	}
	if grant := ctx.Grant(); grant != nil {
		if identity := grant.Identity(); identity != nil {
			if virtualKey := identity.VirtualKey(); virtualKey != nil && isSafeCommandCodeSessionValue(strings.TrimSpace(virtualKey.ID)) {
				value = strings.TrimSpace(virtualKey.ID) + ":" + value
			}
		}
	}
	return value
}

// isSafeCommandCodeSessionValue reports whether value is printable ASCII of
// 1..256 bytes, the charset Command Code accepts and a safe HTTP header value.
func isSafeCommandCodeSessionValue(value string) bool {
	if len(value) == 0 || len(value) > 256 {
		return false
	}
	for i := 0; i < len(value); i++ {
		if value[i] < 0x20 || value[i] >= 0x7f {
			return false
		}
	}
	return true
}
