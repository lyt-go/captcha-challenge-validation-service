package runtimeflow

type ChallengePayload struct {
	Target []byte
}

type PayloadDecoder struct {
	scratch []byte
}

func (d *PayloadDecoder) Decode(input []byte) ChallengePayload {
	d.scratch = append(d.scratch[:0], input...)
	target := append([]byte(nil), d.scratch...)
	return ChallengePayload{Target: target}
}
