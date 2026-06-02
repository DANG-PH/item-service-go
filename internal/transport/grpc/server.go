package grpc

import (
	"context"
	"fmt"
	"log/slog"
	"net"

	"google.golang.org/grpc"
)

// Server bọc *grpc.Server kèm lifecycle (listen + graceful shutdown).
// Tách lớp này để app.go không phải quản trực tiếp net.Listen/Serve.
type Server struct {
	log  *slog.Logger
	s    *grpc.Server
	port string
}

func NewServer(log *slog.Logger, port string) *Server {
	// Chưa add interceptor (logger/recovery) — sẽ thêm sau khi cần.
	// Nếu muốn add ngay: grpc.NewServer(grpc.ChainUnaryInterceptor(...))
	s := grpc.NewServer()
	return &Server{log: log, s: s, port: port}
}

// GRPC trả về *grpc.Server thô để app.go gọi pb.RegisterItemServiceServer(s, handler).
func (s *Server) GRPC() *grpc.Server { return s.s }

// Run block cho đến khi ctx hủy hoặc Serve lỗi.
func (s *Server) Run(ctx context.Context) error {
	lis, err := net.Listen("tcp", ":"+s.port)
	if err != nil {
		return fmt.Errorf("listen: %w", err)
	}
	s.log.Info("gRPC server listening", "port", s.port)

	errCh := make(chan error, 1)
	go func() { errCh <- s.s.Serve(lis) }()

	select {
	case <-ctx.Done():
		s.log.Info("gRPC server shutting down")
		s.s.GracefulStop() // đợi RPC đang chạy xong, không nhận RPC mới
		return nil
	case err := <-errCh:
		return err
	}
}
