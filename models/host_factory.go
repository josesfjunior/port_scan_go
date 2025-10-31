package models

import (
	"errors"
	"fmt"
)

func NewHostWithPort(target string, p Port) (*Host, error) {
	if err := validatePort(p); err != nil {
		return nil, err
	}
	h := &Host{
		Target: target,
		Port:   &p,
	}
	if err := h.Validate(); err != nil {
		return nil, err
	}
	return h, nil
}

func NewHostWithPortList(target string, ports []Port) (*Host, error) {
	if len(ports) == 0 {
		return nil, errors.New("Ports is empyt")
	}
	for i, p := range ports {
		if err := validatePort(p); err != nil {
			return nil, fmt.Errorf("ports[%d]: %w", i, err)
		}
	}
	h := &Host{
		Target:   target,
		PortList: &Ports{List: ports},
	}
	if err := h.Validate(); err != nil {
		return nil, err
	}
	return h, nil
}
