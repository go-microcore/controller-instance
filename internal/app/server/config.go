// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package server

import (
	"errors"
	"fmt"
	"strings"
	"time"

	authinterceptoradapterv1 "go.microcore.dev/controller-instance/internal/adapter/inbound/grpc/interceptor/auth/v1"
	"go.microcore.dev/runtime/config/env"
	"go.microcore.dev/runtime/shutdown"
)

const (
	// DefaultServiceName is the default name of the service.
	DefaultServiceName = "microcore.dev/service/controller/server"

	// DefaultControllerInstanceAdvertisePort is the default controller instance advertise port.
	DefaultControllerInstanceAdvertisePort = 8080

	// Telemetry

	// DefaultTelemetryEnabled is the default value for enabling telemetry.
	DefaultTelemetryEnabled = false

	// DefaultTelemetryServer is the default telemetry server address.
	DefaultTelemetryServer = "localhost:4317"

	// Messaging

	// DefaultMessagingTransport is the default messaging transport.
	DefaultMessagingTransport = "redis"

	// Kafka

	// DefaultKafkaBrokers is the default Kafka brokers.
	DefaultKafkaBrokers = "localhost:9092"

	// Nats

	// DefaultNatsURL is the default NATS URL.
	DefaultNatsURL = "localhost:4222"

	// Redis

	// DefaultRedisAddr is the default Redis address.
	DefaultRedisAddr = "localhost:6379"

	// DefaultRedisPassword is the default Redis password.
	DefaultRedisPassword = "password"

	// DefaultRedisDB is the default Redis database number.
	DefaultRedisDB = 0

	// Postgres

	// DefaultPostgresHost is the default Postgres host.
	DefaultPostgresHost = "localhost"

	// DefaultPostgresPort is the default Postgres port.
	DefaultPostgresPort = "5432"

	// DefaultPostgresUser is the default Postgres user.
	DefaultPostgresUser = "postgres"

	// DefaultPostgresPassword is the default Postgres password.
	DefaultPostgresPassword = "password"

	// DefaultPostgresDB is the default Postgres database name.
	DefaultPostgresDB = "postgres"

	// DefaultPostgresSSL is the default Postgres SSL mode.
	DefaultPostgresSSL = "disable"

	// GRPC controller server

	// DefaultGRPCControllerServerHost is the default host to bind the server.
	DefaultGRPCControllerServerHost = "0.0.0.0"

	// DefaultGRPCControllerServerPort is the default port to bind the server.
	DefaultGRPCControllerServerPort = "8080"

	// DefaultGRPCControllerServerReflection is the default reflection state.
	DefaultGRPCControllerServerReflection = false

	// DefaultGRPCControllerServerSharedWriteBuffer is the default shared write buffer state.
	DefaultGRPCControllerServerSharedWriteBuffer = true

	// DefaultGRPCControllerServerWriteBufferSize is the default write buffer size in bytes.
	DefaultGRPCControllerServerWriteBufferSize = 32 * 1024 // 32KB

	// DefaultGRPCControllerServerReadBufferSize is the default read buffer size in bytes.
	DefaultGRPCControllerServerReadBufferSize = 32 * 1024 // 32KB

	// DefaultGRPCControllerServerInitialWindowSize is the default initial window size in bytes.
	DefaultGRPCControllerServerInitialWindowSize = 64 * 1024 // 64KB

	// DefaultGRPCControllerServerInitialConnWindowSize is the default initial connection window size
	// in bytes.
	DefaultGRPCControllerServerInitialConnWindowSize = 64 * 1024 // 64KB

	// DefaultGRPCControllerServerKeepaliveMaxConnectionIdle is the default maximum connection idle time
	// before sending a keepalive ping.
	DefaultGRPCControllerServerKeepaliveMaxConnectionIdle = 10 * time.Minute

	// DefaultGRPCControllerServerKeepaliveMaxConnectionAge is the default maximum connection age before
	// sending a keepalive ping.
	DefaultGRPCControllerServerKeepaliveMaxConnectionAge = 30 * time.Minute

	// DefaultGRPCControllerServerKeepaliveMaxConnectionAgeGrace is the default maximum connection age
	// grace time before forcefully closing the connection.
	DefaultGRPCControllerServerKeepaliveMaxConnectionAgeGrace = 30 * time.Second

	// DefaultGRPCControllerServerKeepaliveTime is the default time after which if the server doesn't
	// see any activity it pings the client to see if the transport is still alive.
	DefaultGRPCControllerServerKeepaliveTime = 2 * time.Minute

	// DefaultGRPCControllerServerKeepaliveTimeout is the default time after having pinged for keepalive
	// check, the server waits for a duration of Timeout and if no activity is seen even after
	// that the connection is closed.
	DefaultGRPCControllerServerKeepaliveTimeout = 10 * time.Second

	// DefaultGRPCControllerServerKeepaliveEnforcementPolicyMinTime is the default minimum amount of
	// time a client should wait before sending a keepalive ping.
	DefaultGRPCControllerServerKeepaliveEnforcementPolicyMinTime = 1 * time.Minute

	// DefaultGRPCControllerServerKeepaliveEnforcementPolicyPermitWithoutStream is the default value for
	// whether the server allows keepalive pings even when there are no active streams(RPCs).
	DefaultGRPCControllerServerKeepaliveEnforcementPolicyPermitWithoutStream = true

	// DefaultGRPCControllerServerMaxRecvMsgSize is the default maximum message size in bytes that the
	// server can receive.
	DefaultGRPCControllerServerMaxRecvMsgSize = 1 * 1024 * 1024 // 1MB

	// DefaultGRPCControllerServerMaxSendMsgSize is the default maximum message size in bytes that the
	// server can send.
	DefaultGRPCControllerServerMaxSendMsgSize = 2 * 1024 * 1024 // 2MB

	// DefaultGRPCControllerServerMaxConcurrentStreams is the default maximum number of concurrent streams
	// that the server can handle.
	DefaultGRPCControllerServerMaxConcurrentStreams = 200

	// DefaultGRPCControllerServerConnectionTimeout is the default connection timeout duration.
	DefaultGRPCControllerServerConnectionTimeout = 10 * time.Second

	// DefaultGRPCControllerServerMaxHeaderListSize is the default maximum size of the header list in bytes.
	DefaultGRPCControllerServerMaxHeaderListSize = 16 * 1024 // 16KB

	// DefaultGRPCControllerServerHeaderTableSize is the default size of the header table in bytes.
	DefaultGRPCControllerServerHeaderTableSize = 4 * 1024 // 4KB

	// DefaultGRPCControllerServerNumStreamWorkers is the default number of stream workers to process incoming streams.
	DefaultGRPCControllerServerNumStreamWorkers = 0

	// DefaultGRPCControllerServerWaitForHandlers is the default value for whether the server should wait for
	// handlers to complete before shutting down.
	DefaultGRPCControllerServerWaitForHandlers = true

	// GRPC xDS server

	// DefaultGRPCXDSServerHost is the default host to bind the server.
	DefaultGRPCXDSServerHost = "0.0.0.0"

	// DefaultGRPCXDSServerPort is the default port to bind the server.
	DefaultGRPCXDSServerPort = "8080"

	// DefaultGRPCXDSServerReflection is the default reflection state.
	DefaultGRPCXDSServerReflection = false

	// DefaultGRPCXDSServerSharedWriteBuffer is the default shared write buffer state.
	DefaultGRPCXDSServerSharedWriteBuffer = true

	// DefaultGRPCXDSServerWriteBufferSize is the default write buffer size in bytes.
	DefaultGRPCXDSServerWriteBufferSize = 32 * 1024 // 32KB

	// DefaultGRPCXDSServerReadBufferSize is the default read buffer size in bytes.
	DefaultGRPCXDSServerReadBufferSize = 32 * 1024 // 32KB

	// DefaultGRPCXDSServerInitialWindowSize is the default initial window size in bytes.
	DefaultGRPCXDSServerInitialWindowSize = 64 * 1024 // 64KB

	// DefaultGRPCXDSServerInitialConnWindowSize is the default initial connection window size
	// in bytes.
	DefaultGRPCXDSServerInitialConnWindowSize = 64 * 1024 // 64KB

	// DefaultGRPCXDSServerKeepaliveMaxConnectionIdle is the default maximum connection idle time
	// before sending a keepalive ping.
	DefaultGRPCXDSServerKeepaliveMaxConnectionIdle = 10 * time.Minute

	// DefaultGRPCXDSServerKeepaliveMaxConnectionAge is the default maximum connection age before
	// sending a keepalive ping.
	DefaultGRPCXDSServerKeepaliveMaxConnectionAge = 30 * time.Minute

	// DefaultGRPCXDSServerKeepaliveMaxConnectionAgeGrace is the default maximum connection age
	// grace time before forcefully closing the connection.
	DefaultGRPCXDSServerKeepaliveMaxConnectionAgeGrace = 30 * time.Second

	// DefaultGRPCXDSServerKeepaliveTime is the default time after which if the server doesn't
	// see any activity it pings the client to see if the transport is still alive.
	DefaultGRPCXDSServerKeepaliveTime = 30 * time.Second

	// DefaultGRPCXDSServerKeepaliveTimeout is the default time after having pinged for keepalive
	// check, the server waits for a duration of Timeout and if no activity is seen even after
	// that the connection is closed.
	DefaultGRPCXDSServerKeepaliveTimeout = 5 * time.Second

	// DefaultGRPCXDSServerKeepaliveEnforcementPolicyMinTime is the default minimum amount of
	// time a client should wait before sending a keepalive ping.
	DefaultGRPCXDSServerKeepaliveEnforcementPolicyMinTime = 30 * time.Second

	// DefaultGRPCXDSServerKeepaliveEnforcementPolicyPermitWithoutStream is the default value for
	// whether the server allows keepalive pings even when there are no active streams(RPCs).
	DefaultGRPCXDSServerKeepaliveEnforcementPolicyPermitWithoutStream = true

	// DefaultGRPCXDSServerMaxRecvMsgSize is the default maximum message size in bytes that the
	// server can receive.
	DefaultGRPCXDSServerMaxRecvMsgSize = 1 * 1024 * 1024 // 1MB

	// DefaultGRPCXDSServerMaxSendMsgSize is the default maximum message size in bytes that the
	// server can send.
	DefaultGRPCXDSServerMaxSendMsgSize = 2 * 1024 * 1024 // 2MB

	// DefaultGRPCXDSServerMaxConcurrentStreams is the default maximum number of concurrent streams
	// that the server can handle.
	DefaultGRPCXDSServerMaxConcurrentStreams = 200

	// DefaultGRPCXDSServerConnectionTimeout is the default connection timeout duration.
	DefaultGRPCXDSServerConnectionTimeout = 10 * time.Second

	// DefaultGRPCXDSServerMaxHeaderListSize is the default maximum size of the header list in bytes.
	DefaultGRPCXDSServerMaxHeaderListSize = 16 * 1024 // 16KB

	// DefaultGRPCXDSServerHeaderTableSize is the default size of the header table in bytes.
	DefaultGRPCXDSServerHeaderTableSize = 4 * 1024 // 4KB

	// DefaultGRPCXDSServerNumStreamWorkers is the default number of stream workers to process incoming streams.
	DefaultGRPCXDSServerNumStreamWorkers = 0

	// DefaultGRPCXDSServerWaitForHandlers is the default value for whether the server should wait for
	// handlers to complete before shutting down.
	DefaultGRPCXDSServerWaitForHandlers = true
)

// ErrAuthJWTKeyTooShort signals that the JWT key is shorter than the required minimum.
var ErrAuthJWTKeyTooShort = errors.New("jwt access key too short")

type (
	// Config defines the server configuration.
	Config struct {
		Service              *ConfigService
		Controller           *ControllerConfig
		AuthJWTKey           []byte
		Telemetry            *TelemetryConfig
		Kafka                *KafkaConfig
		Nats                 *NatsConfig
		Redis                *RedisConfig
		Messaging            *MessagingConfig
		Postgres             *PostgresConfig
		GRPCControllerServer *GRPCServerConfig
		GRPCXDSServer        *GRPCServerConfig
	}

	// ConfigService contains service configuration.
	ConfigService struct {
		Name string
	}

	// ControllerConfig defines the controller configuration.
	ControllerConfig struct {
		Token             string
		InstranceAdverise *ControllerInstranceAdveriseConfig
	}

	// ControllerInstranceAdveriseConfig defines the controller instance adverise configuration.
	ControllerInstranceAdveriseConfig struct {
		Host string
		Port uint32
	}

	// TelemetryConfig defines the telemetry configuration.
	TelemetryConfig struct {
		Enabled bool
		Server  string
	}

	// RedisConfig defines the Redis configuration.
	RedisConfig struct {
		Addr     string
		Password string
		DB       int
	}

	// MessagingConfig defines the messaging configuration.
	MessagingConfig struct {
		Transport string
	}

	// KafkaConfig defines the Kafka configuration.
	KafkaConfig struct {
		Brokers []string
	}

	// NatsConfig defines the NATS configuration.
	NatsConfig struct {
		URL string
	}

	// PostgresConfig defines the Postgres configuration.
	PostgresConfig struct {
		Host     string
		Port     string
		User     string
		Password string
		DB       string
		SSL      string
	}

	// GRPCServerConfig defines the GRPC server configuration.
	GRPCServerConfig struct {
		Host                                          string
		Port                                          string
		Reflection                                    bool
		SharedWriteBuffer                             bool
		WriteBufferSize                               int
		ReadBufferSize                                int
		InitialWindowSize                             int32
		InitialConnWindowSize                         int32
		KeepaliveMaxConnectionIdle                    time.Duration
		KeepaliveMaxConnectionAge                     time.Duration
		KeepaliveMaxConnectionAgeGrace                time.Duration
		KeepaliveTime                                 time.Duration
		KeepaliveTimeout                              time.Duration
		KeepaliveEnforcementPolicyMinTime             time.Duration
		KeepaliveEnforcementPolicyPermitWithoutStream bool
		MaxRecvMsgSize                                int
		MaxSendMsgSize                                int
		MaxConcurrentStreams                          uint32
		ConnectionTimeout                             time.Duration
		HeaderTableSize                               uint32
		NumStreamWorkers                              uint32
	}
)

// NewConfig creates and validates a server configuration.
func NewConfig() (*Config, error) {
	var err error

	config := &Config{
		Service: &ConfigService{
			Name: env.StrDefault("SERVICE_NAME", DefaultServiceName),
		},
		Controller: &ControllerConfig{
			Token: "",
			InstranceAdverise: &ControllerInstranceAdveriseConfig{
				Host: "",
				Port: env.Uint32Default(
					"CONTROLLER_INSTANCE_ADVERTISE_PORT",
					DefaultControllerInstanceAdvertisePort,
				),
			},
		},
		AuthJWTKey: []byte{},
		Telemetry: &TelemetryConfig{
			Enabled: env.BoolDefault("TELEMETRY_ENABLED", DefaultTelemetryEnabled),
			Server:  env.StrDefault("TELEMETRY_SERVER", DefaultTelemetryServer),
		},
		Kafka: &KafkaConfig{
			Brokers: strings.Split(env.StrDefault("KAFKA_BROKERS", DefaultKafkaBrokers), ","),
		},
		Nats: &NatsConfig{
			URL: env.StrDefault("NATS_URL", DefaultNatsURL),
		},
		Redis: &RedisConfig{
			Addr:     env.StrDefault("REDIS_ADDR", DefaultRedisAddr),
			Password: env.StrDefault("REDIS_PASSWORD", DefaultRedisPassword),
			DB:       env.IntDefault("REDIS_DB", DefaultRedisDB),
		},
		Messaging: &MessagingConfig{
			Transport: env.StrDefault("MESSAGING_TRANSPORT", DefaultMessagingTransport),
		},
		Postgres: &PostgresConfig{
			Host:     env.StrDefault("POSTGRES_HOST", DefaultPostgresHost),
			Port:     env.StrDefault("POSTGRES_PORT", DefaultPostgresPort),
			User:     env.StrDefault("POSTGRES_USER", DefaultPostgresUser),
			Password: env.StrDefault("POSTGRES_PASSWORD", DefaultPostgresPassword),
			DB:       env.StrDefault("POSTGRES_DB", DefaultPostgresDB),
			SSL:      env.StrDefault("POSTGRES_SSL", DefaultPostgresSSL),
		},
		GRPCControllerServer: &GRPCServerConfig{
			Host: env.StrDefault(
				"GRPC_CONTROLLER_SERVER_HOST",
				DefaultGRPCControllerServerHost,
			),
			Port: env.StrDefault(
				"GRPC_CONTROLLER_SERVER_PORT",
				DefaultGRPCControllerServerPort,
			),
			Reflection: env.BoolDefault(
				"GRPC_CONTROLLER_SERVER_REFLECTION",
				DefaultGRPCControllerServerReflection,
			),
			SharedWriteBuffer: env.BoolDefault(
				"GRPC_CONTROLLER_SERVER_SHARED_WRITE_BUFFER",
				DefaultGRPCControllerServerSharedWriteBuffer,
			),
			WriteBufferSize: env.IntDefault(
				"GRPC_CONTROLLER_SERVER_WRITE_BUFFER_SIZE",
				DefaultGRPCControllerServerWriteBufferSize,
			),
			ReadBufferSize: env.IntDefault(
				"GRPC_CONTROLLER_SERVER_READ_BUFFER_SIZE",
				DefaultGRPCControllerServerReadBufferSize,
			),
			InitialWindowSize: env.Int32Default(
				"GRPC_CONTROLLER_SERVER_INITIAL_WINDOW_SIZE",
				DefaultGRPCControllerServerInitialWindowSize,
			),
			InitialConnWindowSize: env.Int32Default(
				"GRPC_CONTROLLER_SERVER_INITIAL_CONN_WINDOW_SIZE",
				DefaultGRPCControllerServerInitialConnWindowSize,
			),
			KeepaliveMaxConnectionIdle: env.DurDefault(
				"GRPC_CONTROLLER_SERVER_KEEPALIVE_MAX_CONNECTION_IDLE",
				DefaultGRPCControllerServerKeepaliveMaxConnectionIdle,
			),
			KeepaliveMaxConnectionAge: env.DurDefault(
				"GRPC_CONTROLLER_SERVER_KEEPALIVE_MAX_CONNECTION_AGE",
				DefaultGRPCControllerServerKeepaliveMaxConnectionAge,
			),
			KeepaliveMaxConnectionAgeGrace: env.DurDefault(
				"GRPC_CONTROLLER_SERVER_KEEPALIVE_MAX_CONNECTION_AGE_GRACE",
				DefaultGRPCControllerServerKeepaliveMaxConnectionAgeGrace,
			),
			KeepaliveTime: env.DurDefault(
				"GRPC_CONTROLLER_SERVER_KEEPALIVE_TIME",
				DefaultGRPCControllerServerKeepaliveTime,
			),
			KeepaliveTimeout: env.DurDefault(
				"GRPC_CONTROLLER_SERVER_KEEPALIVE_TIMEOUT",
				DefaultGRPCControllerServerKeepaliveTimeout,
			),
			KeepaliveEnforcementPolicyMinTime: env.DurDefault(
				"GRPC_CONTROLLER_SERVER_KEEPALIVE_ENFORCEMENT_POLICY_MIN_TIME",
				DefaultGRPCControllerServerKeepaliveEnforcementPolicyMinTime,
			),
			KeepaliveEnforcementPolicyPermitWithoutStream: env.BoolDefault(
				"GRPC_CONTROLLER_SERVER_KEEPALIVE_ENFORCEMENT_POLICY_PERMIT_WITHOUT_STREAM",
				DefaultGRPCControllerServerKeepaliveEnforcementPolicyPermitWithoutStream,
			),
			MaxRecvMsgSize: env.IntDefault(
				"GRPC_CONTROLLER_SERVER_MAX_RECV_MSG_SIZE",
				DefaultGRPCControllerServerMaxRecvMsgSize,
			),
			MaxSendMsgSize: env.IntDefault(
				"GRPC_CONTROLLER_SERVER_MAX_SEND_MSG_SIZE",
				DefaultGRPCControllerServerMaxSendMsgSize,
			),
			MaxConcurrentStreams: env.Uint32Default(
				"GRPC_CONTROLLER_SERVER_MAX_CONCURRENT_STREAMS",
				DefaultGRPCControllerServerMaxConcurrentStreams,
			),
			ConnectionTimeout: env.DurDefault(
				"GRPC_CONTROLLER_SERVER_CONNECTION_TIMEOUT",
				DefaultGRPCControllerServerConnectionTimeout,
			),
			HeaderTableSize: env.Uint32Default(
				"GRPC_CONTROLLER_SERVER_HEADER_TABLE_SIZE",
				DefaultGRPCControllerServerHeaderTableSize,
			),
			NumStreamWorkers: env.Uint32Default(
				"GRPC_CONTROLLER_SERVER_NUM_STREAM_WORKERS",
				DefaultGRPCControllerServerNumStreamWorkers,
			),
		},
		GRPCXDSServer: &GRPCServerConfig{
			Host: env.StrDefault(
				"GRPC_XDS_SERVER_HOST",
				DefaultGRPCXDSServerHost,
			),
			Port: env.StrDefault(
				"GRPC_XDS_SERVER_PORT",
				DefaultGRPCXDSServerPort,
			),
			Reflection: env.BoolDefault(
				"GRPC_XDS_SERVER_REFLECTION",
				DefaultGRPCXDSServerReflection,
			),
			SharedWriteBuffer: env.BoolDefault(
				"GRPC_XDS_SERVER_SHARED_WRITE_BUFFER",
				DefaultGRPCXDSServerSharedWriteBuffer,
			),
			WriteBufferSize: env.IntDefault(
				"GRPC_XDS_SERVER_WRITE_BUFFER_SIZE",
				DefaultGRPCXDSServerWriteBufferSize,
			),
			ReadBufferSize: env.IntDefault(
				"GRPC_XDS_SERVER_READ_BUFFER_SIZE",
				DefaultGRPCXDSServerReadBufferSize,
			),
			InitialWindowSize: env.Int32Default(
				"GRPC_XDS_SERVER_INITIAL_WINDOW_SIZE",
				DefaultGRPCXDSServerInitialWindowSize,
			),
			InitialConnWindowSize: env.Int32Default(
				"GRPC_XDS_SERVER_INITIAL_CONN_WINDOW_SIZE",
				DefaultGRPCXDSServerInitialConnWindowSize,
			),
			KeepaliveMaxConnectionIdle: env.DurDefault(
				"GRPC_XDS_SERVER_KEEPALIVE_MAX_CONNECTION_IDLE",
				DefaultGRPCXDSServerKeepaliveMaxConnectionIdle,
			),
			KeepaliveMaxConnectionAge: env.DurDefault(
				"GRPC_XDS_SERVER_KEEPALIVE_MAX_CONNECTION_AGE",
				DefaultGRPCXDSServerKeepaliveMaxConnectionAge,
			),
			KeepaliveMaxConnectionAgeGrace: env.DurDefault(
				"GRPC_XDS_SERVER_KEEPALIVE_MAX_CONNECTION_AGE_GRACE",
				DefaultGRPCXDSServerKeepaliveMaxConnectionAgeGrace,
			),
			KeepaliveTime: env.DurDefault(
				"GRPC_XDS_SERVER_KEEPALIVE_TIME",
				DefaultGRPCXDSServerKeepaliveTime,
			),
			KeepaliveTimeout: env.DurDefault(
				"GRPC_XDS_SERVER_KEEPALIVE_TIMEOUT",
				DefaultGRPCXDSServerKeepaliveTimeout,
			),
			KeepaliveEnforcementPolicyMinTime: env.DurDefault(
				"GRPC_XDS_SERVER_KEEPALIVE_ENFORCEMENT_POLICY_MIN_TIME",
				DefaultGRPCXDSServerKeepaliveEnforcementPolicyMinTime,
			),
			KeepaliveEnforcementPolicyPermitWithoutStream: env.BoolDefault(
				"GRPC_XDS_SERVER_KEEPALIVE_ENFORCEMENT_POLICY_PERMIT_WITHOUT_STREAM",
				DefaultGRPCXDSServerKeepaliveEnforcementPolicyPermitWithoutStream,
			),
			MaxRecvMsgSize: env.IntDefault(
				"GRPC_XDS_SERVER_MAX_RECV_MSG_SIZE",
				DefaultGRPCXDSServerMaxRecvMsgSize,
			),
			MaxSendMsgSize: env.IntDefault(
				"GRPC_XDS_SERVER_MAX_SEND_MSG_SIZE",
				DefaultGRPCXDSServerMaxSendMsgSize,
			),
			MaxConcurrentStreams: env.Uint32Default(
				"GRPC_XDS_SERVER_MAX_CONCURRENT_STREAMS",
				DefaultGRPCXDSServerMaxConcurrentStreams,
			),
			ConnectionTimeout: env.DurDefault(
				"GRPC_XDS_SERVER_CONNECTION_TIMEOUT",
				DefaultGRPCXDSServerConnectionTimeout,
			),
			HeaderTableSize: env.Uint32Default(
				"GRPC_XDS_SERVER_HEADER_TABLE_SIZE",
				DefaultGRPCXDSServerHeaderTableSize,
			),
			NumStreamWorkers: env.Uint32Default(
				"GRPC_XDS_SERVER_NUM_STREAM_WORKERS",
				DefaultGRPCXDSServerNumStreamWorkers,
			),
		},
	}

	if config.AuthJWTKey, err = env.BytesB64("AUTH_JWT_KEY"); err != nil {
		return nil, newConfigError(err)
	}

	if len(config.AuthJWTKey) < authinterceptoradapterv1.JWTSignKeyMinLen {
		return nil, newConfigError(
			fmt.Errorf(
				"%w: must be at least %d bytes",
				ErrAuthJWTKeyTooShort,
				authinterceptoradapterv1.JWTSignKeyMinLen,
			),
		)
	}

	if config.Controller.Token, err = env.Str("CONTROLLER_TOKEN"); err != nil {
		return nil, newConfigError(err)
	}

	if config.Controller.InstranceAdverise.Host, err = env.Str("CONTROLLER_INSTANCE_ADVERTISE_HOST"); err != nil {
		return nil, newConfigError(err)
	}

	return config, nil
}

// newConfigError wraps a configuration error as a shutdown exit reason.
func newConfigError(err error) error {
	return shutdown.NewExitReason(
		shutdown.ExitConfigError,
		err,
	)
}
