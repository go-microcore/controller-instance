# ADR-0018: Host Port Normalization

**Status:** Accepted

## Context

Microcore Gateway uses hostname-based Virtual Host routing. Incoming HTTP and gRPC requests may contain an authority value with an explicit port, such as `api.example.com:8443`.

Virtual Host domain definitions generally represent hostnames independently of the port used by the downstream connection.

Without normalization, an authority containing a port may not match a Virtual Host domain defined without one. This can cause otherwise valid requests to fail hostname-based route selection.

The Gateway must therefore establish consistent authority-matching behavior across its HTTP and gRPC processing pipelines.

## Alternatives Considered

### 1. Require Port-Specific Virtual Host Domains

Require Virtual Host domain definitions to include the downstream port whenever requests may contain one.

This makes routing dependent on endpoint configuration and complicates domain definitions when the same hostname is served through multiple ports.

### 2. Strip Only the Matching Listener Port

Remove the authority port only when it matches the local listener port.

This preserves explicitly specified ports that differ from the receiving listener's port, but introduces conditional normalization and may leave otherwise equivalent hostnames unmatched.

### 3. Strip Any Host Port Before Routing

Normalize incoming authority values by removing any explicit port before HTTP and gRPC routing.

This ensures that hostname matching is independent of the downstream connection port.

## Decision

The Envoy adapter configures HTTP and gRPC HTTP Connection Managers to strip any port from the incoming Host or authority value before request processing.

This uses Envoy's `StripAnyHostPort` behavior.

The normalization applies to both HTTP and gRPC listeners so that Virtual Host domain matching follows consistent hostname-based semantics.

The Gateway domain model continues to represent Virtual Host domains without requiring endpoint-specific port variations.

The HTTP-to-HTTPS redirect pipeline is not governed by this decision because it performs redirection independently of Virtual Host route matching.

## Consequences

**Benefits:**

- Virtual Host matching is independent of the downstream connection port.
- The same hostname can be used across plaintext and TLS-enabled endpoints.
- HTTP and gRPC routing follow consistent authority-normalization behavior.
- Domain configuration does not need to duplicate hostnames for different listener ports.

**Trade-offs and constraints:**

- Explicit authority ports are removed before routing and are therefore unavailable to subsequent filters as part of the normalized authority.
- Applications that require the original authority or port must use an appropriate preserved request attribute or metadata mechanism.
- The behavior is intentionally broader than matching only the local listener port.
- Infrastructure adapters must provide equivalent normalization where their target platforms support it.

## References

- ADR-0013: Transport-Oriented Gateway Listeners
- ADR-0014: Virtual Host-Based Routing
- ADR-0015: Listener-Scoped Route Configurations

- [Envoy HTTP Connection Manager API](https://www.envoyproxy.io/docs/envoy/latest/api-v3/extensions/filters/network/http_connection_manager/v3/http_connection_manager.proto)
- [Envoy HTTP Connection Manager Configuration](https://www.envoyproxy.io/docs/envoy/latest/configuration/http/http_conn_man/overview.html)