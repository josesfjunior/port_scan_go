package models

import (
	"encoding/json"
)

func (h *Host) Encoding() (string, error) {
	b, err := json.MarshalIndent(h, "", "  ")
	if err != nil {
		return "", err
	}
	return string(b), nil
}

func (hs *Hosts) Encoding() (string, error) {
	b, err := json.MarshalIndent(hs, "", "  ")
	if err != nil {
		return "", err
	}
	return string(b), nil
}

func (h Host) MarshalJSON() ([]byte, error) {
	type alias struct {
		Target string `json:"target"`
		Ports  []Port `json:"ports,omitempty"`
	}
	out := alias{Target: h.Target}
	if h.PortList != nil && len(h.PortList.List) > 0 {
		out.Ports = append(out.Ports, h.PortList.List...)
	}
	if h.Port != nil {
		out.Ports = append(out.Ports, *h.Port)
	}
	return json.Marshal(out)
}

func (h *Host) UnmarshalJSON(data []byte) error {
	var aux struct {
		Target   string `json:"target"`
		Ports    []Port `json:"ports"`
		Port     *Port  `json:"port"`
		PortList *struct {
			List []Port `json:"list"`
		} `json:"portList"`
	}
	if err := json.Unmarshal(data, &aux); err != nil {
		return err
	}
	h.Target = aux.Target
	if aux.PortList != nil && len(aux.PortList.List) > 0 {
		h.PortList = &Ports{List: aux.PortList.List}
	}
	if len(aux.Ports) > 0 {
		h.PortList = &Ports{List: aux.Ports}
	}
	if aux.Port != nil {
		if h.PortList == nil {
			h.Port = aux.Port
		} else {
			h.PortList.List = append(h.PortList.List, *aux.Port)
		}
	}
	return nil
}
