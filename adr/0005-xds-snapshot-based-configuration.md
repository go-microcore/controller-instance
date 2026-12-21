# ADR-0005: xDS Snapshot-Based Configuration

**Status:** Accepted

## Context

Microcore Controller generates multiple interdependent xDS resource types to configure Envoy.

These resources include Listeners, RouteConfigurations, Clusters, Endpoints, and ExtensionConfigurations. Their relationships form a configuration graph in which individual resources may reference resources of other types.

Publishing these resources independently can expose Envoy to partially updated configurations. For example, a Listener may reference a RouteConfiguration that has not yet been published, or a RouteConfiguration may reference a Cluster that is not available.

The Controller therefore requires a configuration publication model that preserves consistency across related resource types and represents a coherent version of the desired Gateway configuration.

## Alternatives Considered

### 1. Publish Individual Resources Independently

Generate and publish each xDS resource separately whenever its underlying configuration changes.

This approach allows granular updates but makes it harder to guarantee that related resources represent the same logical configuration state.

### 2. Maintain Independent Snapshots per Resource Type

Generate separate snapshots for Listeners, Routes, Clusters, Endpoints, and extensions.

This approach provides resource-type isolation but introduces coordination requirements when resources reference one another or must be updated together.

### 3. Publish a Unified xDS Snapshot

Generate a complete configuration snapshot containing all relevant xDS resource types and publish it as one coherent configuration state.

This approach allows the Controller to validate resource relationships before publication and ensures that all resource types belong to the same generated configuration version.

## Decision

Microcore uses a unified snapshot-based configuration model for publishing Envoy xDS resources.

The Envoy adapter generates a complete snapshot representing the desired Gateway configuration.

The snapshot includes the resource types required by the managed Gateway configuration:

- Listener resources.
- RouteConfiguration resources.
- Cluster resources.
- Endpoint resources.
- ExtensionConfiguration resources.

All resources belonging to a generated configuration state are assembled into the same snapshot.

Before publication, the Controller validates the generated snapshot for structural consistency and resource dependencies.

A snapshot is published only after the complete resource set has been generated and validated successfully.

The snapshot represents one coherent desired configuration state rather than a collection of independently published resource updates.

This decision establishes snapshot generation and publication as the primary configuration update mechanism for the Envoy adapter.

## Consequences

**Benefits:**

- Related xDS resources are generated from the same configuration state.
- Resource dependencies can be validated before publication.
- The risk of exposing partially generated configuration is reduced.
- Configuration publication has a clear consistency boundary.
- The Controller can reason about configuration changes as complete desired states.

**Trade-offs and constraints:**

- Snapshot generation requires coordinating multiple resource repositories and translation steps.
- A failure during generation or validation prevents publication of the new snapshot.
- Changes to one domain resource may require regenerating a broader set of xDS resources.
- The Controller must maintain consistent resource naming and references across the snapshot.
- Snapshot consistency does not guarantee that every resource has been accepted or successfully applied by Envoy; downstream acknowledgement and error handling remain necessary.

## References

- ADR-0003: Envoy xDS as Configuration Adapter
- ADR-0004: Centralized Gateway Configuration Management
- ADR-0006: xDS Aggregated Discovery Service

- [Envoy xDS Protocol](https://www.envoyproxy.io/docs/envoy/latest/api-docs/xds_protocol)
- [go-control-plane](https://github.com/envoyproxy/go-control-plane)