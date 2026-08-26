package workflow

import "captcha/internal/runtimeflow"

func ProcessTargets(pool *runtimeflow.LeasePool, targets []string, process func(string) error) (result error) {
	for _, target := range targets {
		lease, err := pool.Acquire()
		if err != nil {
			return err
		}
		defer func() { result = lease.Close() }()
		if err := process(target); err != nil {
			return err
		}
	}
	return nil
}
