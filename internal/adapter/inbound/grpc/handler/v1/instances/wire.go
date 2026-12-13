//go:build wireinject

// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package instances

import (
	"log/slog"

	"github.com/google/wire"
	controllerservicev1 "go.microcore.dev/controller-contract/gen/microcore/controller/service/v1"
	"go.microcore.dev/controller-service/pkg/port/inbound/instances"
	"go.microcore.dev/runtime/log"
)

type Options struct {
	Service instances.Instances
}

func Init(opts *Options) (controllerservicev1.InstancesServiceServer, error) {
	wire.Build(
		newLogger,
		newHandler,
	)
	return nil, nil
}

func newLogger() *slog.Logger {
	return log.New("adapter/inbound/grpc/handler/control/v1/instances")
}

func newHandler(
	opts *Options,
	logger *slog.Logger,
) controllerservicev1.InstancesServiceServer {
	return NewAdapter(
		&AdapterConfig{
			Logger:  logger,
			Service: opts.Service,
		},
	)
}
