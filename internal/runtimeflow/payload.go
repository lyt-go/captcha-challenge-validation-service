package runtimeflow

type ChallengePayload struct {
	Target []byte
}

type PayloadDecoder struct {
	scratch []byte
}

func (d *PayloadDecoder) Decode(input []byte) ChallengePayload {
	d.scratch = append(d.scratch[:0], input...)
	return ChallengePayload{Target: d.scratch}
}
