package models

import (
	"errors"
	"fmt"
	"strings"
)

type Host struct {
	Target   string `json:"target"`
	Port     *Port  `json:"-"`
	PortList *Ports `json:"-"`
}

type Hosts struct {
	List []Host `json:"list"`
}

type HostStatus struct {
	Target string       `json:"target"`
	Ports  []PortStatus `json:"ports"`
}

type HostsStatus struct {
	List []HostStatus `json:"list"`
}

func (h Host) HasConflict() bool {
	return h.Port != nil && h.PortList != nil
}

func (h Host) Validate() error {
	if strings.TrimSpace(h.Target) == "" {
		return errors.New("target não pode ser vazio")
	}
	if h.HasConflict() {
		return errors.New("host tem Port e PortList preenchidos ao mesmo tempo")
	}
	if h.Port == nil && (h.PortList == nil || len(h.PortList.List) == 0) {
		return errors.New("host deve ter Port ou PortList não vazios")
	}

	if h.Port != nil {
		if err := validatePort(*h.Port); err != nil {
			return err
		}
	}
	if h.PortList != nil {
		if len(h.PortList.List) == 0 {
			return errors.New("PortList não pode ser vazio")
		}
		for i, p := range h.PortList.List {
			if err := validatePort(p); err != nil {
				return fmt.Errorf("PortList[%d]: %w", i, err)
			}
		}
	}
	return nil
}
