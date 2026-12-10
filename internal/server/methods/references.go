package methods

import (
	"context"

	"go.lsp.dev/protocol"

	languageservice "github.com/CircleCI-Public/circleci-yaml-language-server/internal/services"
)

func (methods *Methods) References(ctx context.Context, params *protocol.ReferenceParams) ([]protocol.Location, error) {
	columns := methods.columns()
	params.Position = columns.of(params.TextDocument.URI).ToBytes(params.Position)
	locations, err := languageservice.References(ctx, *params, methods.Cache, methods.Settings())
	for i := range locations {
		locations[i] = columns.location(locations[i])
	}
	return locations, err
}
