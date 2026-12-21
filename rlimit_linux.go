//go:build linux

package main

import (
	"log"
	"syscall"
)

func raiseNofileLimit() {
	var rl syscall.Rlimit
	if err := syscall.Getrlimit(syscall.RLIMIT_NOFILE, &rl); err != nil {
		log.Printf("[api] getrlimit failed: %v", err)
		return
	}
	rl.Cur = 65535
	if rl.Max < rl.Cur {
		rl.Max = rl.Cur
	}
	if err := syscall.Setrlimit(syscall.RLIMIT_NOFILE, &rl); err != nil {
		log.Printf("[api] setrlimit failed: %v (FD exhaustion likely under load)", err)
		return
	}
	log.Printf("[api] NOFILE raised to %d", rl.Cur)
}

func getNofileLimit() (uint64, error) {
	var rl syscall.Rlimit
	if err := syscall.Getrlimit(syscall.RLIMIT_NOFILE, &rl); err != nil {
		return 0, err
	}
	return rl.Cur, nil
}
