package methods

import (
	"context"

	"go.lsp.dev/protocol"

	languageservice "github.com/CircleCI-Public/circleci-yaml-language-server/internal/services"
)

func (methods *Methods) PrepareRename(_ context.Context, params *protocol.PrepareRenameParams) (protocol.PrepareRenameResult, error) {
	columns := methods.columns().of(params.TextDocument.URI)
	params.Position = columns.ToBytes(params.Position)
	placeholder, err := languageservice.PrepareRename(*params, methods.Cache, methods.Settings())
	if placeholder == nil || err != nil {
		return nil, err
	}
	placeholder.Range = columns.RangeToUTF16(placeholder.Range)
	return placeholder, nil
}

func (methods *Methods) Rename(_ context.Context, params *protocol.RenameParams) (*protocol.WorkspaceEdit, error) {
	columns := methods.columns()
	params.Position = columns.of(params.TextDocument.URI).ToBytes(params.Position)
	edit, err := languageservice.Rename(*params, methods.Cache, methods.Settings())
	return columns.workspaceEdit(edit), err
}
