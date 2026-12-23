package config

import (
	"os"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// Probe only, never for upstream: what stops docs/config.example.yaml from
// loading, one obstacle at a time.
func TestProbe_ExampleConfigLoad(t *testing.T) {
	data, err := os.ReadFile("../../docs/config.example.yaml")
	require.NoError(t, err)
	text := string(data)

	load := func(step, s string) error {
		_, err := LoadConfigFromReader(strings.NewReader(s))
		t.Logf("PROBE %-34s -> %v", step, err)
		return err
	}
	sub := func(s, old, repl string) string {
		require.Equal(t, 1, strings.Count(s, old), "%q", old)
		return strings.Replace(s, old, repl, 1)
	}

	for _, name := range []string{"API_KEY_1", "API_KEY_2", "OPENROUTER_API_KEY"} {
		require.NoError(t, os.Unsetenv(name))
	}
	load("0 as shipped", text)
	for _, name := range []string{"API_KEY_1", "API_KEY_2", "OPENROUTER_API_KEY"} {
		t.Setenv(name, "x")
	}
	t.Setenv("HOME", "/home/x")
	load("1 + env vars set", text)

	text = sub(text, "    cmd: some-upstream-server\n", "    cmd: some-upstream-server ${PORT}\n")
	load("1b + PORT in unlisted-model cmd", text)

	start := strings.Index(text, "\n  tailcat-peer:\n")
	end := strings.Index(text, "\n  openrouter:\n")
	require.True(t, start > 0 && end > start)
	text = text[:start] + text[end:]
	load("2 + tailcat-peer removed", text)

	text = sub(text, "          members:\n            - \"llama\"\n", "          members:\n            - \"unlisted-model\"\n")
	load("3 + group1 llama replaced", text)

	var models strings.Builder
	for _, id := range []string{"qwen-unlisted", "modelA", "modelB", "forever-modelA", "forever-modelB", "forever-modelc"} {
		models.WriteString("  \"" + id + "\":\n    cmd: server --port ${PORT}\n")
	}
	text = sub(text, "\nmodels:\n", "\nmodels:\n"+models.String())
	load("4 + the undefined models defined", text)

	models.Reset()
	for _, id := range []string{"A", "B", "C", "D"} {
		models.WriteString("  \"" + id + "\":\n    cmd: server --port ${PORT}\n")
	}
	text = sub(text, "\nmodels:\n", "\nmodels:\n"+models.String())
	newLine := load("5 + fifo A-D, docker-llama", text)

	old := sub(text, "    preload:\n      - \"docker-llama\"\n", "    preload:\n      - \"llama\"\n")
	oldLine := load("6 same, preload llama (old line)", old)

	withModel := sub(old, "\nmodels:\n", "\nmodels:\n  \"llama\":\n    cmd: server --port ${PORT}\n")
	load("7 same, a model named llama", withModel)

	last := load("8 + tailcat.models model_a removed", sub(text, "  models:\n    - model_a\n    - llama-swap-peer/model_a\n", "  models:\n    - llama-swap-peer/model_a\n"))

	assert.NoError(t, last)
	assert.NotContains(t, newLine.Error(), "preload")
	assert.ErrorContains(t, oldLine, `hooks.on_startup.preload references unknown model "llama"`)
}
