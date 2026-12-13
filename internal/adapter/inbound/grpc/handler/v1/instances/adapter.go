// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package instances

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/google/uuid"
	controllerservicev1 "go.microcore.dev/controller-contract/gen/microcore/controller/service/v1"
	"go.microcore.dev/controller-service/pkg/port/inbound/instances"
	"google.golang.org/protobuf/types/known/emptypb"
)

type (
	// AdapterConfig provides instances GRPC adapter handler configuration.
	AdapterConfig struct {
		Logger  *slog.Logger
		Service instances.Instances
	}

	// Adapter handles instances gRPC requests.
	Adapter struct {
		controllerservicev1.UnimplementedInstancesServiceServer
		logger  *slog.Logger
		service instances.Instances
	}
)

// NewAdapter creates a new instance of the adapter.
func NewAdapter(config *AdapterConfig) controllerservicev1.InstancesServiceServer {
	return &Adapter{
		logger:  config.Logger,
		service: config.Service,
	}
}

// RegisterInstance register a new instance from the request data.
func (a *Adapter) RegisterInstance(
	ctx context.Context,
	req *controllerservicev1.RegisterInstanceRequest,
) (*controllerservicev1.RegisterInstanceResponse, error) {
	// Create instance
	instance, err := a.service.Register(
		ctx,
		instances.RegisterData{
			Name:               req.GetName(),
			Version:            req.GetVersion(),
			ServiceDescriptors: req.GetServices(),
			Host:               req.GetHost(),
			Port:               req.GetPort(),
			SystemFlag:         req.GetSystem(),
			PlatformFlag:       req.GetPlatform(),
		},
	)
	if err != nil {
		return nil, fmt.Errorf("register instance: %w", err)
	}

	return &controllerservicev1.RegisterInstanceResponse{
		Id: instance.ID.String(),
	}, nil
}

// HeartbeatInstance updates the instance heartbeat.
func (a *Adapter) HeartbeatInstance(
	ctx context.Context,
	req *controllerservicev1.HeartbeatInstanceRequest,
) (*emptypb.Empty, error) {
	// Parse id
	id, err := uuid.Parse(req.GetId())
	if err != nil {
		return nil, ErrInvalidID
	}

	// Reactivate instance
	if err := a.service.Heartbeat(
		ctx,
		id,
	); err != nil {
		return nil, fmt.Errorf("update instance: %w", err)
	}

	return &emptypb.Empty{}, nil
}
