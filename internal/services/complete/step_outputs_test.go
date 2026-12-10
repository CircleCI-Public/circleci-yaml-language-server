package complete

import (
	"slices"
	"strings"
	"testing"

	"go.lsp.dev/protocol"
	"gotest.tools/v3/assert"
	"gotest.tools/v3/assert/cmp"

	"github.com/CircleCI-Public/circleci-yaml-language-server/internal/cache"
	"github.com/CircleCI-Public/circleci-yaml-language-server/internal/testing/fakes"
	"github.com/CircleCI-Public/circleci-yaml-language-server/internal/testing/testHelpers"
)

func TestCompleteStepOutputs(t *testing.T) {
	fake := fakes.NewCircleCI(t)
	fake.AddFunction("fn-build", "github.com/circleci-functions/build", "Build an image.",
		fakes.FunctionVersion{ID: "ver-build", Version: "v0.1.0", Descriptor: map[string]any{
			"name": "build",
			"outputs": []map[string]any{
				{"name": "digest", "type": "string", "description": "Digest of the pushed image.", "secret": true},
				{"name": "tags", "type": "list"},
				{"name": "image-ref", "type": "string"},
				{"name": "no-type"},
				{"type": "string"},
			},
		}},
	)
	fake.AddFunction("fn-plain", "github.com/circleci-functions/plain", "Does something.",
		fakes.FunctionVersion{ID: "ver-plain", Version: "v0.1.0", Descriptor: map[string]any{"name": "plain"}},
	)
	settings := testHelpers.SettingsForHost(fake.URL())

	const marker = "§"
	complete := func(t *testing.T, steps string) []protocol.CompletionItem {
		t.Helper()
		config := `version: 2.1

functions:
  build: github.com/circleci-functions/build@v0.1.0
  plain: github.com/circleci-functions/plain@v0.1.0

jobs:
  deploy:
    docker:
      - image: cimg/base:stable
    steps:
      - build:
          id: image
      - plain:
          id: other
      - build
` + steps + `
workflows:
  main:
    jobs:
      - deploy
`
		before, after, found := strings.Cut(config, marker)
		assert.Assert(t, found, "no cursor")
		lines := strings.Split(before, "\n")
		pos := protocol.Position{Line: uint32(len(lines) - 1), Character: uint32(len(lines[len(lines)-1]))}
		return completionItemsWith(t, settings, cache.New(), before+after, pos)
	}
	labels := func(items []protocol.CompletionItem) []string {
		got := []string{}
		for _, item := range items {
			got = append(got, item.Label)
		}
		return got
	}
	textEdit := func(t *testing.T, item protocol.CompletionItem) *protocol.TextEdit {
		t.Helper()
		edit, ok := item.TextEdit.(*protocol.TextEdit)
		assert.Assert(t, ok, "%q has no text edit", item.Label)
		return edit
	}
	lineAfterAccepting := func(t *testing.T, steps, label string) string {
		t.Helper()
		items := complete(t, steps)
		item := findItem(t, items, label)
		edit := textEdit(t, item)
		assert.Assert(t, edit.Range.Start.Line == edit.Range.End.Line, "the edit spans lines")

		lines := strings.Split(steps, "\n")
		i := slices.IndexFunc(lines, func(line string) bool { return strings.Contains(line, marker) })
		line := strings.Replace(lines[i], marker, "", 1)
		return line[:edit.Range.Start.Character] + edit.NewText + line[edit.Range.End.Character:]
	}

	places := []struct {
		name  string
		steps string
	}{
		{
			name:  "a function step's with value",
			steps: "      - build:\n          with:\n            tag: ${{ steps.§\n",
		},
		{
			name:  "a run step's command",
			steps: "      - run: echo ${{ steps.§\n",
		},
		{
			name:  "a run step's multi-line command",
			steps: "      - run:\n          command: |\n            echo hi\n            echo ${{ steps.§\n",
		},
		{
			name:  "a save_cache key",
			steps: "      - save_cache:\n          key: v1-${{ steps.§\n          paths: [a]\n",
		},
		{
			name:  "a restore_cache key",
			steps: "      - restore_cache:\n          key: v1-${{ steps.§\n",
		},
		{
			name:  "a restore_cache key in a list",
			steps: "      - restore_cache:\n          keys:\n            - v1-${{ steps.§\n            - v2\n",
		},
		{
			name:  "a restore_cache key in a list at the same indent as keys",
			steps: "      - restore_cache:\n          keys:\n          - v1\n          - v2-${{ steps.§\n",
		},
	}
	for _, place := range places {
		t.Run("the ids of earlier function steps are offered in "+place.name, func(t *testing.T) {
			items := complete(t, place.steps)
			assert.Check(t, cmp.DeepEqual(labels(items), []string{"image", "other"}))
			image := findItem(t, items, "image")
			assert.Check(t, cmp.Equal(image.Detail, protocol.NewOptional("build")))
			edit := textEdit(t, image)
			assert.Check(t, cmp.Equal(edit.NewText, "image.outputs."))
		})
	}

	t.Run("an id being written is offered the ids", func(t *testing.T) {
		items := complete(t, "      - run: echo ${{ steps.im§\n")
		assert.Check(t, cmp.DeepEqual(labels(items), []string{"image", "other"}))
	})

	t.Run("a function step is offered the ids of the steps before it, not its own", func(t *testing.T) {
		items := complete(t, "      - build:\n          id: later\n          with:\n            tag: ${{ steps.§\n      - plain:\n          id: after\n")
		assert.Check(t, cmp.DeepEqual(labels(items), []string{"image", "other"}))
	})

	t.Run("a function's output names are offered with their type and description", func(t *testing.T) {
		items := complete(t, "      - run: echo ${{ steps.image.outputs.§\n")
		assert.Check(t, cmp.DeepEqual(labels(items), []string{"digest", "tags", "image-ref"}))

		digest := findItem(t, items, "digest")
		assert.Check(t, cmp.Equal(digest.Kind, protocol.CompletionItemKindVariable))
		assert.Check(t, cmp.Equal(digest.Detail, protocol.NewOptional("string, secret")))
		edit := textEdit(t, digest)
		assert.Check(t, cmp.Equal(edit.NewText, "digest }}"))
		assert.Check(t, cmp.DeepEqual(digest.Documentation,
			&protocol.MarkupContent{Kind: protocol.MarkupKindMarkdown, Value: "Digest of the pushed image."}))

		tags := findItem(t, items, "tags")
		assert.Check(t, cmp.Equal(tags.Detail, protocol.NewOptional("list")))
		assert.Check(t, cmp.Nil(tags.Documentation))
	})

	t.Run("an output name being written is offered the names", func(t *testing.T) {
		items := complete(t, "      - run: echo ${{ steps.image.outputs.di§\n")
		assert.Check(t, cmp.DeepEqual(labels(items), []string{"digest", "tags", "image-ref"}))
	})

	t.Run("a reference already closed isn't closed again", func(t *testing.T) {
		items := complete(t, "      - run: echo ${{ steps.image.outputs.§ }}\n")
		digest := findItem(t, items, "digest")
		edit := textEdit(t, digest)
		assert.Check(t, cmp.Equal(edit.NewText, "digest"))
	})

	t.Run("the reference is closed unless what follows the cursor closes it", func(t *testing.T) {
		tests := []struct {
			name   string
			rest   string
			insert string
		}{
			{
				name:   "nothing follows",
				insert: "digest }}",
			},
			{
				name:   "it is closed",
				rest:   " }}",
				insert: "digest",
			},
			{
				name:   "it is closed with no space",
				rest:   "}}",
				insert: "digest",
			},
			{
				name:   "the rest of the name is followed by the close",
				rest:   "est }}",
				insert: "digest",
			},
			{
				name:   "a template follows",
				rest:   " - {{ checksum \"go.sum\" }}",
				insert: "digest }}",
			},
			{
				name:   "another reference follows",
				rest:   " ${{ steps.image.outputs.tags[0] }}",
				insert: "digest }}",
			},
		}
		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				items := complete(t, "      - run: echo ${{ steps.image.outputs.§"+tt.rest+"\n")
				digest := findItem(t, items, "digest")
				edit := textEdit(t, digest)
				assert.Check(t, cmp.Equal(edit.NewText, tt.insert))
			})
		}
	})

	t.Run("accepting an item replaces the whole name it is written over", func(t *testing.T) {
		tests := []struct {
			name  string
			steps string
			label string
			want  string
		}{
			{
				name:  "an id with a dash in it",
				steps: "      - build:\n          id: build-image\n      - run: echo ${{ steps.build-im§\n",
				label: "build-image",
				want:  "      - run: echo ${{ steps.build-image.outputs.",
			},
			{
				name:  "an output name with a dash in it",
				steps: "      - run: echo ${{ steps.image.outputs.image-r§\n",
				label: "image-ref",
				want:  "      - run: echo ${{ steps.image.outputs.image-ref }}",
			},
			{
				name:  "an id with the rest of it after the cursor",
				steps: "      - build:\n          id: build-image\n      - run: echo ${{ steps.build-§ima\n",
				label: "build-image",
				want:  "      - run: echo ${{ steps.build-image.outputs.",
			},
			{
				name:  "an id in a reference that goes on to its outputs",
				steps: "      - build:\n          id: build-image\n      - run: echo ${{ steps.build-§image.outputs.digest }}\n",
				label: "build-image",
				want:  "      - run: echo ${{ steps.build-image.outputs.digest }}",
			},
			{
				name:  "an output name with the rest of it after the cursor",
				steps: "      - run: echo ${{ steps.image.outputs.di§est }}\n",
				label: "digest",
				want:  "      - run: echo ${{ steps.image.outputs.digest }}",
			},
			{
				name:  "an output name followed by an index",
				steps: "      - run: echo ${{ steps.image.outputs.ta§gs[0] }}\n",
				label: "tags",
				want:  "      - run: echo ${{ steps.image.outputs.tags[0] }}",
			},
			{
				name:  "an output name followed by another reference",
				steps: "      - run: echo ${{ steps.image.outputs.dig§ ${{ steps.image.outputs.tags[0] }}\n",
				label: "digest",
				want:  "      - run: echo ${{ steps.image.outputs.digest }} ${{ steps.image.outputs.tags[0] }}",
			},
		}
		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				got := lineAfterAccepting(t, tt.steps, tt.label)
				assert.Check(t, cmp.Equal(got, tt.want))
			})
		}
	})

	t.Run("nothing is offered", func(t *testing.T) {
		tests := []struct {
			name  string
			steps string
		}{
			{
				name:  "for a function that declares no outputs",
				steps: "      - run: echo ${{ steps.other.outputs.§\n",
			},
			{
				name:  "for an id that isn't a step before",
				steps: "      - run: echo ${{ steps.nope.outputs.§\n",
			},
			{
				name:  "for the id of a step after",
				steps: "      - run: echo ${{ steps.after.outputs.§\n      - plain:\n          id: after\n",
			},
			{
				name:  "in a run step's environment",
				steps: "      - run:\n          command: echo\n          environment:\n            DIGEST: ${{ steps.§\n",
			},
			{
				name:  "in a function step's id",
				steps: "      - build:\n          id: ${{ steps.§\n",
			},
			{
				name:  "in a save_cache keys",
				steps: "      - save_cache:\n          keys:\n            - v1-${{ steps.§\n          paths: [a]\n",
			},
			{
				name:  "in a save_cache keys on one line",
				steps: "      - save_cache:\n          keys: v1-${{ steps.§\n          paths: [a]\n",
			},
			{
				name:  "in a restore_cache path",
				steps: "      - restore_cache:\n          paths:\n            - ${{ steps.§\n",
			},
			{
				name:  "in a save_cache path",
				steps: "      - save_cache:\n          key: v1\n          paths:\n            - ${{ steps.§\n",
			},
			{
				name:  "in a reference to another kind of value",
				steps: "      - run: echo ${{ github.§\n",
			},
			{
				name:  "in a job's key after a save_cache that ends its steps",
				steps: "      - save_cache:\n          key: v1\n          paths: [a]\n    environment:\n      key: ${{ steps.§\n",
			},
		}
		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				items := complete(t, tt.steps)
				assert.Check(t, cmp.DeepEqual(labels(items), []string{}))
			})
		}
	})
}
