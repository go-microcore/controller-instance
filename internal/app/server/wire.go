//go:build wireinject

// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package server

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/ThreeDotsLabs/watermill/message"
	xdscache "github.com/envoyproxy/go-control-plane/pkg/cache/v3"
	xdsserver "github.com/envoyproxy/go-control-plane/pkg/server/v3"
	"github.com/google/wire"
	controllerservicev1 "go.microcore.dev/controller-contract/gen/microcore/controller/service/v1"
	instancesgrpcv1a "go.microcore.dev/controller-instance/internal/adapter/inbound/grpc/handler/v1/instances"
	authinterceptoradapterv1 "go.microcore.dev/controller-instance/internal/adapter/inbound/grpc/interceptor/auth/v1"
	methodsmessv1a "go.microcore.dev/controller-instance/internal/adapter/inbound/messaging/handler/v1/methods"
	controllerclientworker "go.microcore.dev/controller-sdk/client/worker"
	actionsrepopostgresoa "go.microcore.dev/controller-service/pkg/adapter/outbound/actions/repository/postgres"
	clusterendpointsrepopostgresoa "go.microcore.dev/controller-service/pkg/adapter/outbound/cluster_endpoints/repository/postgres"
	clustersrepopostgresoa "go.microcore.dev/controller-service/pkg/adapter/outbound/clusters/repository/postgres"
	corspoliciesrepopostgresoa "go.microcore.dev/controller-service/pkg/adapter/outbound/cors_policies/repository/postgres"
	instancesrepopostgresoa "go.microcore.dev/controller-service/pkg/adapter/outbound/instances/repository/postgres"
	listenersrepopostgresoa "go.microcore.dev/controller-service/pkg/adapter/outbound/listeners/repository/postgres"
	methodsrepopostgresoa "go.microcore.dev/controller-service/pkg/adapter/outbound/methods/repository/postgres"
	routesrepopostgresoa "go.microcore.dev/controller-service/pkg/adapter/outbound/routes/repository/postgres"
	servicesrepopostgresoa "go.microcore.dev/controller-service/pkg/adapter/outbound/services/repository/postgres"
	tlscertsrepopostgresoa "go.microcore.dev/controller-service/pkg/adapter/outbound/tls_certificates/repository/postgres"
	tlsprofilesrepopostgresoa "go.microcore.dev/controller-service/pkg/adapter/outbound/tls_profiles/repository/postgres"
	virtualhostsrepopostgresoa "go.microcore.dev/controller-service/pkg/adapter/outbound/virtual_hosts/repository/postgres"
	xdsprojectionoa "go.microcore.dev/controller-service/pkg/adapter/outbound/xds/projection"
	xdsreconcileroa "go.microcore.dev/controller-service/pkg/adapter/outbound/xds/reconciler"
	xdssyncoa "go.microcore.dev/controller-service/pkg/adapter/outbound/xds/sync/redis"
	instancesip "go.microcore.dev/controller-service/pkg/port/inbound/instances"
	methodsip "go.microcore.dev/controller-service/pkg/port/inbound/methods"
	actionsrepoop "go.microcore.dev/controller-service/pkg/port/outbound/actions/repository"
	clusterendpointsrepoop "go.microcore.dev/controller-service/pkg/port/outbound/cluster_endpoints/repository"
	clustersrepoop "go.microcore.dev/controller-service/pkg/port/outbound/clusters/repository"
	corspoliciesrepoop "go.microcore.dev/controller-service/pkg/port/outbound/cors_policies/repository"
	instancesrepoop "go.microcore.dev/controller-service/pkg/port/outbound/instances/repository"
	listenersrepoop "go.microcore.dev/controller-service/pkg/port/outbound/listeners/repository"
	methodsrepoop "go.microcore.dev/controller-service/pkg/port/outbound/methods/repository"
	routesrepoop "go.microcore.dev/controller-service/pkg/port/outbound/routes/repository"
	servicesrepoop "go.microcore.dev/controller-service/pkg/port/outbound/services/repository"
	tlscertsrepoop "go.microcore.dev/controller-service/pkg/port/outbound/tls_certificates/repository"
	tlsprofilesrepoop "go.microcore.dev/controller-service/pkg/port/outbound/tls_profiles/repository"
	virtualhostsrepoop "go.microcore.dev/controller-service/pkg/port/outbound/virtual_hosts/repository"
	xdsprojectionop "go.microcore.dev/controller-service/pkg/port/outbound/xds/projection"
	xdsreconcilerop "go.microcore.dev/controller-service/pkg/port/outbound/xds/reconciler"
	xdssyncop "go.microcore.dev/controller-service/pkg/port/outbound/xds/sync"
	instancess "go.microcore.dev/controller-service/pkg/services/instances"
	methodss "go.microcore.dev/controller-service/pkg/services/methods"
	"go.microcore.dev/runtime/db/postgres"
	postgresclient "go.microcore.dev/runtime/db/postgres/client"
	"go.microcore.dev/runtime/db/redis"
	redisclient "go.microcore.dev/runtime/db/redis/client"
	"go.microcore.dev/runtime/log"
	"go.microcore.dev/runtime/messaging"
	kafkapub "go.microcore.dev/runtime/messaging/publisher/kafka"
	natspub "go.microcore.dev/runtime/messaging/publisher/nats"
	redispub "go.microcore.dev/runtime/messaging/publisher/redis"
	kafkasub "go.microcore.dev/runtime/messaging/subscriber/kafka"
	natssub "go.microcore.dev/runtime/messaging/subscriber/nats"
	redissub "go.microcore.dev/runtime/messaging/subscriber/redis"
	"go.microcore.dev/runtime/telemetry"
	grpcclient "go.microcore.dev/runtime/transport/grpc/client"
	grpcclientcore "go.microcore.dev/runtime/transport/grpc/client/core"
	grpcserver "go.microcore.dev/runtime/transport/grpc/server"
	grpcservercore "go.microcore.dev/runtime/transport/grpc/server/core"
	grpcserverlistener "go.microcore.dev/runtime/transport/grpc/server/listener"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/health"
	healthpb "google.golang.org/grpc/health/grpc_health_v1"
	"google.golang.org/grpc/keepalive"
	"google.golang.org/protobuf/reflect/protoreflect"
)

const (
	messagingServiceGroup = "controller:control"
)

type (
	grpcsrvmanager struct {
		controller grpcserver.Manager
		xds        grpcserver.Manager
	}
)

func Init(ctx context.Context, opts *Options) (*Server, error) {
	wire.Build(
		NewConfig,
		newLogger,
		newTelemetryManager,
		newPostgresManager,
		newRedisManager,
		newMessagingManager,
		newGRPCServerManager,
		newGRPCHealthServer,
		// Controller
		newControllerClientWorker,
		// Outbound adapter
		newServicesRepositoryOutboundAdapter,
		newActionsRepositoryOutboundAdapter,
		newInstancesRepositoryOutboundAdapter,
		newMethodsRepositoryOutboundAdapter,
		newListenersRepositoryOutboundAdapter,
		newTLSCertificatesRepositoryOutboundAdapter,
		newTLSProfilesRepositoryOutboundAdapter,
		newClusterEndpointsRepositoryOutboundAdapter,
		newClustersRepositoryOutboundAdapter,
		newCORSPoliciesRepositoryOutboundAdapter,
		newRoutesRepositoryOutboundAdapter,
		newVirtualHostsRepositoryOutboundAdapter,
		newXDSProjectionOutboundAdapter,
		newXDSReconcilerOutboundAdapter,
		newXDSSyncOutboundAdapter,
		// xDS
		newXDSCache,
		newXDSServer,
		// Service
		newInstancesService,
		newMethodsService,
		// GRPC handler
		newInstancesGRPCHandler,
		// Messaging handlers
		newMethodsMessagingHandler,
		// GRPC interceptor
		newAuthGRPCInterceptor,

		newServer,
	)
	return nil, nil
}

func newLogger(
	cfg *Config,
) *slog.Logger {
	return log.New(cfg.Service.Name)
}

func newTelemetryManager(
	ctx context.Context,
	cfg *Config,
) (telemetry.Manager, error) {
	if cfg.Telemetry.Enabled {
		manager, err := telemetry.NewDefaultInsecureOtlpGrpc(
			ctx,
			cfg.Telemetry.Server,
			cfg.Service.Name,
		)
		if err != nil {
			return nil, fmt.Errorf("init telemetry manager: %w", err)
		}
		return manager, nil
	}
	return nil, nil
}

func newPostgresManager(
	cfg *Config,
	telemetryManager telemetry.Manager,
) (postgres.Manager, error) {
	manager, err := postgres.New(
		postgres.WithClientOptions(
			postgresclient.WithPostgresDSN(
				fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=%s",
					cfg.Postgres.Host,
					cfg.Postgres.Port,
					cfg.Postgres.User,
					cfg.Postgres.Password,
					cfg.Postgres.DB,
					cfg.Postgres.SSL,
				),
			),
		),
	)
	if err != nil {
		return nil, fmt.Errorf("init postgres manager: %w", err)
	}
	if cfg.Telemetry.Enabled {
		if err := manager.SetTelemetryManager(telemetryManager); err != nil {
			return nil, fmt.Errorf("init postgres manager: set telemetry manager: %w", err)
		}
	}
	return manager, nil
}

func newRedisManager(
	cfg *Config,
	telemetryManager telemetry.Manager,
) (redis.Manager, error) {
	manager := redis.New(
		redis.WithClientOptions(
			redisclient.WithAddr(cfg.Redis.Addr),
			redisclient.WithPassword(cfg.Redis.Password),
			redisclient.WithDB(cfg.Redis.DB),
		),
	)
	if cfg.Telemetry.Enabled {
		if err := manager.SetTelemetryManager(telemetryManager); err != nil {
			return nil, fmt.Errorf("init redis manager: set telemetry manager: %w", err)
		}
	}
	return manager, nil
}

func newMessagingManager(
	ctx context.Context,
	cfg *Config,
	telemetryManager telemetry.Manager,
) (messaging.Manager, error) {
	var (
		servicesubscriber message.Subscriber
		servicepublisher  message.Publisher
		err               error
	)

	switch cfg.Messaging.Transport {
	case "_kafka":
		servicesubscriber, err = kafkasub.New(
			messagingServiceGroup,
			kafkasub.WithBrokers(cfg.Kafka.Brokers),
		)
		if err != nil {
			return nil, fmt.Errorf("init messaging kafka service subscriber: %w", err)
		}

		servicepublisher, err = kafkapub.New(
			kafkapub.WithBrokers(cfg.Kafka.Brokers),
		)
		if err != nil {
			return nil, fmt.Errorf("init messaging kafka service publisher: %w", err)
		}
	case "_nats":
		servicesubscriber, err = natssub.New(
			messagingServiceGroup,
			natssub.WithURL(cfg.Nats.URL),
		)
		if err != nil {
			return nil, fmt.Errorf("init messaging nats service subscriber: %w", err)
		}

		servicepublisher, err = natspub.New(
			natspub.WithURL(cfg.Nats.URL),
		)
		if err != nil {
			return nil, fmt.Errorf("init messaging nats service publisher: %w", err)
		}
	case "redis":
		serviceSubscriberManager := redis.New(
			redis.WithClientOptions(
				redisclient.WithAddr(cfg.Redis.Addr),
				redisclient.WithPassword(cfg.Redis.Password),
				redisclient.WithDB(cfg.Redis.DB),
			),
			redis.WithoutShutdownHandler(),
		)

		servicePublisherManager := redis.New(
			redis.WithClientOptions(
				redisclient.WithAddr(cfg.Redis.Addr),
				redisclient.WithPassword(cfg.Redis.Password),
				redisclient.WithDB(cfg.Redis.DB),
			),
			redis.WithoutShutdownHandler(),
		)

		if cfg.Telemetry.Enabled {
			if err := serviceSubscriberManager.SetTelemetryManager(telemetryManager); err != nil {
				return nil, fmt.Errorf("init messaging service subscriber redis manager: set telemetry manager: %w", err)
			}
			if err := servicePublisherManager.SetTelemetryManager(telemetryManager); err != nil {
				return nil, fmt.Errorf("init messaging service publisher redis manager: set telemetry manager: %w", err)
			}
		}

		servicesubscriber, err = redissub.New(
			messagingServiceGroup,
			redissub.WithClient(
				serviceSubscriberManager.Client(),
			),
		)
		if err != nil {
			return nil, fmt.Errorf("init messaging redis service subscriber: %w", err)
		}

		servicepublisher, err = redispub.New(
			redispub.WithClient(
				servicePublisherManager.Client(),
			),
		)
		if err != nil {
			return nil, fmt.Errorf("init messaging redis service publisher: %w", err)
		}

	default:
		return nil, fmt.Errorf("messaging transport not implemented: %s", cfg.Messaging.Transport)
	}

	service, err := messaging.New(
		messaging.WithSubscriber(servicesubscriber),
		messaging.WithPublisher(servicepublisher),
	)
	if err != nil {
		return nil, fmt.Errorf("init messaging service manager: %w", err)
	}

	if cfg.Telemetry.Enabled {
		service.SetTelemetryManager(telemetryManager)
	}

	return service, nil
}

func newGRPCServerManager(
	cfg *Config,
	telemetryManager telemetry.Manager,
	authInterceptor authinterceptoradapterv1.Interceptor,
) (*grpcsrvmanager, error) {
	controller, err := grpcserver.New(
		grpcserver.WithListenerOptions(
			grpcserverlistener.WithHostname(cfg.GRPCControllerServer.Host),
			grpcserverlistener.WithPort(cfg.GRPCControllerServer.Port),
		),
		grpcserver.WithCoreOptions(
			grpcservercore.WithSharedWriteBuffer(cfg.GRPCControllerServer.SharedWriteBuffer),
			grpcservercore.WithWriteBufferSize(cfg.GRPCControllerServer.WriteBufferSize),
			grpcservercore.WithReadBufferSize(cfg.GRPCControllerServer.ReadBufferSize),
			grpcservercore.WithInitialWindowSize(cfg.GRPCControllerServer.InitialWindowSize),
			grpcservercore.WithInitialConnWindowSize(cfg.GRPCControllerServer.InitialConnWindowSize),
			grpcservercore.WithKeepaliveParams(
				keepalive.ServerParameters{
					MaxConnectionIdle:     cfg.GRPCControllerServer.KeepaliveMaxConnectionIdle,
					MaxConnectionAge:      cfg.GRPCControllerServer.KeepaliveMaxConnectionAge,
					MaxConnectionAgeGrace: cfg.GRPCControllerServer.KeepaliveMaxConnectionAgeGrace,
					Time:                  cfg.GRPCControllerServer.KeepaliveTime,
					Timeout:               cfg.GRPCControllerServer.KeepaliveTimeout,
				},
			),
			grpcservercore.WithKeepaliveEnforcementPolicy(
				keepalive.EnforcementPolicy{
					MinTime:             cfg.GRPCControllerServer.KeepaliveEnforcementPolicyMinTime,
					PermitWithoutStream: cfg.GRPCControllerServer.KeepaliveEnforcementPolicyPermitWithoutStream,
				},
			),
			grpcservercore.WithMaxRecvMsgSize(cfg.GRPCControllerServer.MaxRecvMsgSize),
			grpcservercore.WithMaxSendMsgSize(cfg.GRPCControllerServer.MaxSendMsgSize),
			grpcservercore.WithMaxConcurrentStreams(cfg.GRPCControllerServer.MaxConcurrentStreams),
			grpcservercore.WithChainUnaryInterceptor(
				grpcserver.UnaryRecoveryInterceptor,
				grpcserver.UnaryClientInfoInterceptor,
				grpcserver.UnaryDomainInterceptor(cfg.Service.Name),
				grpcserver.UnaryTelemetryInterceptor(telemetryManager),
				grpcserver.UnaryLoggingInterceptor,
				grpcserver.UnaryErrorsInterceptor,
				authInterceptor.UnaryHandle,
			),
			grpcservercore.WithChainStreamInterceptor(
				grpcserver.StreamRecoveryInterceptor,
				grpcserver.StreamContextInterceptor,
				grpcserver.StreamDomainInterceptor(cfg.Service.Name),
				grpcserver.StreamTelemetryInterceptor(telemetryManager),
				grpcserver.StreamLoggingInterceptor,
				grpcserver.StreamErrorsInterceptor,
				authInterceptor.StreamHandle,
			),
			grpcservercore.WithConnectionTimeout(cfg.GRPCControllerServer.ConnectionTimeout),
			grpcservercore.WithMaxHeaderListSize(DefaultGRPCControllerServerMaxHeaderListSize),
			grpcservercore.WithHeaderTableSize(cfg.GRPCControllerServer.HeaderTableSize),
			grpcservercore.WithNumStreamWorkers(cfg.GRPCControllerServer.NumStreamWorkers),
			grpcservercore.WithWaitForHandlers(DefaultGRPCControllerServerWaitForHandlers),
		),
	)
	if err != nil {
		return nil, fmt.Errorf("init controller grpc server: %w", err)
	}

	xds, err := grpcserver.New(
		grpcserver.WithListenerOptions(
			grpcserverlistener.WithHostname(cfg.GRPCXDSServer.Host),
			grpcserverlistener.WithPort(cfg.GRPCXDSServer.Port),
		),
		grpcserver.WithCoreOptions(
			grpcservercore.WithSharedWriteBuffer(cfg.GRPCXDSServer.SharedWriteBuffer),
			grpcservercore.WithWriteBufferSize(cfg.GRPCXDSServer.WriteBufferSize),
			grpcservercore.WithReadBufferSize(cfg.GRPCXDSServer.ReadBufferSize),
			grpcservercore.WithInitialWindowSize(cfg.GRPCXDSServer.InitialWindowSize),
			grpcservercore.WithInitialConnWindowSize(cfg.GRPCXDSServer.InitialConnWindowSize),
			grpcservercore.WithKeepaliveParams(
				keepalive.ServerParameters{
					MaxConnectionIdle:     cfg.GRPCXDSServer.KeepaliveMaxConnectionIdle,
					MaxConnectionAge:      cfg.GRPCXDSServer.KeepaliveMaxConnectionAge,
					MaxConnectionAgeGrace: cfg.GRPCXDSServer.KeepaliveMaxConnectionAgeGrace,
					Time:                  cfg.GRPCXDSServer.KeepaliveTime,
					Timeout:               cfg.GRPCXDSServer.KeepaliveTimeout,
				},
			),
			grpcservercore.WithKeepaliveEnforcementPolicy(
				keepalive.EnforcementPolicy{
					MinTime:             cfg.GRPCXDSServer.KeepaliveEnforcementPolicyMinTime,
					PermitWithoutStream: cfg.GRPCXDSServer.KeepaliveEnforcementPolicyPermitWithoutStream,
				},
			),
			grpcservercore.WithMaxRecvMsgSize(cfg.GRPCXDSServer.MaxRecvMsgSize),
			grpcservercore.WithMaxSendMsgSize(cfg.GRPCXDSServer.MaxSendMsgSize),
			grpcservercore.WithMaxConcurrentStreams(cfg.GRPCXDSServer.MaxConcurrentStreams),
			grpcservercore.WithChainUnaryInterceptor(
				grpcserver.UnaryRecoveryInterceptor,
				grpcserver.UnaryDomainInterceptor(cfg.Service.Name),
				grpcserver.UnaryTelemetryInterceptor(telemetryManager),
				grpcserver.UnaryLoggingInterceptor,
				grpcserver.UnaryErrorsInterceptor,
			),
			grpcservercore.WithChainStreamInterceptor(
				grpcserver.StreamRecoveryInterceptor,
				grpcserver.StreamContextInterceptor,
				grpcserver.StreamDomainInterceptor(cfg.Service.Name),
				grpcserver.StreamTelemetryInterceptor(telemetryManager),
				grpcserver.StreamLoggingInterceptor,
				grpcserver.StreamErrorsInterceptor,
			),
			grpcservercore.WithConnectionTimeout(cfg.GRPCXDSServer.ConnectionTimeout),
			grpcservercore.WithMaxHeaderListSize(DefaultGRPCXDSServerMaxHeaderListSize),
			grpcservercore.WithHeaderTableSize(cfg.GRPCXDSServer.HeaderTableSize),
			grpcservercore.WithNumStreamWorkers(cfg.GRPCXDSServer.NumStreamWorkers),
			grpcservercore.WithWaitForHandlers(DefaultGRPCXDSServerWaitForHandlers),
		),
	)
	if err != nil {
		return nil, fmt.Errorf("init xds grpc server: %w", err)
	}

	if cfg.GRPCControllerServer.Reflection {
		controller.EnableReflection()
	}

	if cfg.GRPCXDSServer.Reflection {
		xds.EnableReflection()
	}

	return &grpcsrvmanager{
		controller: controller,
		xds:        xds,
	}, nil
}

func newGRPCHealthServer(
	grpcsrvmanager *grpcsrvmanager,
) (*health.Server, error) {
	server := health.NewServer()

	healthpb.RegisterHealthServer(
		grpcsrvmanager.controller.Core(),
		server,
	)

	server.SetServingStatus(
		"",
		healthpb.HealthCheckResponse_NOT_SERVING,
	)

	return server, nil
}

// Controller

func newControllerClientWorker(
	cfg *Config,
	opts *Options,
	telemetryManager telemetry.Manager,
) (controllerclientworker.Worker, error) {
	// Create client manager
	clientManager, err := grpcclient.New(
		"localhost:"+cfg.GRPCControllerServer.Port,
		grpcclient.WithCoreOptions(
			grpcclientcore.WithTransportCredentials(insecure.NewCredentials()),
			grpcclientcore.WithChainUnaryInterceptor(
				grpcclient.UnaryTelemetryInterceptor(telemetryManager),
			),
			grpcclientcore.WithChainStreamInterceptor(
				grpcclient.StreamTelemetryInterceptor(telemetryManager),
			),
		),
	)
	if err != nil {
		return nil, fmt.Errorf("new controller instances grpc client manager: %w", err)
	}

	// Create client worker
	clientWorker, err := controllerclientworker.Init(
		&controllerclientworker.Options{
			ClientManager: clientManager,
			Token:         cfg.Controller.Token,
			Name:          opts.Name,
			Version:       opts.Version,
			ServiceDescriptors: []protoreflect.FileDescriptor{
				controllerservicev1.File_microcore_controller_service_v1_instances_proto,
			},
			Host:     cfg.Controller.InstranceAdverise.Host,
			Port:     cfg.Controller.InstranceAdverise.Port,
			System:   true,
			Platform: true,
		},
	)
	if err != nil {
		return nil, fmt.Errorf("init controller client worker: %w", err)
	}

	return clientWorker, nil
}

// Outbound adapter

func newServicesRepositoryOutboundAdapter(
	postgresManager postgres.Manager,
) (servicesrepoop.Repository, error) {
	adapter, err := servicesrepopostgresoa.Init(
		&servicesrepopostgresoa.Options{
			PostgresManager: postgresManager,
		},
	)
	if err != nil {
		return nil, fmt.Errorf("init services repository outbound adapter: %w", err)
	}
	return adapter, nil
}

func newActionsRepositoryOutboundAdapter(
	postgresManager postgres.Manager,
) (actionsrepoop.Repository, error) {
	adapter, err := actionsrepopostgresoa.Init(
		&actionsrepopostgresoa.Options{
			PostgresManager: postgresManager,
		},
	)
	if err != nil {
		return nil, fmt.Errorf("init actions repository outbound adapter: %w", err)
	}
	return adapter, nil
}

func newInstancesRepositoryOutboundAdapter(
	postgresManager postgres.Manager,
) (instancesrepoop.Repository, error) {
	adapter, err := instancesrepopostgresoa.Init(
		&instancesrepopostgresoa.Options{
			PostgresManager: postgresManager,
		},
	)
	if err != nil {
		return nil, fmt.Errorf("init instances repository outbound adapter: %w", err)
	}
	return adapter, nil
}

func newMethodsRepositoryOutboundAdapter(
	postgresManager postgres.Manager,
) (methodsrepoop.Repository, error) {
	adapter, err := methodsrepopostgresoa.Init(
		&methodsrepopostgresoa.Options{
			PostgresManager: postgresManager,
		},
	)
	if err != nil {
		return nil, fmt.Errorf("init methods repository outbound adapter: %w", err)
	}
	return adapter, nil
}

func newListenersRepositoryOutboundAdapter(
	postgresManager postgres.Manager,
) (listenersrepoop.Repository, error) {
	adapter, err := listenersrepopostgresoa.Init(
		&listenersrepopostgresoa.Options{
			PostgresManager: postgresManager,
		},
	)
	if err != nil {
		return nil, fmt.Errorf("init listeners repository outbound adapter: %w", err)
	}
	return adapter, nil
}

func newTLSCertificatesRepositoryOutboundAdapter(
	postgresManager postgres.Manager,
) (tlscertsrepoop.Repository, error) {
	adapter, err := tlscertsrepopostgresoa.Init(
		&tlscertsrepopostgresoa.Options{
			PostgresManager: postgresManager,
		},
	)
	if err != nil {
		return nil, fmt.Errorf("init tls certificates repository outbound adapter: %w", err)
	}
	return adapter, nil
}

func newTLSProfilesRepositoryOutboundAdapter(
	postgresManager postgres.Manager,
) (tlsprofilesrepoop.Repository, error) {
	adapter, err := tlsprofilesrepopostgresoa.Init(
		&tlsprofilesrepopostgresoa.Options{
			PostgresManager: postgresManager,
		},
	)
	if err != nil {
		return nil, fmt.Errorf("init tls profiles repository outbound adapter: %w", err)
	}
	return adapter, nil
}

func newClusterEndpointsRepositoryOutboundAdapter(
	postgresManager postgres.Manager,
) (clusterendpointsrepoop.Repository, error) {
	adapter, err := clusterendpointsrepopostgresoa.Init(
		&clusterendpointsrepopostgresoa.Options{
			PostgresManager: postgresManager,
		},
	)
	if err != nil {
		return nil, fmt.Errorf("init cluster endpoints repository outbound adapter: %w", err)
	}
	return adapter, nil
}

func newClustersRepositoryOutboundAdapter(
	postgresManager postgres.Manager,
) (clustersrepoop.Repository, error) {
	adapter, err := clustersrepopostgresoa.Init(
		&clustersrepopostgresoa.Options{
			PostgresManager: postgresManager,
		},
	)
	if err != nil {
		return nil, fmt.Errorf("init clusters repository outbound adapter: %w", err)
	}
	return adapter, nil
}

func newCORSPoliciesRepositoryOutboundAdapter(
	postgresManager postgres.Manager,
) (corspoliciesrepoop.Repository, error) {
	adapter, err := corspoliciesrepopostgresoa.Init(
		&corspoliciesrepopostgresoa.Options{
			PostgresManager: postgresManager,
		},
	)
	if err != nil {
		return nil, fmt.Errorf("init cors policies repository outbound adapter: %w", err)
	}
	return adapter, nil
}

func newRoutesRepositoryOutboundAdapter(
	postgresManager postgres.Manager,
) (routesrepoop.Repository, error) {
	adapter, err := routesrepopostgresoa.Init(
		&routesrepopostgresoa.Options{
			PostgresManager: postgresManager,
		},
	)
	if err != nil {
		return nil, fmt.Errorf("init routes repository outbound adapter: %w", err)
	}
	return adapter, nil
}

func newVirtualHostsRepositoryOutboundAdapter(
	postgresManager postgres.Manager,
) (virtualhostsrepoop.Repository, error) {
	adapter, err := virtualhostsrepopostgresoa.Init(
		&virtualhostsrepopostgresoa.Options{
			PostgresManager: postgresManager,
		},
	)
	if err != nil {
		return nil, fmt.Errorf("init virtual hosts repository outbound adapter: %w", err)
	}
	return adapter, nil
}

func newXDSProjectionOutboundAdapter(
	instancesRepository instancesrepoop.Repository,
	listenersRepository listenersrepoop.Repository,
	tlsCertificatesRepository tlscertsrepoop.Repository,
	tlsProfilesRepository tlsprofilesrepoop.Repository,
	clusterEndpointsRepository clusterendpointsrepoop.Repository,
	clustersRepository clustersrepoop.Repository,
	corsPoliciesRepository corspoliciesrepoop.Repository,
	routesRepository routesrepoop.Repository,
	virtualHostsRepository virtualhostsrepoop.Repository,
	xdsCache xdscache.SnapshotCache,
) (xdsprojectionop.Projection, error) {
	adapter, err := xdsprojectionoa.Init(
		&xdsprojectionoa.Options{
			InstancesRepository:        instancesRepository,
			ListenersRepository:        listenersRepository,
			TLSCertificatesRepository:  tlsCertificatesRepository,
			TLSProfilesRepository:      tlsProfilesRepository,
			ClusterEndpointsRepository: clusterEndpointsRepository,
			ClustersRepository:         clustersRepository,
			CORSPoliciesRepository:     corsPoliciesRepository,
			RoutesRepository:           routesRepository,
			VirtualHostsRepository:     virtualHostsRepository,
			Snapshot:                   xdsCache,
		},
	)
	if err != nil {
		return nil, fmt.Errorf("init xds projection outbound adapter: %w", err)
	}

	return adapter, nil
}

func newXDSReconcilerOutboundAdapter() (xdsreconcilerop.Reconciler, error) {
	adapter, err := xdsreconcileroa.Init()
	if err != nil {
		return nil, fmt.Errorf("init xds reconciler outbound adapter: %w", err)
	}
	return adapter, nil
}

func newXDSSyncOutboundAdapter(
	redisManager redis.Manager,
) (xdssyncop.Sync, error) {
	adapter, err := xdssyncoa.Init(
		&xdssyncoa.Options{
			RedisManager: redisManager,
		},
	)
	if err != nil {
		return nil, fmt.Errorf("init xds sync outbound adapter: %w", err)
	}
	return adapter, nil
}

// xDS

func newXDSCache(
	logger *slog.Logger,
) xdscache.SnapshotCache {
	return xdscache.NewSnapshotCache(
		true,
		xdsNodeHash{},
		&xdsCacheLogger{
			Logger: logger,
		},
	)
}

func newXDSServer(
	ctx context.Context,
	logger *slog.Logger,
	xdsCache xdscache.SnapshotCache,
) xdsserver.Server {
	return xdsserver.NewServer(
		ctx,
		xdsCache,
		&xdsCallbacks{
			Logger: log.New("app/server/xds"),
		},
	)
}

// Service

func newInstancesService(
	cfg *Config,
	servicesRepository servicesrepoop.Repository,
	actionsRepository actionsrepoop.Repository,
	instancesRepository instancesrepoop.Repository,
	methodsRepository methodsrepoop.Repository,
	xdsSync xdssyncop.Sync,
	messagingManager messaging.Manager,
) (instancesip.Instances, error) {
	// Create service
	service, err := instancess.Init(
		&instancess.Options{
			ServicesRepository:  servicesRepository,
			ActionsRepository:   actionsRepository,
			InstancesRepository: instancesRepository,
			MethodsRepository:   methodsRepository,
			XDSSync:             xdsSync,
			MessagingManager:    messagingManager,
		},
	)
	if err != nil {
		return nil, fmt.Errorf("init instances service: %w", err)
	}

	return service, nil
}

func newMethodsService(
	repository methodsrepoop.Repository,
) (methodsip.Methods, error) {
	// Create service
	service, err := methodss.Init(
		&methodss.Options{
			Repository: repository,
		},
	)
	if err != nil {
		return nil, fmt.Errorf("init methods service: %w", err)
	}

	return service, nil
}

// GRPC handler

func newInstancesGRPCHandler(
	service instancesip.Instances,
) (controllerservicev1.InstancesServiceServer, error) {
	h, err := instancesgrpcv1a.Init(
		&instancesgrpcv1a.Options{
			Service: service,
		},
	)
	if err != nil {
		return nil, fmt.Errorf("init instances grpc handler: %w", err)
	}
	return h, nil
}

// Messaging handlers

func newMethodsMessagingHandler(
	service methodsip.Methods,
	messagingManager messaging.Manager,
) (methodsmessv1a.Methods, error) {
	handler, err := methodsmessv1a.Init(
		&methodsmessv1a.Options{
			Service:          service,
			MessagingManager: messagingManager,
		},
	)
	if err != nil {
		return nil, fmt.Errorf("init methods messaging handler: %w", err)
	}
	return handler, nil
}

// GRPC interceptor

func newAuthGRPCInterceptor(
	config *Config,
) (authinterceptoradapterv1.Interceptor, error) {
	interceptor, err := authinterceptoradapterv1.Init(
		&authinterceptoradapterv1.Options{
			Key: config.AuthJWTKey,
			Descriptors: []protoreflect.ServiceDescriptor{
				controllerservicev1.File_microcore_controller_service_v1_instances_proto.Services().Get(0),
			},
		},
	)
	if err != nil {
		return nil, fmt.Errorf("init auth grpc interceptor: %w", err)
	}

	return interceptor, nil
}

func newServer(
	config *Config,
	logger *slog.Logger,
	grpcsrvmanager *grpcsrvmanager,
	grpcHealthServer *health.Server,
	controllerWorker controllerclientworker.Worker,
	messagingManager messaging.Manager,
	// GRPC handlers
	instancesGRPCHandler controllerservicev1.InstancesServiceServer,
	// Messaging handler
	methodsMessagingHandler methodsmessv1a.Methods,
	// Services
	instancesService instancesip.Instances,
	// xDS
	xdsServer xdsserver.Server,
	xdsProjection xdsprojectionop.Projection,
	xdsReconciler xdsreconcilerop.Reconciler,
	xdsSync xdssyncop.Sync,
) *Server {
	return &Server{
		Config: config,
		Logger: logger,
		Controller: &Controller{
			Worker: controllerWorker,
		},
		Transport: &Transport{
			GRPC: &GRPCTransport{
				ServerManager: grpcsrvmanager.controller,
				HealthServer:  grpcHealthServer,
				Handler: &GRPCTransportHandler{
					Instances: instancesGRPCHandler,
				},
			},
			XDS: &XDSTransport{
				ServerManager: grpcsrvmanager.xds,
				Server:        xdsServer,
			},
			Messaging: &MessagingTransport{
				Manager: messagingManager,
				Handler: &MessagingTransportHandler{
					Methods: methodsMessagingHandler,
				},
			},
		},
		InstancesService: instancesService,
		XDS: &XDS{
			Projection: xdsProjection,
			Reconciler: xdsReconciler,
			Sync:       xdsSync,
		},
	}
}
