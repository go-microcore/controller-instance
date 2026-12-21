# ADR-0004: Centralized Gateway Configuration Management

**Status:** Accepted

## Context

Microcore requires a centralized mechanism for managing Gateway configuration across its services and infrastructure components.

Without a central configuration authority, individual Gateway instances or infrastructure-specific components could independently maintain configuration state. This would introduce the risk of configuration divergence, inconsistent routing behavior, and fragmented management responsibilities.

The Controller must provide a consistent configuration source for Gateway resources while allowing the data plane to operate independently of the application services that consume it.

The architecture must distinguish between configuration ownership and configuration execution: the Controller manages the desired Gateway configuration, while the Gateway data plane processes traffic according to the configuration it receives.

## Alternatives Considered

### 1. Distributed Gateway Configuration

Allow individual services or Gateway instances to manage their own routing, listener, and upstream configuration.

This approach distributes responsibility and may reduce the need for a central control component.

However, it introduces configuration duplication, inconsistent resource ownership, and additional coordination requirements across services.

### 2. Static Configuration Managed Outside Microcore

Maintain Gateway configuration through external files or deployment automation.

This approach can be sufficient for simple deployments but does not provide Microcore with a unified runtime configuration management mechanism.

### 3. Centralized Configuration Through Microcore Controller

Use the Controller as the authoritative management component for Gateway configuration. The Controller maintains the desired configuration and distributes its infrastructure-specific representation to the data plane.

This approach establishes a single management boundary and enables consistent configuration across managed Gateway resources.

## Decision

Microcore Controller acts as the centralized configuration authority for Gateway resources managed by Microcore.

It owns the lifecycle and relationships of Gateway configuration entities, including Listeners, Virtual Hosts, Routes, Clusters, Cluster Endpoints, TLS Profiles, TLS Certificates, and CORS Policies.

The Controller maintains the desired configuration and translates it through the appropriate infrastructure adapter.

For Envoy deployments, the Controller publishes the resulting configuration through the xDS control plane.

The Gateway data plane is responsible for applying the received configuration and processing traffic. It does not become an independent authority for Microcore's desired Gateway configuration.

This separation establishes two distinct responsibilities:

- **Control Plane:** Owns, validates, transforms, and distributes desired Gateway configuration.
- **Data Plane:** Applies received configuration and handles traffic according to that configuration.

The centralized management model does not require the data plane to depend on application services for every request. Traffic processing remains the responsibility of the Gateway itself.

## Consequences

**Benefits:**

- Gateway configuration has a clearly defined management authority.
- Resource relationships and lifecycle operations are managed consistently.
- Configuration generation is separated from traffic processing.
- Infrastructure adapters provide a controlled boundary for distributing configuration.
- Application services do not need to manage infrastructure-specific Gateway resources directly.

**Trade-offs and constraints:**

- The Controller becomes a critical component of configuration management.
- Configuration changes depend on the availability of the control plane for publication.
- The data plane must handle the distinction between its currently applied configuration and the latest desired configuration.
- Configuration validation and publication failures must be observable.
- The architecture must account for temporary control-plane unavailability without unnecessarily interrupting existing traffic processing.

## References

- ADR-0001: Infrastructure-Agnostic Gateway Model
- ADR-0002: Infrastructure Adapter Architecture
- ADR-0003: Envoy xDS as Configuration Adapter
- ADR-0005: xDS Snapshot-Based Configuration