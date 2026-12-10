package methods

import (
	"context"

	"go.lsp.dev/protocol"

	languageservice "github.com/CircleCI-Public/circleci-yaml-language-server/internal/services"
)

func (methods *Methods) Hover(ctx context.Context, params *protocol.HoverParams) (*protocol.Hover, error) {
	columns := methods.columns().of(params.TextDocument.URI)
	params.Position = columns.ToBytes(params.Position)
	res, err := languageservice.Hover(ctx, *params, methods.Cache, methods.Settings())
	if err != nil {
		return nil, nil
	}
	if res.Range != nil {
		converted := columns.RangeToUTF16(*res.Range)
		res.Range = &converted
	}

	return &res, nil
}
