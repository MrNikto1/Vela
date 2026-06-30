package requests

type CreateCallRequest struct {
	ChatID          *string `json:"chatId"`
	CallType        string  `json:"callType"`
	QualityMode     string  `json:"qualityMode"`
	MaxParticipants int16   `json:"maxParticipants"`
}

type SignalRequest struct {
	Type      string `json:"type"`
	SDP       string `json:"sdp"`
	Candidate string `json:"candidate"`
	TargetID  string `json:"targetId"`
}


