package item

import (
	"context"
	"errors"

	pb "github.com/DANG-PH/item-service-go/internal/protocol/pb"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// Handler implement pb.ItemServiceServer (interface gen từ proto).
//
// Embed UnimplementedItemServiceServer là pattern bắt buộc của gRPC-Go
// (forward compatibility): khi proto thêm RPC mới mà handler chưa kịp implement,
// code vẫn compile được — RPC mới sẽ trả về codes.Unimplemented thay vì crash.
type Handler struct {
	pb.UnimplementedItemServiceServer
	svc Service
}

func NewHandler(svc Service) *Handler {
	return &Handler{svc: svc}
}

// --- Read ---

func (h *Handler) GetItemsByUser(ctx context.Context, req *pb.UserIdRequest) (*pb.ItemsResponse, error) {
	items, err := h.svc.GetItemsByUser(ctx, req.UserId)
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}
	return &pb.ItemsResponse{Items: toProtoList(items)}, nil
}

func (h *Handler) GetItemsByItemUuids(ctx context.Context, req *pb.GetItemsByItemUuidsRequest) (*pb.GetItemsByItemUuidsResponse, error) {
	items, err := h.svc.GetItemsByUUIDs(ctx, req.ItemUuids)
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}
	return &pb.GetItemsByItemUuidsResponse{Items: toProtoList(items)}, nil
}

// --- Write ---

func (h *Handler) AddItem(ctx context.Context, req *pb.AddItemRequest) (*pb.ItemResponse, error) {
	if req.Item == nil {
		// Bản TS dùng codes.UNAUTHENTICATED ở đây — có vẻ là bug (nên là InvalidArgument)
		// nhưng giữ y nguyên để client không cần đổi mapping error.
		// TODO: cân nhắc đổi sang codes.InvalidArgument sau khi align với team frontend.
		return nil, status.Error(codes.Unauthenticated, "Khong tim thay data item")
	}
	saved, err := h.svc.AddItem(ctx, req.UserId, FromProto(req.Item))
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}
	return &pb.ItemResponse{Item: saved.ToProto()}, nil
}

func (h *Handler) UpdateItem(ctx context.Context, req *pb.Item) (*pb.ItemResponse, error) {
	updated, err := h.svc.UpdateItem(ctx, FromProto(req))
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			return nil, status.Error(codes.NotFound, "Khong tim thay item")
		}
		return nil, status.Error(codes.Internal, err.Error())
	}
	return &pb.ItemResponse{Item: updated.ToProto()}, nil
}

func (h *Handler) DeleteItem(ctx context.Context, req *pb.ItemIdRequest) (*pb.MessageResponse, error) {
	if err := h.svc.DeleteItem(ctx, req.Id); err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}
	return &pb.MessageResponse{Message: "Xóa item thành công!"}, nil
}

func (h *Handler) AddMultipleItems(ctx context.Context, req *pb.AddMultipleItemsRequest) (*pb.ItemsResponse, error) {
	// req.Items có thể nil nếu client gửi không có field — proto3 không phân biệt
	// nil vs empty slice, nên check len cũng được.
	if req.Items == nil {
		return nil, status.Error(codes.InvalidArgument, "danh sach item khong hop le")
	}
	domain := make([]Item, 0, len(req.Items))
	for _, p := range req.Items {
		domain = append(domain, FromProto(p))
	}
	saved, err := h.svc.AddMultipleItems(ctx, req.UserId, domain)
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}
	return &pb.ItemsResponse{Items: toProtoList(saved)}, nil
}

func (h *Handler) SwapItem(ctx context.Context, req *pb.SwapItemRequest) (*pb.SwapItemResponse, error) {
	if err := h.svc.SwapItem(ctx, req.ItemUuids, req.SwapUserId); err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}
	return &pb.SwapItemResponse{Message: "Swap item thành công!"}, nil
}

// toProtoList helper convert []Item → []*pb.Item. Đặt cuối file vì là private utility.
func toProtoList(items []Item) []*pb.Item {
	out := make([]*pb.Item, 0, len(items))
	for _, it := range items {
		out = append(out, it.ToProto())
	}
	return out
}
