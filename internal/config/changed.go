package config

import (
	"fmt"
	"reflect"
	"slices"

	"github.com/y3owk1n/neru/v2/internal/domain"
)

// ChangedOption is one option whose written value differs from the default.
type ChangedOption struct {
	Name string
	// Value is safe to post in public. It is the value of a bool, a number or
	// one of Neru's own words, the size of a table or list, and empty for
	// anything else.
	Value string
}

// publicWords are the option words Neru defines. A string is public only when it
// is one of them. The option it is set on is not enough to go by, since
// validation skips a disabled mode.
func publicWords() []string {
	return slices.Concat(HintPlacements(), SearchInputPositions(), []string{
		domain.StrategyAXTree, domain.StrategyVision,
		domain.StrategyContour, domain.StrategySegment,
		domain.SegmentTargetsWords, domain.SegmentTargetsPhrases, domain.SegmentTargetsControls,
		domain.CaptureScopeWindow, domain.CaptureScopeScreen,
		domain.CaptureScopeFocusedScreen,
		domain.LabelDirectionNormal, domain.LabelDirectionReverse,
		domain.LabelAlternationNone, domain.LabelAlternationHalves,
	})
}

// ChangedOptions lists the options in written that differ from this platform's
// defaults, in config order. written is [LoadResult.Written].
func ChangedOptions(written *Config) []ChangedOption {
	return changedInTable(
		nil, "",
		reflect.ValueOf(written).Elem(),
		reflect.ValueOf(DefaultConfigForDecoding()).Elem(),
	)
}

func changedInTable(
	changed []ChangedOption, prefix string, written, base reflect.Value,
) []ChangedOption {
	for index := range written.NumField() {
		key, _, isKey := TOMLKey(written.Type().Field(index))
		if !isKey {
			continue
		}

		value, fallback := written.Field(index), base.Field(index)
		if reflect.DeepEqual(value.Interface(), fallback.Interface()) {
			continue
		}

		name := prefix + key

		switch {
		case value.Type() == hotkeysCfgType:
			value = value.FieldByName("Bindings")
		case value.Kind() == reflect.Struct && value.Type() != colorType:
			changed = changedInTable(changed, name+".", value, fallback)

			continue
		}

		changed = append(changed, ChangedOption{Name: name, Value: publicValue(value)})
	}

	return changed
}

func publicValue(value reflect.Value) string {
	if value.Kind() == reflect.Pointer && !value.IsNil() {
		value = value.Elem()
	}

	switch value.Kind() { //nolint:exhaustive // the rest are hidden below
	case reflect.Bool, reflect.Int, reflect.Int64, reflect.Float64:
		return fmt.Sprint(value.Interface())
	case reflect.Map, reflect.Slice:
		return fmt.Sprintf("%d set", value.Len())
	case reflect.String:
		if slices.Contains(publicWords(), value.String()) {
			return value.String()
		}
	}

	return ""
}
