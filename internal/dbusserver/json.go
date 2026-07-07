package dbusserver

import (
	"encoding/json"

	"github.com/gossipauthorxpm/networkmanager-vless/internal/service"
)

func marshalNodes(nodes []service.NodeInfo) (string, error) {
	raw, err := json.Marshal(nodes)
	if err != nil {
		return "", err
	}
	return string(raw), nil
}

func marshalStatus(st service.Status) (string, error) {
	raw, err := json.Marshal(st)
	if err != nil {
		return "", err
	}
	return string(raw), nil
}

// UnmarshalNodes decodes node list JSON.
func UnmarshalNodes(raw string) ([]service.NodeInfo, error) {
	var nodes []service.NodeInfo
	if err := json.Unmarshal([]byte(raw), &nodes); err != nil {
		return nil, err
	}
	return nodes, nil
}

// UnmarshalStatus decodes status JSON.
func UnmarshalStatus(raw string) (service.Status, error) {
	var st service.Status
	if err := json.Unmarshal([]byte(raw), &st); err != nil {
		return st, err
	}
	return st, nil
}
