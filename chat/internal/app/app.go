package app

import (
	"context"
	"errors"
	"fmt"
	"net"
	"os"
	"os/signal"
	"syscall"

	pgx_pool "github.com/GinciuuKitakaze/chat/internal/adapter/repository/postgres/pool/pgx"
	core_config "github.com/GinciuuKitakaze/chat/internal/core/config"
	core_logger "github.com/GinciuuKitakaze/chat/internal/core/logger"
	"github.com/GinciuuKitakaze/chat/internal/interceptor"
	postgres_repository "github.com/GinciuuKitakaze/chat/internal/repository/postgres"
	"github.com/GinciuuKitakaze/chat/internal/service"
	grpctransport "github.com/GinciuuKitakaze/chat/internal/transport/gRPC"
	chatpb "github.com/GinciuuKitakaze/messenger-contracts/chat/go"
	"github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"
	"go.uber.org/zap"
	"google.golang.org/grpc"
)

// App содержит основные компоненты приложения.
type App struct {
	cfg        *core_config.Config
	logger     *core_logger.Logger
	grpcServer *grpc.Server
	listener   net.Listener
	pool       *pgx_pool.Pool
}

// NewApp создаёт и инициализирует приложение.
func NewApp(ctx context.Context) (*App, error) {
	// Загружаем конфигурацию.
	cfg, err := core_config.Load()
	if err != nil {
		return nil, fmt.Errorf("load config: %w", err)
	}

	// Инициализируем общий логгер.
	logger, err := core_logger.NewLogger(cfg.Logger)
	if err != nil {
		return nil, fmt.Errorf("create logger: %w", err)
	}

	// Инициализируем пул соединений с PostgreSQL.
	pool, err := pgx_pool.NewPool(ctx, cfg.Postgres)
	if err != nil {
		logger.Error(
			"Failed to create postgres connection pool",
			zap.Error(err),
		)

		logger.Close()

		return nil, fmt.Errorf("create postgres pool: %w", err)
	}

	logger.Debug("postgres connection pool created")

	logger.Debug(
		"initializing service",
		zap.String("service", "chat"),
	)

	// Инициализируем PostgreSQL repository.
	chatRepository := postgres_repository.NewRepository(
		pool,
		logger,
	)

	// Инициализируем service-слой.
	chatService := service.NewChatService(
		chatRepository,
		logger,
	)

	// Инициализируем gRPC transport.
	chatServer := grpctransport.NewServer(
		chatService,
		logger,
	)

	// Создаём server interceptor.
	serverInterceptor := interceptor.NewServerInterceptor(logger)

	// Создаём gRPC server и подключаем unary interceptors.
	grpcServer := grpc.NewServer(
		grpc.ChainUnaryInterceptor(
			serverInterceptor.Recovery(),
			serverInterceptor.RequestID(),
			serverInterceptor.Logging(),
		),
	)

	// Регистрируем ChatService в gRPC server.
	chatpb.RegisterChatServiceServer(
		grpcServer,
		chatServer,
	)

	app := &App{
		cfg:        cfg,
		logger:     logger,
		grpcServer: grpcServer,
		pool:       pool,
	}

	// Запускаем миграции перед стартом сервера.
	if err := app.runMigrations(ctx); err != nil {
		logger.Error(
			"Failed to run migrations",
			zap.Error(err),
		)

		pool.Close()
		logger.Close()

		return nil, fmt.Errorf("run migrations: %w", err)
	}

	return app, nil
}

// Run запускает приложение и ожидает сигнал завершения.
func (a *App) Run() error {
	// Формируем адрес gRPC сервера.
	listenAddr := fmt.Sprintf(
		"%s:%s",
		a.cfg.GRPC.Host,
		a.cfg.GRPC.Port,
	)

	// Создаём TCP listener.
	listener, err := net.Listen("tcp", listenAddr)
	if err != nil {
		return fmt.Errorf(
			"listen on %s: %w",
			listenAddr,
			err,
		)
	}

	a.listener = listener

	a.logger.Info(
		"gRPC server listening",
		zap.String("addr", listenAddr),
	)

	// Запускаем gRPC server в отдельной goroutine,
	// чтобы основной поток мог ожидать сигнал завершения.
	go func() {
		if err := a.grpcServer.Serve(listener); err != nil {
			if !errors.Is(err, grpc.ErrServerStopped) {
				a.logger.Error(
					"gRPC server stopped",
					zap.Error(err),
				)
			}
		}
	}()

	// Ожидаем сигнал завершения приложения.
	quit := make(chan os.Signal, 1)

	signal.Notify(
		quit,
		syscall.SIGINT,
		syscall.SIGTERM,
	)

	defer signal.Stop(quit)

	<-quit

	return nil
}

// runMigrations запускает PostgreSQL миграции через goose.
func (a *App) runMigrations(ctx context.Context) error {
	if err := goose.SetDialect("postgres"); err != nil {
		return fmt.Errorf(
			"set postgres dialect: %w",
			err,
		)
	}

	// Goose работает через database/sql,
	// поэтому создаём совместимую обёртку над pgx pool.
	dbGoose := stdlib.OpenDBFromPool(a.pool.Pool)
	defer dbGoose.Close()

	if err := goose.UpContext(
		ctx,
		dbGoose,
		"./migrations",
	); err != nil {
		return fmt.Errorf(
			"run migrations: %w",
			err,
		)
	}

	return nil
}

// Shutdown корректно завершает работу приложения.
func (a *App) Shutdown() {
	a.logger.Info("Shutting down gRPC server...")

	// Даём текущим gRPC-запросам завершиться.
	a.grpcServer.GracefulStop()

	// Закрываем listener.
	if a.listener != nil {
		if err := a.listener.Close(); err != nil {
			a.logger.Error(
				"Failed to close listener",
				zap.Error(err),
			)
		}
	}

	// Закрываем PostgreSQL pool.
	a.pool.Close()

	// Закрываем логгер.
	a.logger.Close()
}
