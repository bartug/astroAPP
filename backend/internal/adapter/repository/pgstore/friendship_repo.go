package pgstore

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/stellara/backend/internal/domain"
)

type FriendshipRepository struct {
	pool *pgxpool.Pool
}

func NewFriendshipRepository(pool *pgxpool.Pool) *FriendshipRepository {
	return &FriendshipRepository{pool: pool}
}

func (r *FriendshipRepository) Create(ctx context.Context, f *domain.Friendship) error {
	query := `
		INSERT INTO friendships (id, requester_id, addressee_id, status, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6)`
	_, err := r.pool.Exec(ctx, query, f.ID, f.RequesterID, f.AddresseeID, f.Status, f.CreatedAt, f.UpdatedAt)
	if err != nil {
		return fmt.Errorf("create friendship: %w", err)
	}
	return nil
}

func (r *FriendshipRepository) GetByID(ctx context.Context, id uuid.UUID) (*domain.Friendship, error) {
	query := `
		SELECT id, requester_id, addressee_id, status, compatibility_score, created_at, updated_at
		FROM friendships WHERE id = $1`
	var f domain.Friendship
	err := r.pool.QueryRow(ctx, query, id).Scan(
		&f.ID, &f.RequesterID, &f.AddresseeID, &f.Status, &f.CompatibilityScore, &f.CreatedAt, &f.UpdatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("get friendship: %w", err)
	}
	return &f, nil
}

func (r *FriendshipRepository) GetByUsers(ctx context.Context, userA, userB uuid.UUID) (*domain.Friendship, error) {
	query := `
		SELECT id, requester_id, addressee_id, status, compatibility_score, created_at, updated_at
		FROM friendships
		WHERE (requester_id = $1 AND addressee_id = $2) OR (requester_id = $2 AND addressee_id = $1)`
	var f domain.Friendship
	err := r.pool.QueryRow(ctx, query, userA, userB).Scan(
		&f.ID, &f.RequesterID, &f.AddresseeID, &f.Status, &f.CompatibilityScore, &f.CreatedAt, &f.UpdatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("get friendship by users: %w", err)
	}
	return &f, nil
}

func (r *FriendshipRepository) ListFriends(ctx context.Context, userID uuid.UUID) ([]domain.FriendWithUser, error) {
	query := `
		SELECT f.id, f.requester_id, f.addressee_id, f.status, f.compatibility_score, f.created_at, f.updated_at,
		       u.id, u.email, u.display_name, u.avatar_url, u.auth_provider, u.provider_id, u.locale, u.timezone, u.is_active, u.created_at, u.updated_at
		FROM friendships f
		JOIN users u ON u.id = CASE WHEN f.requester_id = $1 THEN f.addressee_id ELSE f.requester_id END
		WHERE (f.requester_id = $1 OR f.addressee_id = $1) AND f.status = 'accepted'
		ORDER BY f.compatibility_score DESC NULLS LAST`

	rows, err := r.pool.Query(ctx, query, userID)
	if err != nil {
		return nil, fmt.Errorf("list friends: %w", err)
	}
	defer rows.Close()

	var friends []domain.FriendWithUser
	for rows.Next() {
		var fw domain.FriendWithUser
		err := rows.Scan(
			&fw.ID, &fw.RequesterID, &fw.AddresseeID, &fw.Status, &fw.CompatibilityScore, &fw.CreatedAt, &fw.UpdatedAt,
			&fw.User.ID, &fw.User.Email, &fw.User.DisplayName, &fw.User.AvatarURL,
			&fw.User.AuthProvider, &fw.User.ProviderID, &fw.User.Locale, &fw.User.Timezone,
			&fw.User.IsActive, &fw.User.CreatedAt, &fw.User.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("scan friend: %w", err)
		}
		friends = append(friends, fw)
	}
	return friends, nil
}

func (r *FriendshipRepository) ListPending(ctx context.Context, userID uuid.UUID) ([]domain.FriendWithUser, error) {
	query := `
		SELECT f.id, f.requester_id, f.addressee_id, f.status, f.compatibility_score, f.created_at, f.updated_at,
		       u.id, u.email, u.display_name, u.avatar_url, u.auth_provider, u.provider_id, u.locale, u.timezone, u.is_active, u.created_at, u.updated_at
		FROM friendships f
		JOIN users u ON u.id = f.requester_id
		WHERE f.addressee_id = $1 AND f.status = 'pending'
		ORDER BY f.created_at DESC`

	rows, err := r.pool.Query(ctx, query, userID)
	if err != nil {
		return nil, fmt.Errorf("list pending: %w", err)
	}
	defer rows.Close()

	var pending []domain.FriendWithUser
	for rows.Next() {
		var fw domain.FriendWithUser
		err := rows.Scan(
			&fw.ID, &fw.RequesterID, &fw.AddresseeID, &fw.Status, &fw.CompatibilityScore, &fw.CreatedAt, &fw.UpdatedAt,
			&fw.User.ID, &fw.User.Email, &fw.User.DisplayName, &fw.User.AvatarURL,
			&fw.User.AuthProvider, &fw.User.ProviderID, &fw.User.Locale, &fw.User.Timezone,
			&fw.User.IsActive, &fw.User.CreatedAt, &fw.User.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("scan pending: %w", err)
		}
		pending = append(pending, fw)
	}
	return pending, nil
}

func (r *FriendshipRepository) UpdateStatus(ctx context.Context, id uuid.UUID, status domain.FriendshipStatus) error {
	_, err := r.pool.Exec(ctx, `UPDATE friendships SET status = $2 WHERE id = $1`, id, status)
	return err
}

func (r *FriendshipRepository) Delete(ctx context.Context, id uuid.UUID) error {
	_, err := r.pool.Exec(ctx, `DELETE FROM friendships WHERE id = $1`, id)
	return err
}

func (r *FriendshipRepository) CreateCode(ctx context.Context, code *domain.FriendCode) error {
	query := `INSERT INTO friend_codes (id, user_id, code, expires_at, created_at) VALUES ($1, $2, $3, $4, $5)`
	_, err := r.pool.Exec(ctx, query, code.ID, code.UserID, code.Code, code.ExpiresAt, code.CreatedAt)
	return err
}

func (r *FriendshipRepository) GetCodeByValue(ctx context.Context, code string) (*domain.FriendCode, error) {
	query := `SELECT id, user_id, code, expires_at, created_at FROM friend_codes WHERE code = $1 AND expires_at > $2`
	var fc domain.FriendCode
	err := r.pool.QueryRow(ctx, query, code, time.Now()).Scan(&fc.ID, &fc.UserID, &fc.Code, &fc.ExpiresAt, &fc.CreatedAt)
	if err != nil {
		return nil, err
	}
	return &fc, nil
}

func GenerateRandomCode(length int) string {
	b := make([]byte, length)
	rand.Read(b)
	return hex.EncodeToString(b)[:length]
}
