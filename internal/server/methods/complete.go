package methods

import (
	"context"

	"go.lsp.dev/protocol"

	languageservice "github.com/CircleCI-Public/circleci-yaml-language-server/internal/services"
)

func (methods *Methods) Completion(ctx context.Context, params *protocol.CompletionParams) (protocol.CompletionResult, error) {
	columns := methods.columns()
	document := params.TextDocument.URI
	params.Position = columns.of(document).ToBytes(params.Position)
	res, err := languageservice.Complete(ctx, *params, methods.Cache, methods.Settings())
	go (func() {
		methods.SendTelemetryEvent(TelemetryEvent{
			Action: "autocompleted",
			Properties: map[string]interface{}{
				"filename": params.TextDocument.URI.FsPath(),
			},
			TriggerType: "frontend_interaction",
			Object:      "lsp",
		})
	})()

	if err != nil {
		return nil, err
	}

	res = columns.completions(document, res)
	return &res, nil
}
