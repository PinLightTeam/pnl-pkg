package events

// IntegrationUpdated — в панели сменили или отключили интеграцию.
// Секретов в событии нет: получатель забирает настройки сам, по gRPC
// у admin-service.
const IntegrationUpdated = "integration.updated"

type IntegrationEvent struct {
	Envelop
	Payload IntegrationPayload `json:"payload"`
}

type IntegrationPayload struct {
	// Kind — какая интеграция: telegram.
	Kind    string `json:"kind"`
	Version uint   `json:"version"`
	// Configured — false, если интеграцию отключили.
	Configured bool `json:"configured"`
}

func NewIntegrationEvent(payload IntegrationPayload) IntegrationEvent {
	return IntegrationEvent{Envelop: NewEnvelop(IntegrationUpdated), Payload: payload}
}
