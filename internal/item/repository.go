package item

import "context"

// Repository là contract cho data access. Implementation cụ thể ở mysql/.
//
// Tách interface ở đây (cùng package với service) thay vì để ở mysql/ là vì
// theo Go convention: "consumer defines the interface" — service consume repo,
// nên service package sở hữu interface, repo package implement nó.
type Repository interface {
	GetByUserID(ctx context.Context, userID int32) ([]Item, error)
	GetByUUIDs(ctx context.Context, uuids []string) ([]Item, error)
	GetByID(ctx context.Context, id int32) (*Item, error)

	Save(ctx context.Context, it *Item) error
	SaveAll(ctx context.Context, items []Item) ([]Item, error)

	DeleteByID(ctx context.Context, id int32) error
	DeleteByUserID(ctx context.Context, userID int32) error

	// ReplaceUserItems xóa toàn bộ inventory của 1 user rồi insert lại,
	// gói trong 1 transaction. Map đúng business AddMultipleItems của bản TS.
	ReplaceUserItems(ctx context.Context, userID int32, items []Item) ([]Item, error)

	// SwapItems update userId hàng loạt theo danh sách uuid.
	// Bản TS đang find-then-save (2 round-trip + N row update),
	// implementation Go sẽ gộp thành 1 query UPDATE để giảm latency.
	SwapItems(ctx context.Context, uuids []string, newUserID int32) error
}
