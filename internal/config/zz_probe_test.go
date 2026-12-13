package config

import (
	"fmt"
	"runtime"
	"strings"
	"testing"
)

// Fork-only probe: logs what each config does, then fails so the log prints.
func TestProbe_ModelMacros(t *testing.T) {
	chain := func(n int) string {
		out := []string{`k0: x`}
		for i := 1; i <= n; i++ {
			out = append(out, fmt.Sprintf("k%d: \"${k%d}${k%d}\"", i, i-1, i-1))
		}
		return "{" + strings.Join(out, ", ") + "}"
	}
	cases := []struct{ name, global, model, extra string }{
		{"P1 indirect", `{tag: global, root: model}`, `{base: "${root}", tag: "${base}-level"}`, "cmd: echo ${tag}"},
		{"P1 direct", `{tag: global, root: model}`, `{tag: "${root}-level"}`, "cmd: echo ${tag}"},
		{"P1 direct, root declared first", `{root: model, tag: global}`, `{tag: "${root}-level"}`, "cmd: echo ${tag}"},
		{"MM1", `{tag: global}`, `{base: model, tag: "${base}-level"}`, "cmd: echo ${tag}"},
		{"root overridden after tag, globals tag root", `{tag: global, root: g}`, `{tag: "${root}-level", root: m}`, "cmd: echo ${tag}"},
		{"root overridden after tag, globals root tag", `{root: g, tag: global}`, `{tag: "${root}-level", root: m}`, "cmd: echo ${tag}"},
		{"global uses overridden", `{tag: global, msg: "value-${tag}"}`, `{tag: model-level}`, "cmd: echo ${msg}"},
		{"cycle override and global", `{tag: global, msg: "value-${tag}"}`, `{tag: "${msg}"}`, "cmd: echo ${tag}"},
		{"forward, model only", `{}`, `{a: "${b}", b: local}`, "cmd: echo ${a}"},
		{"forward through c", `{}`, `{a: "${b}", b: local, c: "${a}"}`, "cmd: echo ${c}"},
		{"forward from override", `{tag: global}`, `{tag: "${b}", b: local}`, "cmd: echo ${tag}"},
		{"forward between globals via override", `{tag: global, a: "${b}", b: x}`, `{tag: "${a}"}`, "cmd: echo ${tag}"},
		{"unused broken override", `{tag: global}`, `{tag: "${nope}"}`, "cmd: echo ok"},
		{"typed", `{tag: 1, root: 5, f: 0.7}`, `{flag: true, tag: "${root}", f: "${flag}"}`, "cmd: echo ok\n    metadata: {i: \"${tag}\", b: \"${f}\"}"},
		{"typed override", `{tag: 1}`, `{tag: 7}`, "cmd: echo ${tag}\n    metadata: {i: \"${tag}\"}"},
		{"MODEL_ID and PORT", `{tag: g, root: "${MODEL_ID}:${PORT}"}`, `{tag: "${root}"}`, "cmd: echo ${tag}"},
		{"setParamsByID key", `{tag: g, root: r}`, `{tag: "${root}-hi"}`, "cmd: echo ok\n    filters: {setParamsByID: {\"${MODEL_ID}:${tag}\": {x: \"${tag}\"}}}"},
		{"chain 20 unused", `{}`, chain(20), "cmd: echo ok"},
		{"chain 20 used", `{}`, chain(20), "cmd: echo ok\n    description: \"${k20}\""},
	}
	for _, c := range cases {
		content := "macros: " + c.global + "\nmodels:\n  test:\n    macros: " + c.model + "\n    proxy: http://localhost:8080\n    " + c.extra + "\n"
		var before, after runtime.MemStats
		runtime.ReadMemStats(&before)
		cfg, err := LoadConfigFromReader(strings.NewReader(content))
		runtime.ReadMemStats(&after)
		m := cfg.Models["test"]
		if err != nil {
			t.Logf("PROBE %s => ERROR %v", c.name, err)
			continue
		}
		t.Logf("PROBE %s => cmd=%q metadata=%#v byID=%v aliases=%v alloc=%dKiB", c.name, m.Cmd, m.Metadata, m.Filters.SetParamsByID, m.Aliases, (after.TotalAlloc-before.TotalAlloc)/1024)
	}
	t.Fatal("probe done")
}
