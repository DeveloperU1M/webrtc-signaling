package domain

type BrokerMessage struct {
	InstanceID string `json:"instance_id"`
	Data       []byte `json:"data"`
}