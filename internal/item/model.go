package item

import (
	pb "github.com/DANG-PH/item-service-go/internal/protocol/pb"
)

// Item là domain model — không có DB tag, không biết gì về GORM/proto.
// Layer khác (handler / repository) sẽ map qua/lại với type cụ thể của họ.
type Item struct {
	ID                 int32
	MaItem             string
	Ten                string
	Loai               string
	MoTa               string
	SoLuong            int32
	HanhTinh           string
	SetKichHoat        string
	SoSaoPhaLe         int32
	SoSaoPhaLeCuongHoa int32
	SoCap              int32
	// DB lưu float (bản TS @Column('float')), proto là int32.
	// Giữ float64 ở domain để không mất chính xác khi đọc/ghi DB,
	// việc ép int32 chỉ xảy ra ở biên proto ↔ domain.
	HanSuDung     float64
	SucManhYeuCau string
	LinkTexture   string
	ViTri         string
	Chiso         string
	UserId        int32
	Uuid          string
}

// FromProto convert proto message → domain.
func FromProto(p *pb.Item) Item {
	if p == nil {
		return Item{}
	}
	return Item{
		ID:                 p.Id,
		MaItem:             p.MaItem,
		Ten:                p.Ten,
		Loai:               p.Loai,
		MoTa:               p.MoTa,
		SoLuong:            p.SoLuong,
		HanhTinh:           p.HanhTinh,
		SetKichHoat:        p.SetKichHoat,
		SoSaoPhaLe:         p.SoSaoPhaLe,
		SoSaoPhaLeCuongHoa: p.SoSaoPhaLeCuongHoa,
		SoCap:              p.SoCap,
		HanSuDung:          float64(p.HanSuDung),
		SucManhYeuCau:      p.SucManhYeuCau,
		LinkTexture:        p.LinkTexture,
		ViTri:              p.ViTri,
		Chiso:              p.Chiso,
		UserId:             p.UserId,
		Uuid:               p.Uuid,
	}
}

// ToProto convert domain → proto message.
func (i Item) ToProto() *pb.Item {
	return &pb.Item{
		Id:                 i.ID,
		MaItem:             i.MaItem,
		Ten:                i.Ten,
		Loai:               i.Loai,
		MoTa:               i.MoTa,
		SoLuong:            i.SoLuong,
		HanhTinh:           i.HanhTinh,
		SetKichHoat:        i.SetKichHoat,
		SoSaoPhaLe:         i.SoSaoPhaLe,
		SoSaoPhaLeCuongHoa: i.SoSaoPhaLeCuongHoa,
		SoCap:              i.SoCap,
		HanSuDung:          int32(i.HanSuDung),
		SucManhYeuCau:      i.SucManhYeuCau,
		LinkTexture:        i.LinkTexture,
		ViTri:              i.ViTri,
		Chiso:              i.Chiso,
		UserId:             i.UserId,
		Uuid:               i.Uuid,
	}
}
