//go:build !linux

package main

func raiseNofileLimit() {}

func getNofileLimit() (uint64, error) {
	return 65535, nil
}
