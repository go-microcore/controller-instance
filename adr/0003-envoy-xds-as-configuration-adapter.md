# ADR-0003: Envoy xDS as Configuration Adapter

**Status:** Accepted

## Context

Microcore Controller requires a mechanism for translating its Gateway domain configuration into configuration understood by the Envoy proxy.

Envoy provides the xDS APIs for dynamic configuration of its data plane. These APIs define infrastructure-specific resources such as Listeners, RouteConfigurations, Clusters, Endpoints, and ExtensionConfigurations.

Although these resources provide the capabilities required to configure Envoy, they represent Envoy's configuration model rather than Microcore's Gateway domain model.

Using xDS resources directly as the Controller's primary configuration representation would introduce a dependency on Envoy's resource hierarchy, protobuf definitions, and API evolution.

The Controller therefore needs an integration mechanism that translates Microcore-owned configuration concepts into Envoy-native resources while preserving the separation established by the infrastructure-independent Gateway model.

## Alternatives Considered

### 1. Use Envoy xDS Resources as the Domain Model

Store and manage Envoy protobuf resources directly as the primary Gateway configuration.

This approach minimizes translation and provides access to all Envoy-specific capabilities.

However, it couples the Controller's domain model to Envoy and makes supporting other infrastructure platforms significantly more difficult.

### 2. Configure Envoy Through Static Configuration Files

Generate Envoy bootstrap and configuration files and distribute them to running proxies.

This approach is straightforward for relatively static deployments but requires an additional mechanism for configuration updates, distribution, and application without relying on Envoy's dynamic configuration APIs.

### 3. Use xDS Through a Dedicated Envoy Adapter

Translate the infrastructure-independent Gateway model into Envoy xDS resources and publish them through the xDS control plane.

This approach preserves the domain boundary while using Envoy's native dynamic configuration mechanism.

## Decision

Microcore uses xDS as the configuration interface between the Controller and Envoy.

A dedicated Envoy adapter translates Gateway domain configuration into Envoy-native xDS resources.

The adapter is responsible for generating the resources required by Envoy, including:

- Listener resources for inbound connections.
- RouteConfiguration resources for HTTP and gRPC routing.
- Cluster resources for upstream destinations.
- Endpoint resources for dynamically discovered service instances.
- ExtensionConfiguration resources for dynamically configured extensions.

The generated resources are published through the Envoy xDS control plane.

Envoy-specific resource structures, protobuf types, naming conventions, and configuration constraints remain implementation details of the Envoy adapter. They must not become dependencies of the shared Gateway domain model.

The Controller remains responsible for the desired Gateway configuration, while Envoy is responsible for applying that configuration within its data plane.

## Consequences

**Benefits:**

- Envoy receives configuration through its native dynamic configuration mechanism.
- Gateway configuration remains independent of Envoy's protobuf API.
- The Controller can manage Envoy configuration without distributing static configuration files for every change.
- Different infrastructure adapters can implement their own configuration delivery mechanisms.
- Envoy-specific capabilities can be used without exposing them throughout the domain layer.

**Trade-offs and constraints:**

- The Envoy adapter must maintain correct mappings between Microcore concepts and xDS resources.
- Changes in Envoy xDS APIs may require adapter updates.
- The adapter must account for resource dependencies and configuration consistency.
- Not every Envoy capability necessarily belongs in the Microcore Gateway domain model.
- Infrastructure-specific functionality must not silently alter the semantics of domain configuration.

## References

- ADR-0001: Infrastructure-Agnostic Gateway Model
- ADR-0002: Infrastructure Adapter Architecture
- ADR-0005: xDS Snapshot-Based Configuration
- ADR-0006: xDS Aggregated Discovery Service

- [Envoy xDS Protocol](https://www.envoyproxy.io/docs/envoy/latest/api-docs/xds_protocol)
- [Envoy API Reference](https://www.envoyproxy.io/docs/envoy/latest/api-v3/api)