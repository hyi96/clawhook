package clawhook

import (
	"encoding/json"
	"fmt"
	"strings"
)

type ForwardMode string

const (
	ForwardModeAgent ForwardMode = "agent"
	ForwardModeWake  ForwardMode = "wake"
)

type ForwardDefaults struct {
	Name           string
	WakeMode       string
	Deliver        *bool
	TimeoutSeconds *int
}

type ValidatedHook struct {
	Message  string
	Name     string
	WakeMode string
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

	var wakeMode string
	if rawWakeMode, ok := payload["wakeMode"]; ok {
		if err := json.Unmarshal(rawWakeMode, &wakeMode); err != nil {
			return ValidatedHook{}, fmt.Errorf("wakeMode must be a string")
		}
	}

	return ValidatedHook{
		Message:  strings.TrimSpace(message),
		Name:     strings.TrimSpace(name),
		WakeMode: strings.TrimSpace(wakeMode),
	}, nil
}

func parseForwardMode(raw string) (ForwardMode, error) {
	switch ForwardMode(strings.TrimSpace(raw)) {
	case ForwardModeAgent:
		return ForwardModeAgent, nil
	case ForwardModeWake:
		return ForwardModeWake, nil
	default:
		return "", fmt.Errorf("must be %q or %q", ForwardModeAgent, ForwardModeWake)
	}
}

func (h ValidatedHook) EffectiveName(defaults ForwardDefaults) string {
	if h.Name != "" {
		return h.Name
	}
	return defaults.Name
}

func (h ValidatedHook) ForwardBody(mode ForwardMode, rawBody []byte, defaults ForwardDefaults) []byte {
	if mode == ForwardModeWake {
		type wakePayload struct {
			Text string `json:"text"`
			Mode string `json:"mode,omitempty"`
		}

		payload := wakePayload{
			Text: h.Message,
		}
		if h.WakeMode != "" {
			payload.Mode = h.WakeMode
		} else if defaults.WakeMode != "" {
			payload.Mode = defaults.WakeMode
		}

		body, _ := json.Marshal(payload)
		return body
	}

	var payload map[string]json.RawMessage
	if err := json.Unmarshal(rawBody, &payload); err != nil {
		return append([]byte(nil), rawBody...)
	}

	if h.Name == "" && defaults.Name != "" {
		payload["name"] = mustMarshalRaw(defaults.Name)
	}
	if h.WakeMode == "" && defaults.WakeMode != "" {
		payload["wakeMode"] = mustMarshalRaw(defaults.WakeMode)
	}
	if _, ok := payload["deliver"]; !ok && defaults.Deliver != nil {
		payload["deliver"] = mustMarshalRaw(*defaults.Deliver)
	}
	if _, ok := payload["timeoutSeconds"]; !ok && defaults.TimeoutSeconds != nil {
		payload["timeoutSeconds"] = mustMarshalRaw(*defaults.TimeoutSeconds)
	}

	body, err := json.Marshal(payload)
	if err != nil {
		return append([]byte(nil), rawBody...)
	}

	return body
}

func mustMarshalRaw(value any) json.RawMessage {
	body, _ := json.Marshal(value)
	return body
}
