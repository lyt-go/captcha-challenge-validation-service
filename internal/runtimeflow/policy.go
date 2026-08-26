package runtimeflow

type Validator interface {
	Validate(string) error
}

type RuleValidator struct{}

func (v *RuleValidator) Validate(string) error { return nil }

func OptionalValidator(enabled bool) Validator {
	if !enabled {
		return nil
	}
	return &RuleValidator{}
}
