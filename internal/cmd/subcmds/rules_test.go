package subcmds_test

import (
	"testing"

	"github.com/yoheimuta/protolint/internal/cmd/subcmds"
	"github.com/yoheimuta/protolint/internal/linter/config"
	"github.com/yoheimuta/protolint/linter/autodisable"
	"github.com/yoheimuta/protolint/linter/rule"
)

func TestNewAllRules_Severity(t *testing.T) {
	var option config.RulesOption
	option.EnumNamesUpperCamelCase.Severity = rule.SeverityWarning
	option.EnumFieldNamesUpperSnakeCase.Severity = rule.SeverityNote

	rs, err := subcmds.NewAllRules(option, false, autodisable.Noop, false, nil)
	if err != nil {
		t.Fatal(err)
	}

	want := map[string]rule.Severity{
		"ENUM_NAMES_UPPER_CAMEL_CASE":       rule.SeverityWarning,
		"ENUM_FIELD_NAMES_UPPER_SNAKE_CASE": rule.SeverityNote,
		"MESSAGE_NAMES_UPPER_CAMEL_CASE":    rule.SeverityError,
	}
	for _, r := range rs {
		w, ok := want[r.ID()]
		if !ok {
			continue
		}
		if got := r.Severity(); got != w {
			t.Errorf("%s: got severity %q, want %q", r.ID(), got, w)
		}
		delete(want, r.ID())
	}
	for id := range want {
		t.Errorf("rule %s was not created", id)
	}
}
