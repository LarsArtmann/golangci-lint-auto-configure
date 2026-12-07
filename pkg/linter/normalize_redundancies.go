package linter

import (
	"github.com/larsartmann/golangci-lint-auto-configure/pkg/constants"
	"github.com/larsartmann/golangci-lint-auto-configure/pkg/types"
)

// RemoveRedundancies drops linters and formatters superseded by an enabled
// counterpart (the RedundancyRelations table: lll dies with golines, gofmt
// dies with gofumpt). Pure.
func RemoveRedundancies(observed *types.Config, desiredFormatters []types.FormatterName) (*types.Config, []Change) {
	normalized := observed.Clone()

	changes := make([]Change, 0, 2)

	formatters := types.NewSet(desiredFormatters...)
	for _, name := range normalized.Formatters.Enable {
		formatters.Add(name)
	}

	for _, relation := range constants.RedundancyRelations {
		if !formatters.Contains(relation.Superseder) {
			continue
		}

		changes = append(changes, removeRedundantEntry(normalized, relation)...)
	}

	if len(changes) == 0 {
		return observed, nil
	}

	return normalized, changes
}

// removeRedundantEntry drops one superseded entry from the list its relation
// kind names, reporting the removal as a change.
func removeRedundantEntry(normalized *types.Config, relation constants.RedundancyRelation) []Change {
	if relation.Kind == constants.RedundancyLinter {
		if !containsLinterName(toStrings(normalized.Linters.Enable), string(relation.Superseded)) {
			return nil
		}

		normalized.Linters.Enable = removeName(normalized.Linters.Enable, relation.Superseded)

		return []Change{{
			Path: PathLintersEnable, Element: string(relation.Superseded), Kind: ChangeRemove,
			From:   string(relation.Superseded),
			Reason: relation.Reason,
		}}
	}

	superseded := types.FormatterName(relation.Superseded)
	if !containsFormatterName(normalized.Formatters.Enable, superseded) {
		return nil
	}

	normalized.Formatters.Enable = removeFormatterName(normalized.Formatters.Enable, superseded)

	return []Change{{
		Path: PathFormattersEnable, Element: string(superseded), Kind: ChangeRemove,
		From:   string(superseded),
		Reason: relation.Reason,
	}}
}
