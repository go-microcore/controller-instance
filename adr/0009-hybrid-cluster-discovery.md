# ADR-0009: Hybrid Cluster Discovery

**Status:** Accepted

## Context

Microcore Gateway supports two fundamentally different categories of upstream destinations.

The first category consists of automatically discovered Microcore service instances. Their availability and lifecycle are managed by Microcore Controller through service registration, instance heartbeats, and health status.

The second category consists of user-defined upstream clusters. Their endpoints are explicitly configured by users and may represent external services, infrastructure components, or systems that do not participate in Microcore service discovery.

These categories have different ownership and lifecycle characteristics.

Using a single discovery mechanism for both would either introduce unnecessary management requirements for explicitly configured destinations or weaken the integration between Microcore service lifecycle management and Gateway endpoint discovery.

The Gateway configuration model must therefore support both categories without exposing Envoy-specific discovery strategies as domain concepts.

## Alternatives Considered

### 1. Use EDS for All Clusters

Represent every upstream cluster through Endpoint Discovery Service (EDS), including user-defined clusters.

This approach provides a unified endpoint management mechanism and centralizes endpoint configuration in the Controller.

However, it requires the Controller to manage endpoint assignments for destinations that are already explicitly defined by users. It also introduces additional lifecycle and synchronization responsibilities without providing meaningful benefits for static or DNS-based destinations.

### 2. Use STATIC and STRICT_DNS for All Clusters

Represent both Microcore services and user-defined destinations through Envoy-native STATIC or STRICT_DNS discovery.

This approach simplifies the management of explicitly configured destinations.

However, it does not adequately integrate automatic Microcore instance discovery with Envoy's endpoint discovery mechanisms. Changes in service instance availability would require regenerating and updating cluster endpoint assignments through another mechanism.

### 3. Use a Hybrid Discovery Model

Use EDS for automatically discovered Microcore services and Envoy-native STATIC or STRICT_DNS discovery for user-defined clusters.

This approach preserves the distinction between dynamically managed service instances and explicitly configured upstream destinations.

## Decision

Microcore uses a hybrid cluster discovery model.

The discovery mechanism is selected according to the ownership and lifecycle of the upstream destination.

**Automatically discovered Microcore service clusters:**

- Use Envoy EDS.
- Their endpoints are derived from registered Microcore service instances.
- Endpoint availability reflects the instance state maintained by the Controller.
- The Controller generates the corresponding endpoint assignments.

**User-defined clusters:**

- Support STATIC and STRICT_DNS discovery.
- Their endpoints are explicitly configured through Cluster Endpoint resources.
- The Envoy adapter translates these definitions into the corresponding Envoy cluster configuration.
- Endpoint assignments are embedded directly in the generated cluster configuration rather than published as independent EDS resources.

The domain model describes the cluster's discovery intent without reproducing Envoy's discovery API.

The Envoy adapter is responsible for translating that intent into the appropriate infrastructure-specific discovery strategy.

This hybrid model is intentional. The two categories have different ownership and lifecycle semantics and do not need to use the same discovery mechanism.

## Consequences

**Benefits:**

- Automatic Microcore service discovery integrates directly with EDS.
- User-defined destinations remain explicitly configurable.
- The Controller avoids unnecessary EDS lifecycle management for user-defined endpoints.
- External destinations do not need to participate in Microcore service registration.
- Infrastructure-specific discovery strategies remain isolated within the Envoy adapter.

**Trade-offs and constraints:**

- The Envoy adapter must support multiple discovery strategies.
- Automatic service clusters and user-defined clusters require different configuration generation paths.
- Endpoint lifecycle management differs between the two cluster categories.
- Domain discovery types must remain independent of Envoy-specific resource representations.
- Additional discovery strategies may require extending the domain model and the corresponding infrastructure adapters.

## References

- ADR-0001: Infrastructure-Agnostic Gateway Model
- ADR-0002: Infrastructure Adapter Architecture
- ADR-0010: EDS for Microcore Service Clusters
- ADR-0011: Inline Endpoints for User-Defined Clusters

- [Envoy Cluster Discovery](https://www.envoyproxy.io/docs/envoy/latest/intro/arch_overview/upstream/service_discovery)
- [Envoy Endpoint Discovery Service](https://www.envoyproxy.io/docs/envoy/latest/api-v3/service/discovery/v3/eds.proto)