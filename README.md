# Microcore Controller Instance

[![Build](https://github.com/go-microcore/controller-instance/actions/workflows/release.yaml/badge.svg)](https://github.com/go-microcore/controller-instance/actions/workflows/release.yaml)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](https://opensource.org/licenses/MIT)
[![Docker Pulls](https://img.shields.io/docker/pulls/microcorelab/controller-instance.svg)](https://hub.docker.com/r/microcorelab/controller-instance)

> **⚠️ Release Candidate — Not Production Ready**
>
> This project is currently in Release Candidate (RC) status and is not yet recommended for production use. The core architecture and public APIs are established, but the project is still undergoing production hardening, including further testing, operational validation, and refinement of edge cases. The current release is intended for evaluation, development, experimentation, and early adoption. Production readiness is planned for a future stable release.

Controller Instance handles service registration, instance monitoring, service discovery, and gateway configuration management within the Microcore platform. It accepts service names, versions, and Protobuf contracts, providing the Controller with the information needed to manage and discover services. Each registration creates a service instance with a unique identifier, while periodic heartbeats track its availability.

As part of the Microcore control plane, Controller manages gateway resources, including listeners, virtual hosts, routes, clusters, cluster endpoints, CORS policies, TLS profiles, and certificates. It translates the desired gateway configuration into Envoy xDS resources and keeps Envoy configuration synchronized with the current platform state, enabling dynamic traffic routing and service discovery.

Controller provides protected APIs for service registration, heartbeat reporting, and gateway management. Business logic remains within individual services, while service catalog management is handled by a separate component.

## Features

- Service registration
  - Register service instances with the Microcore Controller
  - Provide service names, versions, and Protobuf contracts
  - Assign a unique identifier to each registered instance
- Instance monitoring
  - Receive periodic heartbeats from registered instances
  - Track instance availability and health status
  - Detect stale and unresponsive instances
- Service discovery
  - Maintain an inventory of registered service instances
  - Provide service instance information for Envoy endpoint discovery
  - Update service endpoints when instance availability changes
- Gateway management
  - Manage listeners and virtual hosts
  - Configure routes and upstream clusters
  - Manage cluster endpoints and load balancing settings
  - Configure CORS policies
  - Manage TLS profiles and certificates
  - Validate and synchronize gateway configuration changes
- Control plane
  - Manage communication between the Microcore Controller and Envoy
  - Deliver dynamic configuration through the Envoy xDS API
  - Generate and publish listeners, routes, clusters, endpoints, and extension configurations
  - Keep Envoy configuration synchronized with the current platform state
- Security
  - Protect service registration and heartbeat APIs
  - Require authentication for incoming requests
- Integration
  - Connect Microcore services to the Controller and Envoy
  - Provide service discovery and gateway configuration capabilities
  - Keep business logic within individual services
  - Does not manage the service catalog or its administrative lifecycle

## Documentation

[https://microcore.dev/services/controller/instance](https://microcore.dev/services/controller/instance)

## License

This project is licensed under the terms of the [MIT License](LICENSE).

Copyright © 2026 Microcore