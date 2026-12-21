# ADR-0014: Virtual Host-Based Routing

**Status:** Accepted

## Context

Microcore Gateway must support routing multiple hostnames through the same Listener while maintaining independent routing configurations for different virtual hosts.

A Listener defines an incoming network endpoint and its application transport. However, multiple applications or services may share that endpoint and require different routing rules.

The Gateway therefore needs a routing abstraction that separates connection acceptance from hostname-based request selection.

Envoy provides Virtual Hosts as part of its RouteConfiguration model. A Virtual Host contains domain matching rules and associated routes.

Microcore requires an equivalent domain concept without adopting Envoy's resource hierarchy as its own configuration model.

## Alternatives Considered

### 1. Define Routes Directly Under Listeners

Associate all routes directly with a Listener and use route-level hostname matching to distinguish applications.

This approach reduces the number of domain entities but mixes hostname selection with route matching and makes independent routing configuration for different hostnames more difficult to manage.

### 2. Define Virtual Hosts as Independent Global Resources

Allow Virtual Hosts to exist independently of Listeners and associate them with listeners only during infrastructure-specific configuration generation.

This approach provides flexibility but weakens the ownership relationship between an incoming endpoint and the hostnames it serves.

### 3. Associate Virtual Hosts with Listeners

Define Virtual Hosts as child configuration entities of a specific Listener. Each Virtual Host owns its domain definitions and routes.

This approach provides a clear ownership hierarchy and allows multiple hostnames to share one Listener while maintaining independent routing rules.

## Decision

Microcore uses Virtual Hosts as the primary hostname-based routing abstraction.

Each Virtual Host belongs to exactly one Listener and defines the domains for which it is responsible.

A Virtual Host contains the routes applicable to requests matching its configured domains.

Multiple Virtual Hosts may belong to the same Listener, allowing the Gateway to serve multiple hostnames through one incoming endpoint.

A Virtual Host is not intrinsically associated with HTTP or HTTPS. It belongs to a Listener, while the Listener's transport and optional TLS configuration determine how traffic reaches the Gateway.

The domain model defines Virtual Hosts independently of Envoy's VirtualHost protobuf resource and RouteConfiguration hierarchy.

The infrastructure adapter is responsible for translating the domain relationships into the corresponding routing resources of the target platform.

## Consequences

**Benefits:**

- Multiple hostnames can share one Listener.
- Routing configuration is separated by hostname.
- Virtual Host ownership and lifecycle are explicit.
- Routes are scoped to a clear routing context.
- The domain model remains independent of Envoy-specific resource structures.

**Trade-offs and constraints:**

- Virtual Hosts require a valid parent Listener.
- Domain matching must be handled consistently by each infrastructure adapter.
- Conflicting or overlapping domain definitions may be rejected by the target infrastructure.
- Changes to Listener relationships may affect associated Virtual Hosts and routes.
- Infrastructure adapters must preserve the domain-level ownership relationships when generating routing resources.

## References

- ADR-0001: Infrastructure-Agnostic Gateway Model
- ADR-0013: Transport-Oriented Gateway Listeners
- ADR-0015: Listener-Scoped Route Configurations

- [Envoy Route Configuration](https://www.envoyproxy.io/docs/envoy/latest/api-v3/config/route/v3/route.proto)
- [Envoy Virtual Host Configuration](https://www.envoyproxy.io/docs/envoy/latest/api-v3/config/route/v3/route_components.proto)