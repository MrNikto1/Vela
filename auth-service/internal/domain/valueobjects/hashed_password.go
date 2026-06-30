package valueobjects

import "time"

type HashedPassword struct {
	hash      string
	createdAt time.Time
}

func NewHashedPassword(hash string) HashedPassword {
	return HashedPassword{
		hash:      hash,
		createdAt: time.Now().UTC(),
	}
}

func (h HashedPassword) Hash() string {
	return h.hash
}

func (h HashedPassword) CreatedAt() time.Time {
	return h.createdAt
}
