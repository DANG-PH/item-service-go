package mysql

import (
	"context"
	"errors"

	"github.com/DANG-PH/item-service-go/internal/item"

	"gorm.io/gorm"
)

// ItemModel là DB representation, chỉ sống trong package mysql.
// Domain model (item.Item) sạch sẽ, không biết gì về GORM tag.
//
// Tên bảng giữ "items" cho khớp bản TS (@Entity('items')) — không phá schema.
type ItemModel struct {
	ID                 int32   `gorm:"primaryKey;autoIncrement;column:id"`
	MaItem             string  `gorm:"column:maItem;not null"`
	Ten                string  `gorm:"column:ten"`
	Loai               string  `gorm:"column:loai"`
	MoTa               string  `gorm:"column:moTa;type:text"`
	SoLuong            int32   `gorm:"column:soLuong"`
	HanhTinh           string  `gorm:"column:hanhTinh"`
	SetKichHoat        string  `gorm:"column:setKichHoat"`
	SoSaoPhaLe         int32   `gorm:"column:soSaoPhaLe"`
	SoSaoPhaLeCuongHoa int32   `gorm:"column:soSaoPhaLeCuongHoa"`
	SoCap              int32   `gorm:"column:soCap"`
	HanSuDung          float64 `gorm:"column:hanSuDung;type:float"`
	SucManhYeuCau      string  `gorm:"column:sucManhYeuCau"`
	LinkTexture        string  `gorm:"column:linkTexture"`
	ViTri              string  `gorm:"column:viTri"`
	Chiso              string  `gorm:"column:chiso;type:text"`
	UserId             int32   `gorm:"column:userId;index"` // index theo entity TS
	Uuid               string  `gorm:"column:uuid"`
}

// TableName tell GORM dùng "items" thay vì tên mặc định "item_models".
func (ItemModel) TableName() string { return "items" }

// Mapper qua/lại giữa domain và DB model.

func toModel(d item.Item) ItemModel {
	return ItemModel{
		ID:                 d.ID,
		MaItem:             d.MaItem,
		Ten:                d.Ten,
		Loai:               d.Loai,
		MoTa:               d.MoTa,
		SoLuong:            d.SoLuong,
		HanhTinh:           d.HanhTinh,
		SetKichHoat:        d.SetKichHoat,
		SoSaoPhaLe:         d.SoSaoPhaLe,
		SoSaoPhaLeCuongHoa: d.SoSaoPhaLeCuongHoa,
		SoCap:              d.SoCap,
		HanSuDung:          d.HanSuDung,
		SucManhYeuCau:      d.SucManhYeuCau,
		LinkTexture:        d.LinkTexture,
		ViTri:              d.ViTri,
		Chiso:              d.Chiso,
		UserId:             d.UserId,
		Uuid:               d.Uuid,
	}
}

func toDomain(m ItemModel) item.Item {
	return item.Item{
		ID:                 m.ID,
		MaItem:             m.MaItem,
		Ten:                m.Ten,
		Loai:               m.Loai,
		MoTa:               m.MoTa,
		SoLuong:            m.SoLuong,
		HanhTinh:           m.HanhTinh,
		SetKichHoat:        m.SetKichHoat,
		SoSaoPhaLe:         m.SoSaoPhaLe,
		SoSaoPhaLeCuongHoa: m.SoSaoPhaLeCuongHoa,
		SoCap:              m.SoCap,
		HanSuDung:          m.HanSuDung,
		SucManhYeuCau:      m.SucManhYeuCau,
		LinkTexture:        m.LinkTexture,
		ViTri:              m.ViTri,
		Chiso:              m.Chiso,
		UserId:             m.UserId,
		Uuid:               m.Uuid,
	}
}

// Repository implement item.Repository.
type Repository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) *Repository {
	return &Repository{db: db}
}

// --- Read ---

func (r *Repository) GetByUserID(ctx context.Context, userID int32) ([]item.Item, error) {
	var rows []ItemModel
	if err := r.db.WithContext(ctx).
		Where("userId = ?", userID).
		Find(&rows).Error; err != nil {
		return nil, err
	}
	out := make([]item.Item, 0, len(rows))
	for _, m := range rows {
		out = append(out, toDomain(m))
	}
	return out, nil
}

func (r *Repository) GetByUUIDs(ctx context.Context, uuids []string) ([]item.Item, error) {
	if len(uuids) == 0 {
		return []item.Item{}, nil
	}
	var rows []ItemModel
	if err := r.db.WithContext(ctx).
		Where("uuid IN ?", uuids).
		Find(&rows).Error; err != nil {
		return nil, err
	}
	out := make([]item.Item, 0, len(rows))
	for _, m := range rows {
		out = append(out, toDomain(m))
	}
	return out, nil
}

func (r *Repository) GetByID(ctx context.Context, id int32) (*item.Item, error) {
	var m ItemModel
	err := r.db.WithContext(ctx).First(&m, id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil // không tìm thấy = nil, nil (service sẽ check)
	}
	if err != nil {
		return nil, err
	}
	d := toDomain(m)
	return &d, nil
}

// --- Write ---

func (r *Repository) Save(ctx context.Context, it *item.Item) error {
	m := toModel(*it)
	// GORM Save upsert: ID = 0 → insert (auto-increment), ID > 0 → update.
	// Khớp behavior của TypeORM .save().
	if err := r.db.WithContext(ctx).Save(&m).Error; err != nil {
		return err
	}
	*it = toDomain(m) // sync lại ID/field DB gen
	return nil
}

func (r *Repository) SaveAll(ctx context.Context, items []item.Item) ([]item.Item, error) {
	if len(items) == 0 {
		return []item.Item{}, nil
	}
	models := make([]ItemModel, 0, len(items))
	for _, d := range items {
		models = append(models, toModel(d))
	}
	if err := r.db.WithContext(ctx).Save(&models).Error; err != nil {
		return nil, err
	}
	out := make([]item.Item, 0, len(models))
	for _, m := range models {
		out = append(out, toDomain(m))
	}
	return out, nil
}

func (r *Repository) DeleteByID(ctx context.Context, id int32) error {
	return r.db.WithContext(ctx).Delete(&ItemModel{}, id).Error
}

func (r *Repository) DeleteByUserID(ctx context.Context, userID int32) error {
	return r.db.WithContext(ctx).
		Where("userId = ?", userID).
		Delete(&ItemModel{}).Error
}

// ReplaceUserItems xóa hết item của user rồi insert lại, gói trong 1 transaction.
// Bản TS gốc KHÔNG có transaction → nếu insert fail thì user mất sạch inventory.
// Đây là fix cost-zero quan trọng.
func (r *Repository) ReplaceUserItems(ctx context.Context, userID int32, items []item.Item) ([]item.Item, error) {
	models := make([]ItemModel, 0, len(items))
	for _, d := range items {
		m := toModel(d)
		m.ID = 0 // ép insert mới, không lấy ID cũ từ client
		models = append(models, m)
	}

	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("userId = ?", userID).Delete(&ItemModel{}).Error; err != nil {
			return err
		}
		if len(models) == 0 {
			return nil
		}
		// Batch insert 100 row/lần — tránh query quá dài với inventory lớn.
		return tx.CreateInBatches(&models, 100).Error
	})
	if err != nil {
		return nil, err
	}

	out := make([]item.Item, 0, len(models))
	for _, m := range models {
		out = append(out, toDomain(m))
	}
	return out, nil
}

// SwapItems: 1 query UPDATE thay vì find-then-save (bản TS làm 2 round-trip).
// Giảm latency và giảm tải DB khi swap nhiều item.
func (r *Repository) SwapItems(ctx context.Context, uuids []string, newUserID int32) error {
	if len(uuids) == 0 {
		return nil
	}
	return r.db.WithContext(ctx).
		Model(&ItemModel{}).
		Where("uuid IN ?", uuids).
		Update("userId", newUserID).Error
}
