package runtimeflow

type ChallengePayload struct {
	Target []byte
}

type PayloadDecoder struct {
	scratch []byte
}

// Decode parses input into a ChallengePayload. The returned payload owns an
// independent copy of the target bytes: the decoder's reusable scratch buffer
// is never shared with the caller, so a later Decode cannot mutate a payload
// that is still awaiting delayed consumption (e.g. by an async recorder).
// This keeps the data of concurrent requests isolated from one another.
func (d *PayloadDecoder) Decode(input []byte) ChallengePayload {
	d.scratch = append(d.scratch[:0], input...)
	target := make([]byte, len(d.scratch))
	copy(target, d.scratch)
	return ChallengePayload{Target: target}
}
