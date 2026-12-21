# ADR-0007: xDS Resource Consistency

**Status:** Accepted

## Context

Envoy configuration consists of multiple resource types that reference one another.

For example, Listener resources reference RouteConfigurations, RouteConfigurations reference Clusters, and EDS-based Clusters reference Endpoint assignments.

A configuration may be structurally valid at the individual resource level while still containing unresolved references or incompatible resource relationships.

Publishing such a configuration can result in rejected resources, incomplete Gateway configuration, or unexpected traffic behavior.

Microcore therefore requires a consistency policy that validates the generated resource graph before it becomes available to Envoy.

The policy must also account for the fact that Envoy applies dynamic configuration asynchronously and may reject resources even when the Controller has successfully generated and published them.

## Alternatives Considered

### 1. Validate Individual Resources Only

Validate each generated xDS resource independently before publication.

This approach catches malformed resources but does not guarantee that references between different resource types are valid.

### 2. Rely Exclusively on Envoy Validation

Publish generated resources and rely on Envoy to detect invalid configuration through xDS acknowledgements and rejection responses.

This approach delegates validation to the target infrastructure but allows known configuration errors to reach the data plane.

### 3. Validate the Complete Resource Graph Before Publication

Generate the complete snapshot, validate its resource structures and cross-resource references, and publish it only when the complete configuration is consistent.

This approach detects configuration problems before publication while retaining Envoy's own validation as the final infrastructure-level authority.

## Decision

Microcore validates the complete generated xDS snapshot before publishing it.

Validation includes:

- Structural validity of generated resources.
- Consistency of resource names and references.
- Availability of referenced RouteConfigurations.
- Availability of referenced Clusters.
- Availability of endpoint assignments for EDS-based Clusters.
- Validity of resource relationships required by the generated configuration.

The Controller must not publish a newly generated snapshot when its consistency validation fails.

The snapshot is treated as one logical configuration state, and all resources within it must represent the same desired Gateway configuration.

This validation boundary does not replace Envoy's own configuration validation.

Envoy remains responsible for validating received resources against its implementation-specific requirements and reporting acceptance or rejection through the xDS protocol.

The Controller must distinguish successful snapshot generation and publication from successful application by Envoy.

## Consequences

**Benefits:**

- Known resource dependency errors are detected before publication.
- The Controller prevents internally inconsistent snapshots from becoming the desired published configuration.
- Resource relationships are validated across xDS resource types.
- Configuration generation failures are separated from Envoy-side application failures.
- The architecture provides a clear consistency boundary for the Envoy adapter.

**Trade-offs and constraints:**

- Snapshot validation requires knowledge of resource relationships and naming conventions.
- Validation must evolve when new xDS resource types or dependencies are introduced.
- Some infrastructure-specific constraints can only be evaluated by Envoy itself.
- Successful validation does not guarantee successful application by Envoy.
- Operational monitoring must distinguish snapshot validation failures, publication failures, and Envoy NACK responses.

## References

- ADR-0005: xDS Snapshot-Based Configuration
- ADR-0006: xDS Aggregated Discovery Service

- [Envoy xDS Protocol](https://www.envoyproxy.io/docs/envoy/latest/api-docs/xds_protocol)
- [go-control-plane](https://github.com/envoyproxy/go-control-plane)