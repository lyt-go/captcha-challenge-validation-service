package workflow

import "captcha/internal/runtimeflow"

type PolicyGate struct {
	validator runtimeflow.Validator
	labels    map[string]int
}

func NewPolicyGate(validator runtimeflow.Validator) *PolicyGate {
	return &PolicyGate{validator: validator, labels: make(map[string]int)}
}

func (g *PolicyGate) Check(target string) error {
	if g.validator != nil {
		if err := g.validator.Validate(target); err != nil {
			return err
		}
	}
	g.labels["checked"]++
	return nil
}

func (g *PolicyGate) Checked() int { return g.labels["checked"] }
