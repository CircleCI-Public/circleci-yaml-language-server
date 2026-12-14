package methods

import (
	"context"

	"go.lsp.dev/protocol"

	languageservice "github.com/CircleCI-Public/circleci-yaml-language-server/internal/services"
)

func (methods *Methods) Definition(ctx context.Context, params *protocol.DefinitionParams) (protocol.DefinitionResult, error) {
	settings := methods.Settings()
	columns := methods.columns()
	origin := columns.of(params.TextDocument.URI)
	params.Position = origin.ToBytes(params.Position)
	res, err := languageservice.Definition(ctx, *params, methods.Cache, settings)
	if err != nil {
		return nil, err
	}
	// Nothing found has always been answered with null; as a slice, even a
	// nil one would go out as [].
	if res == nil {
		return nil, nil
	}
	for i := range res {
		target := columns.of(res[i].URI)
		res[i].Origin = origin.RangeToUTF16(res[i].Origin)
		res[i].Range = target.RangeToUTF16(res[i].Range)
		res[i].NameRange = target.RangeToUTF16(res[i].NameRange)
	}

	// A link says which text it was found from. Without it, a client such as
	// IntelliJ takes a YAML key, a job's name in a workflow for one, to be
	// the declaration itself, and shows its usages instead of going to it.
	if settings.DefinitionLinks {
		links := make(protocol.DefinitionLinkSlice, 0, len(res))
		for _, link := range res {
			links = append(links, link.DefinitionLink())
		}
		return links, nil
	}

	locations := make(protocol.LocationSlice, 0, len(res))
	for _, link := range res {
		locations = append(locations, link.Location())
	}
	return locations, nil
}
