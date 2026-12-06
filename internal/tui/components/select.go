package components

import (
	"errors"
	"slices"

	"atomicgo.dev/keyboard/keys"
	"github.com/pterm/pterm"
)

func SingleSelect[T any](options []T, enableFilter bool, label func(T) string) (T, error) {
	var null T
	if len(options) == 0 {
		return null, errors.New("no options to select from")
	}

	labels := make([]string, len(options))
	for i, o := range options {
		labels[i] = label(o)
	}

	selectInput := pterm.DefaultInteractiveSelect.
		WithOptions(labels).
		WithFilter(enableFilter).
		WithMaxHeight(35)

	selected, err := selectInput.Show()
	if err != nil {
		return null, err
	}

	index := slices.Index(labels, selected)
	if index < 0 {
		return null, errors.New("selected option not found")
	}
	return options[index], nil
}

func MultiSelect[T any](options []T, enableFilter bool, label func(T) string) ([]T, error) {
	if len(options) == 0 {
		return nil, errors.New("no options to select from")
	}

	labels := make([]string, len(options))
	for i, o := range options {
		labels[i] = label(o)
	}

	selectedLabels, err := pterm.DefaultInteractiveMultiselect.
		WithOptions(labels).
		WithFilter(enableFilter).
		WithMaxHeight(35).
		WithKeyConfirm(keys.Enter).
		WithKeySelect(keys.Tab).
		Show()
	if err != nil {
		return nil, err
	}

	selected := make([]T, 0, len(selectedLabels))
	for _, l := range selectedLabels {
		idx := slices.Index(labels, l)
		if idx < 0 {
			continue
		}
		selected = append(selected, options[idx])
	}

	return selected, nil
}
