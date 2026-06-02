package item

import (
	"context"
	"errors"

	"github.com/google/uuid"
)

// service là implementation của Service interface.
// Chữ thường (unexported) — bên ngoài chỉ thấy interface qua NewService.
type service struct {
	repo Repository
}

// NewService trả về interface, không trả về *service.
// Constructor pattern này giúp caller (app.go) chỉ depend vào contract.
func NewService(repo Repository) Service {
	return &service{repo: repo}
}

// applyDefaults mirror các default `|| ”`, `|| 0`, `|| 'null'`, `|| '[]'` ở bản TS.
// Tách helper để dùng lại giữa AddItem và AddMultipleItems.
func applyDefaults(it *Item) {
	if it.SetKichHoat == "" {
		it.SetKichHoat = "null"
	}
	if it.Chiso == "" {
		it.Chiso = "[]"
	}
	if it.SucManhYeuCau == "" {
		it.SucManhYeuCau = "0"
	}
}

// normalizeChisoForRead mirror behavior `chiso || '{}'` của getItemsByUser/getItemsByItemUuids ở bản TS.
//
// LƯU Ý: default khi GHI là '[]' nhưng khi ĐỌC fallback lại là '{}'.
// Đây là inconsistency trong code TS gốc — mình giữ nguyên để không phá client,
// nhưng nên fix về sau (chuẩn JSON cho field này nên là '[]' cho cả 2 chiều).
func normalizeChisoForRead(it *Item) {
	if it.Chiso == "" {
		it.Chiso = "{}"
	}
}

func (s *service) GetItemsByUser(ctx context.Context, userID int32) ([]Item, error) {
	items, err := s.repo.GetByUserID(ctx, userID)
	if err != nil {
		return nil, err
	}
	for i := range items {
		normalizeChisoForRead(&items[i])
	}
	return items, nil
}

func (s *service) GetItemsByUUIDs(ctx context.Context, uuids []string) ([]Item, error) {
	if len(uuids) == 0 {
		// Mirror bản TS: trả mảng rỗng thay vì query DB với IN ().
		return []Item{}, nil
	}
	items, err := s.repo.GetByUUIDs(ctx, uuids)
	if err != nil {
		return nil, err
	}
	for i := range items {
		normalizeChisoForRead(&items[i])
	}
	return items, nil
}

func (s *service) AddItem(ctx context.Context, userID int32, it Item) (Item, error) {
	it.UserId = userID
	applyDefaults(&it)
	if err := s.repo.Save(ctx, &it); err != nil {
		return Item{}, err
	}
	return it, nil
}

func (s *service) UpdateItem(ctx context.Context, in Item) (Item, error) {
	existing, err := s.repo.GetByID(ctx, in.ID)
	if err != nil {
		return Item{}, err
	}
	if existing == nil {
		return Item{}, ErrNotFound
	}
	// Bản TS chỉ update 1 subset field, KHÔNG update toàn bộ.
	// Giữ nguyên hành vi: chỉ ghi đè các field client cho phép sửa.
	existing.Ten = in.Ten
	existing.Loai = in.Loai
	existing.MoTa = in.MoTa
	existing.SoLuong = in.SoLuong
	existing.ViTri = in.ViTri
	existing.Chiso = in.Chiso

	if err := s.repo.Save(ctx, existing); err != nil {
		return Item{}, err
	}
	return *existing, nil
}

func (s *service) DeleteItem(ctx context.Context, id int32) error {
	return s.repo.DeleteByID(ctx, id)
}

func (s *service) AddMultipleItems(ctx context.Context, userID int32, items []Item) ([]Item, error) {
	if items == nil {
		return nil, errors.New("danh sach item khong hop le")
	}
	// Apply defaults + sinh uuid nếu thiếu — giống bản TS.
	for i := range items {
		items[i].UserId = userID
		applyDefaults(&items[i])
		if items[i].Uuid == "" {
			items[i].Uuid = uuid.NewString()
		}
	}
	// Repo handle transaction (delete-by-userId + insert) trong 1 unit of work.
	// Bản TS không có transaction → nếu delete xong mà insert fail thì mất hết inventory.
	// Fix sẵn ở đây luôn vì cost = 0.
	return s.repo.ReplaceUserItems(ctx, userID, items)
}

func (s *service) SwapItem(ctx context.Context, uuids []string, newUserID int32) error {
	if len(uuids) == 0 {
		// Mirror bản TS: trả nil thay vì error.
		return nil
	}
	return s.repo.SwapItems(ctx, uuids, newUserID)
}
