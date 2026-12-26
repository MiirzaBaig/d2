package d2cli

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/d2lang/util-go/xmain"
	"github.com/d2lang/util-go/xos"
)

func TestCLIThemeNames(t *testing.T) {
	const source = "vars: {d2-config: {theme: 6; dark-theme: 201}}\na -> b"
	want, err := imageCLI(t, t.TempDir(), source, "--theme=300", "--dark-theme=200", "-")
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name string
		env  []string
		args []string
	}{
		{"names from environment", []string{"D2_THEME=Terminal", "D2_DARK_THEME=Dark Mauve"}, nil},
		{"flags override environment", []string{"D2_THEME=Origami", "D2_DARK_THEME=Dark Flagship Terrastruct"}, []string{"-t", "terminal", "--dark-theme=dark-mauve"}},
		{"prefixed numeric flags", nil, []string{"-t", "0454", "--dark-theme=0xc8"}},
		{"zero-padded decimal environment", []string{"D2_THEME=0300", "D2_DARK_THEME=0200"}, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := imageCLIWithEnv(t, t.TempDir(), source, tc.env, append(tc.args, "-")...)
			if err != nil {
				t.Fatal(err)
			}
			if !bytes.Equal(got, want) {
				t.Fatal("rendered SVG differs from --theme=300 --dark-theme=200")
			}
		})
	}
}

func TestPlayThemeName(t *testing.T) {
	dir := t.TempDir()
	input := filepath.Join(dir, "input.d2")
	if err := os.WriteFile(input, []byte("a"), 0o600); err != nil {
		t.Fatal(err)
	}
	var stderr bytes.Buffer
	state := &xmain.TestState{
		Run:    Run,
		PWD:    dir,
		Env:    xos.NewEnv([]string{"BROWSER=0"}),
		Args:   []string{"d2", "play", "--theme=Terminal", input},
		Stderr: &stderr,
	}
	state.Start(t, t.Context())
	defer state.Cleanup(t)
	if err := state.Wait(t.Context()); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(stderr.String(), "&theme=300&") {
		t.Fatalf("expected the numeric theme ID in the playground URL, got %s", stderr.String())
	}
}

func TestCLIThemeOverrides(t *testing.T) {
	const config = "vars: {d2-config: {theme-overrides: %s; dark-theme-overrides: %s}}\na -> b"
	const light, dark = `{B1: "#111111"; N7: "#222222"}`, `{B1: "#333333"}`
	for _, tc := range []struct {
		name      string
		env, args []string
		wantLight string
		wantDark  string
	}{
		{"flag replaces the light map", nil, []string{"--theme-overrides=light.json"}, `{B1: "#C86830"}`, dark},
		{"environment", []string{"D2_THEME_OVERRIDES=env.json"}, nil, `{B1: "#00AA00"}`, dark},
		{"flag overrides environment", []string{"D2_THEME_OVERRIDES=env.json"}, []string{"--theme-overrides=light.json"}, `{B1: "#C86830"}`, dark},
		{"dark flag keeps the light map", nil, []string{"--dark-theme-overrides=dark.json"}, light, `{B1: "#0F0F23"}`},
		{"dark environment", []string{"D2_DARK_THEME_OVERRIDES=dark.json"}, nil, light, `{B1: "#0F0F23"}`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			for name, palette := range map[string]string{
				"light.json": `{"B1": "#C86830"}`,
				"env.json":   `{"B1": "#00AA00"}`,
				"dark.json":  `{"b1": "#0F0F23"}`,
			} {
				if err := os.WriteFile(filepath.Join(dir, name), []byte(palette), 0o600); err != nil {
					t.Fatal(err)
				}
			}
			want, err := imageCLI(t, dir, fmt.Sprintf(config, tc.wantLight, tc.wantDark), "--dark-theme=200", "-")
			if err != nil {
				t.Fatal(err)
			}
			got, err := imageCLIWithEnv(t, dir, fmt.Sprintf(config, light, dark), tc.env, append(tc.args, "--dark-theme=200", "-")...)
			if err != nil {
				t.Fatal(err)
			}
			if !bytes.Equal(got, want) {
				t.Fatalf("rendered SVG differs from theme-overrides: %s and dark-theme-overrides: %s", tc.wantLight, tc.wantDark)
			}
		})
	}
}

func TestCLIThemeOverridesErrors(t *testing.T) {
	for palette, want := range map[string]string{
		`{"X9": "red"}`:    `"X9" is not a valid theme code`,
		`{"B1": "potato"}`: `expected "B1" to be a valid named color`,
		`null`:             "must be a JSON object",
		`["B1"]`:           "must be a JSON object",
	} {
		dir := t.TempDir()
		if err := os.WriteFile(filepath.Join(dir, "palette.json"), []byte(palette), 0o600); err != nil {
			t.Fatal(err)
		}
		_, err := imageCLI(t, dir, "a", "--theme-overrides=palette.json", "-")
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Fatalf("palette %s: got error %v, want %q", palette, err, want)
		}
	}
}
