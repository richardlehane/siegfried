package wikidata

import (
	"testing"
)

func TestValidateAndReturnOffset(t *testing.T) {
	for _, test := range []struct {
		name, input, nodeType string
		result                int
		lintingResult         linting
	}{
		{"simple", "2", "", 2, nle},
		{"bnode", "2", "bnode", 0, offWDE03},
		{"invalid", "invalidInteger", "", 0, offWDE02},
		{"negative", "-1", "", 0, offWDE04},
		{"empty", "", "", 0, nle},
	} {
		t.Run(test.name, func(t *testing.T) {
			value, linting := validateAndReturnOffset(test.input, test.nodeType)
			if value != test.result {
				t.Errorf("value = %d, want %d", value, test.result)
			}
			if linting != test.lintingResult {
				t.Errorf("linting = %d, want %d", linting, test.lintingResult)
			}
		})
	}
}
