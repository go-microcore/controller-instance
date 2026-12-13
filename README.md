# Microcore Controller Instance

[![Build](https://github.com/go-microcore/controller-instance/actions/workflows/release.yaml/badge.svg)](https://github.com/go-microcore/controller-instance/actions/workflows/release.yaml)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](https://opensource.org/licenses/MIT)
[![Docker Pulls](https://img.shields.io/docker/pulls/microcorelab/controller-instance.svg)](https://hub.docker.com/r/microcorelab/controller-instance)

> **⚠️ Release Candidate — Not Production Ready**
>
> This project is currently in Release Candidate (RC) status and is not yet recommended for production use. The core architecture and public APIs are established, but the project is still undergoing production hardening, including further testing, operational validation, and refinement of edge cases. The current release is intended for evaluation, development, experimentation, and early adoption. Production readiness is planned for a future stable release.

Controller Instance handles the registration and monitoring of Microcore service instances. It accepts service names, versions, and Protobuf contracts, providing the Controller with the information needed to manage and discover services. Each registration creates a service instance with a unique identifier, while periodic heartbeats track its availability. As part of the Microcore control plane, Controller keeps Envoy routing configuration up to date, enabling services to be discovered and reached automatically. It provides protected APIs for service registration and heartbeat reporting, while controller catalog management is handled by a separate component.

## Features

- Service registration
  - Register service instances in the Microcore Controller
  - Provide service names, versions, and Protobuf contracts
  - Receive a unique identifier for each registered instance
- Instance monitoring
  - Receive periodic heartbeats from registered instances
  - Track instance availability
  - Detect instances that stop responding
- Service discovery
  - Keep track of registered service instances
  - Provide service information to Envoy for traffic routing
  - Update routing configuration when services change
- Control plane
  - Manage communication between the Microcore Controller and Envoy
  - Deliver dynamic configuration through the Envoy xDS API
  - Keep routing information up to date
- Security
  - Protect service registration and heartbeat APIs
  - Require authentication for incoming requests
- Integration
  - Connect Microcore services to the Controller and Envoy
  - Provide the information needed for service discovery and traffic routing
  - Does not handle business logic or controller catalog management

## Documentation

[https://microcore.dev/services/controller/instance](https://microcore.dev/services/controller/instance)

## License

This project is licensed under the terms of the [MIT License](LICENSE).

Copyright © 2026 Microcore