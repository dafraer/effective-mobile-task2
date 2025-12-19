package ids

import (
	"github.com/google/uuid"
)

type UserID struct {
	UUID uuid.UUID
}

type SubscriptionID struct {
	UUID uuid.UUID
}

func (id *UserID) String() string {
	return id.UUID.String()
}

func UserIDFromString(id string) (UserID, error) {
	if err := uuid.Validate(id); err != nil {
		return UserID{}, err
	}
	u, err := uuid.Parse(id)
	return UserID{u}, err
}

func (id *SubscriptionID) String() string {
	return id.UUID.String()
}

func SubscriptionIDFromString(id string) (SubscriptionID, error) {
	if err := uuid.Validate(id); err != nil {
		return SubscriptionID{}, err
	}
	u, err := uuid.Parse(id)
	return SubscriptionID{u}, err
}
