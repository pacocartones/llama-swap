package config

import (
	"os"
	"regexp"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

// Probe: loads each yaml block of the macros guide as written.
func TestConfig_MacrosGuideExamplesLoad(t *testing.T) {
	t.Setenv("MODEL_DIR", "/models")
	t.Setenv("LLAMA_SWAP_KEY", "sk-test")
	data, err := os.ReadFile("../../docs/kb/guides/configuration/macros.md")
	assert.NoError(t, err)
	text := strings.ReplaceAll(string(data), "\r\n", "\n")
	blocks := regexp.MustCompile("(?s)```yaml\n(.*?)```").FindAllStringSubmatch(text, -1)
	if !assert.Len(t, blocks, 5) {
		return
	}
	var configs []Config
	for i, block := range blocks {
		source := block[1]
		if i == 3 {
			// an older excerpt with no cmd, not touched by this change
			_, err := LoadConfigFromReader(strings.NewReader(source))
			assert.ErrorContains(t, err, "proxy uses ${PORT} but cmd does not")
			source += "    cmd: llama-server --port ${PORT}\n"
		}
		config, err := LoadConfigFromReader(strings.NewReader(source))
		assert.NoError(t, err, "block %d:\n%s", i+1, block[1])
		configs = append(configs, config)
	}
	assert.Contains(t, configs[1].Models["big-context"].Cmd, "--ctx-size 32768")
	assert.Equal(t, "llama-server --port 5800 -m /models/a.gguf --ctx-size 32768 --cache-type-k q8_0",
		configs[2].Models["big-context"].Cmd)

	example := blocks[2][1]
	ctx := "      ctx: \"--ctx-size 32768\"\n"
	override := "      default_args: \"${ctx} ${kv_cache}\"      # replaces the global default_args\n"
	assert.Contains(t, example, ctx+override)
	_, err = LoadConfigFromReader(strings.NewReader(strings.Replace(example, ctx+override, override+ctx, 1)))
	assert.ErrorContains(t, err, "unknown macro '${ctx}'")

	first := "  default_args: \"--ctx-size 4096\"\n"
	second := "  kv_cache: \"--cache-type-k q8_0\"\n"
	assert.Contains(t, example, first+second)
	config, err := LoadConfigFromReader(strings.NewReader(strings.Replace(example, first+second, second+first, 1)))
	assert.NoError(t, err)
	assert.Equal(t, configs[2].Models["big-context"].Cmd, config.Models["big-context"].Cmd)
}
