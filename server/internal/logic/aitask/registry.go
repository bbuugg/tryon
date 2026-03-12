package aitask

import (
	"strings"
)

var connectors = map[string]AiConnector{}

// RegisterConnector registers an AI connector by adapter key.
func RegisterConnector(adapterKey string, connector AiConnector) {
	connectors[strings.TrimSpace(adapterKey)] = connector
}

// GetConnector returns the registered connector for the given adapter key.
func GetConnector(adapterKey string) AiConnector {
	return connectors[strings.TrimSpace(adapterKey)]
}

// HasConnector checks whether a connector is registered for the given adapter key.
func HasConnector(adapterKey string) bool {
	return connectors[strings.TrimSpace(adapterKey)] != nil
}
