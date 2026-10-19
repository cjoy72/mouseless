package config

import (
	"testing"
	"time"
)

func TestParseLayerTimeout(t *testing.T) {
	tests := []struct {
		name     string
		yamlStr  string
		expected time.Duration
	}{
		{
			name: "Integer timeout in ms",
			yamlStr: `
layers:
- name: mouse
  timeout: 2000
`,
			expected: 2000 * time.Millisecond,
		},
		{
			name: "Duration string with s",
			yamlStr: `
layers:
- name: mouse
  timeout: 2s
`,
			expected: 2 * time.Second,
		},
		{
			name: "Duration string with ms",
			yamlStr: `
layers:
- name: mouse
  timeout: 1500ms
`,
			expected: 1500 * time.Millisecond,
		},
		{
			name: "No timeout",
			yamlStr: `
layers:
- name: mouse
`,
			expected: 0,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			conf, err := ParseConfig([]byte(tc.yamlStr))
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if len(conf.Layers) != 1 {
				t.Fatalf("expected 1 layer, got %d", len(conf.Layers))
			}
			if conf.Layers[0].Timeout != tc.expected {
				t.Errorf("expected timeout %v, got %v", tc.expected, conf.Layers[0].Timeout)
			}
		})
	}
}
