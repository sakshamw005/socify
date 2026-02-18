package identity

import (
	"encoding/json"
	"os"

	"github.com/google/uuid"
)

type Identity struct {
	AgentID  string `json:"agent_id"`
	Hostname string `json:"hostname"`
	Version  string `json:"version"`
}

const identityFile = "agent_identity.json"

func LoadOrCreate(name string) (*Identity, error) {
	if _, err := os.Stat(identityFile); err == nil {
		data, err := os.ReadFile(identityFile)
		if err != nil {
			return nil, err
		}

		var id Identity
		err = json.Unmarshal(data, &id)
		if err != nil {
			return nil, err
		}

		return &id, nil
	}

	hostname, _ := os.Hostname()

	id := &Identity{
		AgentID:  uuid.New().String(),
		Hostname: hostname,
		Version:  "1.0.0",
	}

	data, _ := json.MarshalIndent(id, "", "  ")
	os.WriteFile(identityFile, data, 0644)

	return id, nil
}
