# ADR-0008: xDS Configuration Versioning

**Status:** Accepted

## Context

Envoy uses version information to identify configuration updates received through the xDS protocol.

Microcore Controller generates configuration snapshots that may contain multiple resource types. Each snapshot represents a particular desired Gateway configuration state.

The Controller must provide version information that allows Envoy to distinguish configuration updates and determine whether a received configuration has already been applied.

Configuration versioning must also support the snapshot-based publication model and preserve the relationship between a generated configuration state and its xDS resources.

Using unrelated version identifiers for individual resources without a clear configuration-level model would make it harder to identify which generated configuration state is currently published.

## Alternatives Considered

### 1. Static Version Identifier

Use a fixed version identifier for all published configurations.

This approach is simple but does not allow Envoy to distinguish successive configuration updates reliably.

### 2. Sequential Version Numbers

Increment a numeric version whenever a new configuration snapshot is published.

This approach provides an ordered sequence of configuration updates but requires managing version state and coordinating it with snapshot publication.

### 3. Unique Version Identifiers per Snapshot

Generate a unique identifier for each configuration snapshot and use it as the snapshot version.

This approach identifies each generated configuration state without requiring a globally coordinated sequential counter.

## Decision

Microcore uses unique version identifiers for generated xDS configuration snapshots.

Each newly generated snapshot receives a unique version identifier representing that configuration state.

The version identifier is used by the xDS snapshot mechanism to identify the published configuration and communicate its version to Envoy through the discovery protocol.

The Controller must preserve the relationship between a snapshot and its version identifier. Resources belonging to the same snapshot must be published as part of that coherent configuration state.

A newly generated snapshot must receive a new version identifier rather than reusing the identifier of a previously generated snapshot.

The version identifier represents configuration identity, not a guarantee of successful application by Envoy. Envoy acknowledgements and rejection responses remain authoritative for determining whether the data plane accepted the configuration.

## Consequences

**Benefits:**

- Each generated configuration snapshot has a distinct identity.
- Envoy can distinguish successive configuration updates.
- Snapshot publication does not depend on a globally coordinated sequential counter.
- Configuration state can be correlated with its xDS version.
- Versioning remains compatible with the unified snapshot model.

**Trade-offs and constraints:**

- Version identifiers do not inherently provide chronological ordering.
- The Controller must generate identifiers with sufficiently low collision probability.
- A unique version does not guarantee that Envoy accepted or applied the corresponding configuration.
- Operational diagnostics should correlate snapshot versions with publication and acknowledgement results.
- Resource-level versioning and snapshot-level versioning must follow the relevant xDS protocol semantics.

## References

- ADR-0005: xDS Snapshot-Based Configuration
- ADR-0006: xDS Aggregated Discovery Service
- ADR-0007: xDS Resource Consistency

- [Envoy xDS Protocol](https://www.envoyproxy.io/docs/envoy/latest/api-docs/xds_protocol)
- [go-control-plane](https://github.com/envoyproxy/go-control-plane)