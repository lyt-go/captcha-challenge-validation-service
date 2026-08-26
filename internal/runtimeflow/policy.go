package runtimeflow

type Validator interface {
	Validate(string) error
}

type RuleValidator struct{}

func (v *RuleValidator) Validate(string) error {
	if v == nil {
		panic("nil rule validator")
	}
	return nil
}

func OptionalValidator(enabled bool) Validator {
	if !enabled {
		var validator *RuleValidator
		return validator
	}
	return &RuleValidator{}
}
