package main

import "encoding/json"

// rawEvent is what we decode each array element into. Timestamp is a string
// and Metadata is raw so that we control validation and error messages.
type rawEvent struct {
	EventID    string          `json:"event_id"`
	CampaignID string          `json:"campaign_id"`
	ContactID  string          `json:"contact_id"`
	Type       string          `json:"type"`
	Timestamp  string          `json:"timestamp"`
	Metadata   json.RawMessage `json:"metadata,omitempty"`
}
