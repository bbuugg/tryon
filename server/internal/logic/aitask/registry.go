package aitask

import (
	"strings"
)

var connectors = map[string]AiConnector{}

func RegisterConnector(providerKey string, connector AiConnector) {
	connectors[strings.TrimSpace(providerKey)] = connector
}

func GetConnector(providerKey string) AiConnector {
	return connectors[strings.TrimSpace(providerKey)]
}

func init() {
	// Register default connectors
	// Volcengine will be registered by its own init
}
