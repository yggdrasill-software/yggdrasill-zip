//go:build !windows

package main

import "errors"

func runMklinkJ(link, target string) (string, error) { return "", errors.New("bare Windows") }
