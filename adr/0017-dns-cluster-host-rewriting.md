# ADR-0017: DNS Cluster Host Rewriting

**Status:** Accepted

## Context

Microcore supports user-defined Clusters with `STATIC` and `STRICT_DNS` discovery types.

For `STRICT_DNS` Clusters, Envoy periodically resolves configured endpoint hostnames and maintains upstream host information based on DNS responses.

When forwarding HTTP requests to these upstreams, the Gateway must preserve the intended relationship between the configured destination hostname and the HTTP authority.

Without appropriate host rewriting, the original downstream authority may be forwarded to the upstream instead of the hostname associated with the selected destination. This can cause incorrect virtual-host selection or application-level routing on the upstream.

The behavior must remain an infrastructure-specific concern rather than introducing Envoy-specific host-rewriting configuration into the Gateway domain model.

## Alternatives Considered

### 1. Preserve the Downstream Host Header

Forward the original request authority unchanged to the upstream.

This preserves the client's original authority but may not identify the selected upstream destination correctly, particularly when the request hostname differs from the configured endpoint hostname.

### 2. Require Explicit Host-Rewrite Configuration

Introduce a domain-level option allowing users to select whether and how the upstream authority is rewritten.

This provides additional control but introduces configuration complexity for a behavior that is directly associated with DNS-based destination resolution.

### 3. Automatically Rewrite the Host for DNS-Based Clusters

Enable the infrastructure's automatic host-rewriting behavior for `STRICT_DNS` Clusters.

This keeps the domain model simple and aligns the upstream HTTP authority with the selected DNS-resolved destination.

## Decision

The Envoy adapter enables automatic host rewriting for user-defined Clusters configured with `STRICT_DNS` discovery.

The generated Envoy route actions use `auto_host_rewrite` for routes targeting these Clusters.

This behavior is applied by the infrastructure adapter and does not introduce an additional host-rewriting property into the Microcore Gateway domain model.

Clusters using `STATIC` discovery do not receive this automatic behavior as part of this decision.

## Consequences

**Benefits:**

- DNS-based upstream routing receives an authority associated with the selected destination.
- Users do not need to configure Envoy-specific host-rewriting options.
- The Gateway domain model remains infrastructure-agnostic.
- The behavior is applied consistently to routes targeting DNS-discovered Clusters.

**Trade-offs and constraints:**

- Applications relying on the original downstream authority must account for the rewritten upstream authority.
- Host-rewriting behavior is determined by the infrastructure adapter.
- Other infrastructure adapters must implement equivalent behavior where supported or document differences.
- This decision does not define a general-purpose, user-configurable host-rewriting policy.

## References

- ADR-0001: Infrastructure-Agnostic Gateway Model
- ADR-0002: Infrastructure Adapter Architecture
- ADR-0009: Hybrid Cluster Discovery
- ADR-0011: Inline Endpoints for User-Defined Clusters

- [Envoy Route Action Configuration](https://www.envoyproxy.io/docs/envoy/latest/api-v3/config/route/v3/route_components.proto)
- [Envoy Cluster Configuration](https://www.envoyproxy.io/docs/envoy/latest/api-v3/config/cluster/v3/cluster.proto)