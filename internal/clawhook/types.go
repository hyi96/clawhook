package clawhook

import (
	"encoding/json"
	"fmt"
	"strings"
)

type ValidatedHook struct {
	Message string
	Name    string
}

func ValidateIncomingHook(body []byte) (ValidatedHook, error) {
	var payload map[string]json.RawMessage
	if err := json.Unmarshal(body, &payload); err != nil {
		return ValidatedHook{}, fmt.Errorf("invalid JSON payload: %w", err)
	}

	rawMessage, ok := payload["message"]
	if !ok {
		return ValidatedHook{}, fmt.Errorf("message is required")
	}

	var message string
	if err := json.Unmarshal(rawMessage, &message); err != nil {
		return ValidatedHook{}, fmt.Errorf("message must be a string")
	}
	if strings.TrimSpace(message) == "" {
		return ValidatedHook{}, fmt.Errorf("message is required")
	}

	var name string
	if rawName, ok := payload["name"]; ok {
		_ = json.Unmarshal(rawName, &name)
	}

	return ValidatedHook{
		Message: strings.TrimSpace(message),
		Name:    strings.TrimSpace(name),
	}, nil
}
