package events

import "time"

type FederatedAccountLinkedEvent struct {
	UserID       string
	Provider     string
	ProviderID   string
	Email        string
	OccurredAt   time.Time
}

func (FederatedAccountLinkedEvent) IsDomainEvent() {}

func NewFederatedAccountLinkedEvent(userID, provider, providerID, email string) FederatedAccountLinkedEvent {
	return FederatedAccountLinkedEvent{
		UserID:     userID,
		Provider:   provider,
		ProviderID: providerID,
		Email:      email,
		OccurredAt: time.Now().UTC(),
	}
}
