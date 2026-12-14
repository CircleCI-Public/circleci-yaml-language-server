package methods

import (
	"context"

	"go.lsp.dev/protocol"

	languageservice "github.com/CircleCI-Public/circleci-yaml-language-server/internal/services"
)

func (methods *Methods) DocumentHighlight(
	ctx context.Context, params *protocol.DocumentHighlightParams,
) ([]protocol.DocumentHighlight, error) {
	columns := methods.columns().of(params.TextDocument.URI)
	params.Position = columns.ToBytes(params.Position)
	highlights, err := languageservice.DocumentHighlight(ctx, *params, methods.Cache, methods.Settings())
	for i := range highlights {
		highlights[i].Range = columns.RangeToUTF16(highlights[i].Range)
	}
	return highlights, err
}
