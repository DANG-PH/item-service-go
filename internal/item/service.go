package item

import (
	"context"
	"errors"
)

// ErrNotFound — sentinel error để handler nhận biết và convert sang
// codes.NotFound cho client gRPC. Tách riêng để service không cần
// biết gì về gRPC status code (layer separation).
var ErrNotFound = errors.New("item not found")

// Service là contract của business logic layer.
// Handler depend vào interface này, không depend trực tiếp vào implementation.
type Service interface {
	GetItemsByUser(ctx context.Context, userID int32) ([]Item, error)
	GetItemsByUUIDs(ctx context.Context, uuids []string) ([]Item, error)

	AddItem(ctx context.Context, userID int32, it Item) (Item, error)
	UpdateItem(ctx context.Context, it Item) (Item, error)
	DeleteItem(ctx context.Context, id int32) error

	AddMultipleItems(ctx context.Context, userID int32, items []Item) ([]Item, error)
	SwapItem(ctx context.Context, uuids []string, newUserID int32) error
}
