package domain

import (
	"context"
	"time"

	"github.com/google/uuid"
)

type FriendshipStatus string

const (
	FriendshipPending  FriendshipStatus = "pending"
	FriendshipAccepted FriendshipStatus = "accepted"
	FriendshipBlocked  FriendshipStatus = "blocked"
)

type Friendship struct {
	ID                 uuid.UUID        `json:"id"`
	RequesterID        uuid.UUID        `json:"requester_id"`
	AddresseeID        uuid.UUID        `json:"addressee_id"`
	Status             FriendshipStatus `json:"status"`
	CompatibilityScore *int             `json:"compatibility_score,omitempty"`
	CreatedAt          time.Time        `json:"created_at"`
	UpdatedAt          time.Time        `json:"updated_at"`
}

type FriendWithUser struct {
	Friendship
	User User `json:"user"`
}

type FriendCode struct {
	ID        uuid.UUID `json:"id"`
	UserID    uuid.UUID `json:"user_id"`
	Code      string    `json:"code"`
	ExpiresAt time.Time `json:"expires_at"`
	CreatedAt time.Time `json:"created_at"`
}

type FriendshipRepository interface {
	Create(ctx context.Context, f *Friendship) error
	GetByID(ctx context.Context, id uuid.UUID) (*Friendship, error)
	GetByUsers(ctx context.Context, userA, userB uuid.UUID) (*Friendship, error)
	ListFriends(ctx context.Context, userID uuid.UUID) ([]FriendWithUser, error)
	ListPending(ctx context.Context, userID uuid.UUID) ([]FriendWithUser, error)
	UpdateStatus(ctx context.Context, id uuid.UUID, status FriendshipStatus) error
	Delete(ctx context.Context, id uuid.UUID) error
	CreateCode(ctx context.Context, code *FriendCode) error
	GetCodeByValue(ctx context.Context, code string) (*FriendCode, error)
}
