package utils

import (
	"sync"

	schemas "github.com/maximhq/bifrost/core/schemas"
	"github.com/tiktoken-go/tokenizer"
)

// One o200k_base codec (a few MB of BPE ranks) is retained for the process lifetime;
// building it per request would reload the ranks on every count_tokens call.
var countTokensCodec = sync.OnceValues(func() (tokenizer.Codec, error) {
	return tokenizer.Get(tokenizer.O200kBase)
})

// CountTokensLocally estimates the input token count with the o200k_base tokenizer so
// every provider can answer count_tokens without a remote counting endpoint, which
// many providers do not implement (unsupported-operation errors or 404s).
func CountTokensLocally(providerName schemas.ModelProvider, request *schemas.BifrostResponsesRequest) (*schemas.BifrostCountTokensResponse, *schemas.BifrostError) {
	if request == nil {
		return nil, NewUnsupportedOperationError(schemas.CountTokensRequest, providerName)
	}
	body, err := MarshalSorted(request.Input)
	if err != nil {
		return nil, NewBifrostOperationError("failed to marshal count tokens input", err)
	}
	codec, err := countTokensCodec()
	if err != nil {
		return nil, NewBifrostOperationError("tokenizer unavailable", err)
	}
	count, err := codec.Count(string(body))
	if err != nil {
		return nil, NewBifrostOperationError("failed to count tokens", err)
	}
	totalTokens := count
	return &schemas.BifrostCountTokensResponse{
		Model:       request.Model,
		InputTokens: count,
		TotalTokens: &totalTokens,
		Object:      "response.input_tokens",
	}, nil
}