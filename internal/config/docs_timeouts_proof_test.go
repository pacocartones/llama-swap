package config

import (
	"os"
	"testing"

	"gopkg.in/yaml.v3"
)

// Proof only (not for upstream): docs/config.example.yaml says the model
// `timeouts` block shows the defaults. Decode that block into a model and
// compare it with a model that sets no timeouts at all.
func TestDocsProof_ModelTimeoutsExampleShowsDefaults(t *testing.T) {
	data, err := os.ReadFile("../../docs/config.example.yaml")
	if err != nil {
		t.Fatal(err)
	}
	var doc struct {
		Models map[string]yaml.Node `yaml:"models"`
	}
	if err := yaml.Unmarshal(data, &doc); err != nil {
		t.Fatal(err)
	}

	var defaults ModelConfig
	if err := yaml.Unmarshal([]byte("cmd: x\n"), &defaults); err != nil {
		t.Fatal(err)
	}

	found := 0
	for name, node := range doc.Models {
		var raw map[string]yaml.Node
		if err := node.Decode(&raw); err != nil {
			t.Fatal(err)
		}
		tn, ok := raw["timeouts"]
		if !ok {
			continue
		}
		found++
		var m ModelConfig
		if err := yaml.Unmarshal([]byte("cmd: x\n"), &m); err != nil {
			t.Fatal(err)
		}
		if err := tn.Decode(&m.Timeouts); err != nil {
			t.Fatal(err)
		}
		if m.Timeouts != defaults.Timeouts {
			t.Errorf("model %q: example timeouts %+v, defaults %+v", name, m.Timeouts, defaults.Timeouts)
		}
	}
	if found == 0 {
		t.Fatal("no model with a timeouts block in docs/config.example.yaml")
	}
}
