# ADR-0016: Domain-Level Route Matching

**Status:** Accepted

## Context

Microcore Gateway must support consistent request-path matching across infrastructure adapters while keeping routing semantics independent of the underlying proxy implementation.

Routes belong to Virtual Hosts and define how incoming requests are matched and forwarded to their destination Clusters.

Different infrastructure platforms expose different route-matching APIs and capabilities. Directly adopting provider-specific matching types would couple the Gateway domain model to a particular implementation.

Microcore therefore needs a small, explicit set of domain-level path-matching strategies that can be translated by infrastructure adapters.

## Alternatives Considered

### 1. Use Infrastructure-Specific Matching Types

Expose matching strategies and configuration fields directly from the target proxy, such as Envoy's route matcher configuration.

This provides access to platform-specific capabilities but introduces infrastructure dependencies into the domain model and complicates support for alternative adapters.

### 2. Support Only Prefix Matching

Use a single prefix-based matching strategy for all routes.

This keeps the model simple but cannot express exact-path matching or more constrained regular-expression matching requirements.

### 3. Define Infrastructure-Agnostic Matching Types

Provide a limited set of domain-level matching strategies and let each adapter translate them into its target platform's equivalent.

This preserves domain independence while supporting the primary path-matching requirements.

## Decision

Microcore defines three domain-level route path-matching strategies:

- **PREFIX** — matches request paths beginning with the configured path prefix.
- **PATH** — matches an exact request path.
- **SAFE_REGEX** — matches request paths using a supported regular-expression pattern.

Each Route defines its matching strategy through `PathMatchType` and its corresponding expression through `PathMatchValue`.

Infrastructure adapters are responsible for translating these strategies into the matching mechanisms supported by their target platforms.

For the Envoy adapter, these strategies are translated into the corresponding path, prefix, and safe regular-expression route matchers.

The domain model does not expose Envoy matcher protobuf types or other provider-specific configuration structures.

## Consequences

**Benefits:**

- Route matching semantics remain part of the Microcore domain model.
- The model supports exact, prefix-based, and regular-expression matching.
- Infrastructure adapters can implement platform-specific translations independently.
- The Gateway avoids exposing provider-specific route configuration APIs.

**Trade-offs and constraints:**

- Adapters must preserve the intended semantics of each matching strategy.
- Not every infrastructure platform may support all three strategies equivalently.
- Regular-expression matching requires validation and safe handling by the target implementation.
- Platform-specific matching capabilities outside the domain model cannot be assumed to be portable.
- Unsupported translations must be handled explicitly rather than silently changing route behavior.

## References

- ADR-0001: Infrastructure-Agnostic Gateway Model
- ADR-0002: Infrastructure Adapter Architecture
- ADR-0014: Virtual Host-Based Routing

- [Envoy Route Match Configuration](https://www.envoyproxy.io/docs/envoy/latest/api-v3/config/route/v3/route_components.proto)