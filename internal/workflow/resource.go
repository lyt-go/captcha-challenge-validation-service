package workflow

import (
	"errors"

	"captcha/internal/runtimeflow"
)

func ProcessTargets(pool *runtimeflow.LeasePool, targets []string, process func(string) error) error {
	for _, target := range targets {
		err := func() (result error) {
			lease, err := pool.Acquire()
			if err != nil {
				return err
			}
			defer func() { result = errors.Join(result, lease.Close()) }()
			return process(target)
		}()
		if err != nil {
			return err
		}
	}
	return nil
}
