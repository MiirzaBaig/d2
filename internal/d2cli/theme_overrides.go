package d2cli

import (
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"os"
	"slices"

	"github.com/d2lang/util-go/xmain"

	"github.com/d2lang/d2/d2target"
	"github.com/d2lang/d2/internal/color"
)

// readThemeOverrides reads a JSON palette such as {"B1": "#C86830"}.
func readThemeOverrides(ms *xmain.State, flag, path string) (*d2target.ThemeOverrides, error) {
	if path == "" {
		return nil, nil
	}
	b, err := os.ReadFile(ms.AbsPath(path))
	if err != nil {
		return nil, fmt.Errorf("--%s: %w", flag, err)
	}
	var palette map[string]string
	err = json.Unmarshal(b, &palette)
	if err == nil && palette == nil {
		err = errors.New("got null")
	}
	if err != nil {
		return nil, fmt.Errorf("--%s: %s must be a JSON object of theme codes and colors: %w", flag, path, err)
	}
	var overrides d2target.ThemeOverrides
	for _, code := range slices.Sorted(maps.Keys(palette)) {
		value := palette[code]
		if !overrides.Set(code, value) {
			return nil, fmt.Errorf(`--%s: %s: "%s" is not a valid theme code`, flag, path, code)
		}
		if !color.ValidThemeColor(value) {
			return nil, fmt.Errorf(`--%s: %s: expected "%s" to be a valid named color ("orange") or a hex code ("#f0ff3a")`, flag, path, code)
		}
	}
	return &overrides, nil
}
