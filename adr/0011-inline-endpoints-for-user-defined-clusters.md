# ADR-0011: Inline Endpoints for User-Defined Clusters

**Status:** Accepted

## Context

Microcore Gateway supports user-defined upstream clusters whose destinations are explicitly configured through Cluster and Cluster Endpoint resources.

Unlike automatically discovered Microcore services, these destinations do not participate in Microcore's service instance registration and availability lifecycle.

Their endpoint definitions are part of the user-managed Gateway configuration. Requiring them to use the same endpoint discovery lifecycle as Microcore services would introduce unnecessary indirection and additional configuration management responsibilities.

Envoy supports STATIC and STRICT_DNS clusters with inline endpoint assignments, allowing the cluster and its configured destinations to be represented together.

The architecture must preserve the distinction between explicitly configured destinations and dynamically discovered Microcore service instances.

## Alternatives Considered

### 1. Use EDS for User-Defined Clusters

Publish user-defined endpoint assignments as independent EDS resources.

This approach provides a uniform endpoint discovery mechanism across all clusters.

However, it introduces additional resource management and synchronization requirements for endpoints that are already explicitly defined in the Controller's configuration model.

### 2. Use Inline LoadAssignment for STATIC and STRICT_DNS Clusters

Include configured endpoints directly in the corresponding Envoy Cluster resource through an inline LoadAssignment.

This approach keeps user-defined cluster configuration self-contained and avoids introducing a separate EDS lifecycle for explicitly managed endpoints.

### 3. Use DNS Discovery Exclusively

Require all user-defined clusters to use STRICT_DNS and configure destinations through DNS names.

This approach simplifies endpoint configuration for DNS-based destinations but removes support for explicitly configured static addresses and ports.

## Decision

User-defined clusters use Envoy-native STATIC or STRICT_DNS discovery with inline LoadAssignment.

The Controller maintains user-defined Cluster and Cluster Endpoint resources as part of its Gateway configuration model.

The Envoy adapter translates these resources into a Cluster resource containing the corresponding inline endpoint assignment.

The selected discovery type determines how Envoy interprets the configured destinations:

- STATIC clusters use explicitly configured network endpoints.
- STRICT_DNS clusters use DNS-based endpoint resolution.

These clusters do not publish independent EDS endpoint resources.

The domain model expresses the intended discovery behavior and configured destinations. Envoy-specific cluster and endpoint representations remain the responsibility of the Envoy adapter.

This decision preserves the distinction between user-managed upstream destinations and automatically discovered Microcore service instances.

## Consequences

**Benefits:**

- User-defined cluster configuration remains self-contained.
- Explicitly configured endpoints do not require a separate EDS lifecycle.
- Both static and DNS-based destinations are supported.
- The Controller avoids unnecessary endpoint discovery coordination.
- Automatic Microcore service discovery remains independent from user-defined cluster management.

**Trade-offs and constraints:**

- Changes to user-defined endpoints require regenerating and publishing the corresponding Cluster configuration.
- Endpoint configuration is coupled to the lifecycle of its parent Cluster resource.
- STATIC and STRICT_DNS have different runtime resolution semantics.
- The Envoy adapter must generate valid inline LoadAssignment resources for supported discovery types.
- User-defined clusters do not automatically inherit Microcore service instance availability management.

## References

- ADR-0009: Hybrid Cluster Discovery
- ADR-0010: EDS for Microcore Service Clusters

- [Envoy Cluster Discovery](https://www.envoyproxy.io/docs/envoy/latest/intro/arch_overview/upstream/service_discovery)
- [Envoy Cluster API](https://www.envoyproxy.io/docs/envoy/latest/api-v3/config/cluster/v3/cluster.proto)
- [Envoy Endpoint API](https://www.envoyproxy.io/docs/envoy/latest/api-v3/config/endpoint/v3/endpoint.proto)