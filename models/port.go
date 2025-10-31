package models

import (
	"fmt"
	"strings"
)

type Port struct {
	Type   string `json:"type"`
	Number int    `json:"number"`
}

type Ports struct {
	List []Port `json:"list"`
}

type PortStatus struct {
	Type   string `json:"type"`
	Number int    `json:"number"`
	Open   bool   `json:"open"`
	Error  string `json:"error,omitempty"`
}

func validPortNumber(n int) bool {
	return n >= 1 && n <= 65535
}

func validPortType(t string) bool {
	tt := strings.ToLower(strings.TrimSpace(t))
	return tt == "tcp" || tt == "udp"
}

func validatePort(p Port) error {
	if !validPortType(p.Type) {
		return fmt.Errorf("Port type is not valid: %q (expected tcp or udp)", p.Type)
	}
	if !validPortNumber(p.Number) {
		return fmt.Errorf("Port number is not valid: %d (expected 1-65535)", p.Number)
	}
	return nil
}
