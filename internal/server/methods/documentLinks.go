package methods

import (
	"context"

	"go.lsp.dev/protocol"

	languageservice "github.com/CircleCI-Public/circleci-yaml-language-server/internal/services"
)

func (methods *Methods) DocumentLink(
	_ context.Context, params *protocol.DocumentLinkParams,
) ([]protocol.DocumentLink, error) {
	columns := methods.columns().of(params.TextDocument.URI)
	links, err := languageservice.DocumentLinks(*params, methods.Cache, methods.Settings())
	for i := range links {
		links[i].Range = columns.RangeToUTF16(links[i].Range)
	}
	return links, err
}
