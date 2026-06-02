package app

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/DANG-PH/item-service-go/internal/config"
	"github.com/DANG-PH/item-service-go/internal/item"
	itemmysql "github.com/DANG-PH/item-service-go/internal/item/mysql"
	pb "github.com/DANG-PH/item-service-go/internal/protocol/pb"
	grpcserver "github.com/DANG-PH/item-service-go/internal/transport/grpc"
	httpserver "github.com/DANG-PH/item-service-go/internal/transport/http"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	gormlogger "gorm.io/gorm/logger"
)

type App struct {
	cfg        *config.Config
	log        *slog.Logger
	db         *gorm.DB
	grpcServer *grpcserver.Server
	httpServer *httpserver.HealthServer
}

func New(cfg *config.Config, log *slog.Logger) (*App, error) {
	// 1. Open DB.
	db, err := gorm.Open(mysql.Open(cfg.DB.DSN()), &gorm.Config{
		Logger: gormlogger.Default.LogMode(gormlogger.Warn),
	})
	if err != nil {
		return nil, fmt.Errorf("connect db: %w", err)
	}
	sqlDB, err := db.DB()
	if err != nil {
		return nil, fmt.Errorf("get sql.DB: %w", err)
	}
	sqlDB.SetMaxOpenConns(50)
	sqlDB.SetMaxIdleConns(10)
	log.Info("db connected", "host", cfg.DB.Host, "name", cfg.DB.Name)

	// 2. Wire deps.
	repo := itemmysql.NewRepository(db)
	svc := item.NewService(repo)
	handler := item.NewHandler(svc)

	// 3. gRPC server.
	gs := grpcserver.NewServer(log, cfg.GRPCPort)
	pb.RegisterItemServiceServer(gs.GRPC(), handler)

	// 4. HTTP healthcheck server.
	hs := httpserver.NewHealthServer(log, cfg.HTTPPort)

	return &App{
		cfg:        cfg,
		log:        log,
		db:         db,
		grpcServer: gs,
		httpServer: hs,
	}, nil
}

// Run chạy gRPC + HTTP song song. Trả về khi 1 trong 2 lỗi hoặc ctx hủy.
func (a *App) Run(ctx context.Context) error {
	errCh := make(chan error, 2)

	go func() { errCh <- a.grpcServer.Run(ctx) }()
	go func() { errCh <- a.httpServer.Run(ctx) }()

	// Chờ lỗi từ 1 trong 2 server, hoặc ctx cancel.
	// Khi ctx hủy → cả 2 server sẽ tự graceful stop (vì cùng dùng ctx).
	select {
	case err := <-errCh:
		return err
	case <-ctx.Done():
		// Đợi cả 2 server stop xong.
		<-errCh
		<-errCh
		return nil
	}
}

func (a *App) Shutdown(_ context.Context) error {
	a.log.Info("closing db")
	if sqlDB, err := a.db.DB(); err == nil {
		_ = sqlDB.Close()
	}
	return nil
}
