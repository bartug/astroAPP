package friendship

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"

	"github.com/stellara/backend/internal/adapter/repository/pgstore"
	"github.com/stellara/backend/internal/domain"
)

type UseCase struct {
	friendRepo domain.FriendshipRepository
	userRepo   domain.UserRepository
	cache      CacheRepo
}

type CacheRepo interface {
	SetFriendCode(ctx context.Context, code string, userID uuid.UUID, ttl time.Duration) error
	GetFriendCode(ctx context.Context, code string) (uuid.UUID, error)
}

func NewUseCase(friendRepo domain.FriendshipRepository, userRepo domain.UserRepository, cache CacheRepo) *UseCase {
	return &UseCase{friendRepo: friendRepo, userRepo: userRepo, cache: cache}
}

func (uc *UseCase) ListFriends(ctx context.Context, userID uuid.UUID) ([]domain.FriendWithUser, error) {
	return uc.friendRepo.ListFriends(ctx, userID)
}

func (uc *UseCase) ListPending(ctx context.Context, userID uuid.UUID) ([]domain.FriendWithUser, error) {
	return uc.friendRepo.ListPending(ctx, userID)
}

func (uc *UseCase) SendRequest(ctx context.Context, requesterID, addresseeID uuid.UUID) (*domain.Friendship, error) {
	// Check if friendship already exists
	existing, err := uc.friendRepo.GetByUsers(ctx, requesterID, addresseeID)
	if err == nil {
		if existing.Status == domain.FriendshipAccepted {
			return nil, fmt.Errorf("already friends")
		}
		if existing.Status == domain.FriendshipPending {
			return nil, fmt.Errorf("friend request already pending")
		}
		if existing.Status == domain.FriendshipBlocked {
			return nil, fmt.Errorf("cannot send friend request")
		}
	}

	// Verify target user exists
	if _, err := uc.userRepo.GetByID(ctx, addresseeID); err != nil {
		return nil, fmt.Errorf("user not found")
	}

	f := &domain.Friendship{
		ID:          uuid.New(),
		RequesterID: requesterID,
		AddresseeID: addresseeID,
		Status:      domain.FriendshipPending,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	if err := uc.friendRepo.Create(ctx, f); err != nil {
		return nil, err
	}
	return f, nil
}

func (uc *UseCase) AcceptRequest(ctx context.Context, userID, friendshipID uuid.UUID) error {
	f, err := uc.friendRepo.GetByID(ctx, friendshipID)
	if err != nil {
		return fmt.Errorf("friendship not found")
	}

	if f.AddresseeID != userID {
		return fmt.Errorf("only the addressee can accept")
	}

	if f.Status != domain.FriendshipPending {
		return fmt.Errorf("request is not pending")
	}

	return uc.friendRepo.UpdateStatus(ctx, friendshipID, domain.FriendshipAccepted)
}

func (uc *UseCase) RemoveFriend(ctx context.Context, userID, friendshipID uuid.UUID) error {
	f, err := uc.friendRepo.GetByID(ctx, friendshipID)
	if err != nil {
		return fmt.Errorf("friendship not found")
	}

	if f.RequesterID != userID && f.AddresseeID != userID {
		return fmt.Errorf("not authorized")
	}

	return uc.friendRepo.Delete(ctx, friendshipID)
}

func (uc *UseCase) GenerateCode(ctx context.Context, userID uuid.UUID) (*domain.FriendCode, error) {
	code := pgstore.GenerateRandomCode(8)
	expiry := 24 * time.Hour

	fc := &domain.FriendCode{
		ID:        uuid.New(),
		UserID:    userID,
		Code:      code,
		ExpiresAt: time.Now().Add(expiry),
		CreatedAt: time.Now(),
	}

	if err := uc.friendRepo.CreateCode(ctx, fc); err != nil {
		return nil, err
	}

	// Cache for fast lookup
	uc.cache.SetFriendCode(ctx, code, userID, expiry)

	return fc, nil
}

func (uc *UseCase) ResolveCode(ctx context.Context, code string) (uuid.UUID, error) {
	// Try cache
	if uid, err := uc.cache.GetFriendCode(ctx, code); err == nil {
		return uid, nil
	}

	fc, err := uc.friendRepo.GetCodeByValue(ctx, code)
	if err != nil {
		return uuid.Nil, err
	}
	return fc.UserID, nil
}

type UserPreview struct {
	ID          uuid.UUID `json:"id"`
	DisplayName string    `json:"display_name"`
	AvatarURL   string    `json:"avatar_url"`
}

func (uc *UseCase) GetCodePreview(ctx context.Context, code string) (*UserPreview, error) {
	userID, err := uc.ResolveCode(ctx, code)
	if err != nil {
		return nil, err
	}

	user, err := uc.userRepo.GetByID(ctx, userID)
	if err != nil {
		return nil, err
	}

	return &UserPreview{
		ID:          user.ID,
		DisplayName: user.DisplayName,
		AvatarURL:   user.AvatarURL,
	}, nil
}
