# ADR-0001: Infrastructure-Agnostic Gateway Model

**Status:** Accepted

## Context

Microcore Controller must manage Gateway configuration independently of the infrastructure used to implement the Gateway data plane.

Different infrastructure platforms expose different configuration models, resource types, APIs, and operational constraints. Envoy, for example, uses xDS resources, while Kubernetes relies on its own resource model and potentially custom resource definitions.

Using an infrastructure-specific model as the primary representation of Gateway configuration would couple the Controller's domain logic to that platform. It would also make supporting additional infrastructure targets increasingly difficult, as infrastructure-specific concepts and constraints would propagate throughout the application.

Microcore therefore requires a stable configuration model that represents its own Gateway capabilities and architectural concepts rather than reproducing the configuration API of any particular infrastructure platform.

## Alternatives Considered

### 1. Use Envoy API as the Primary Configuration Model

Represent Gateway configuration directly through Envoy resources and protobuf definitions.

This approach provides direct access to Envoy capabilities and minimizes translation when generating xDS resources.

However, it couples the domain model to Envoy's resource hierarchy, terminology, and configuration constraints. Supporting another infrastructure platform would require either introducing a second domain model or exposing Envoy-specific concepts throughout the application.

### 2. Maintain Separate Domain Models for Each Infrastructure

Define independent configuration models for Envoy, Kubernetes, and other supported platforms.

This approach allows each model to reflect its target platform accurately.

However, it introduces duplicated business concepts, increases maintenance costs, and makes consistent configuration management across infrastructure targets more difficult.

### 3. Define an Infrastructure-Agnostic Gateway Model

Introduce a single domain model representing Microcore's Gateway configuration and capabilities.

Infrastructure-specific adapters translate this model into the resources and configuration mechanisms required by each target platform.

This approach introduces an explicit translation boundary but preserves a stable domain contract independently of infrastructure implementations.

## Decision

Microcore Controller uses an infrastructure-agnostic Gateway domain model as the primary representation of Gateway configuration.

The model defines Microcore-owned concepts and relationships, including Listeners, Virtual Hosts, Routes, Clusters, Cluster Endpoints, TLS Profiles, TLS Certificates, and CORS Policies.

These concepts describe the intended Gateway configuration and its semantics without reproducing the resource structures or APIs of a specific infrastructure platform.

Infrastructure-specific adapters are responsible for translating the domain model into target-specific resources and configuration.

For example:

- The Envoy adapter translates Gateway configuration into xDS resources.
- A future Kubernetes adapter may translate the same configuration model into Kubernetes resources, including custom resource definitions where appropriate.

Infrastructure-specific behavior, constraints, and translation strategies must remain within the corresponding adapter rather than becoming part of the shared domain model.

The domain model may evolve as Microcore introduces new Gateway capabilities, but it must not become a direct representation of any infrastructure provider's configuration API.

## Consequences

**Benefits:**

- Gateway configuration remains independent of the underlying infrastructure.
- Domain logic does not depend on Envoy protobuf definitions or Kubernetes API types.
- Additional infrastructure adapters can be introduced without replacing the primary configuration model.
- Business concepts and configuration relationships remain consistent across infrastructure targets.
- Infrastructure-specific implementation details are isolated behind explicit translation boundaries.

**Trade-offs and constraints:**

- Adapters must translate domain concepts into infrastructure-specific resources.
- Some infrastructure capabilities may not have a direct equivalent in the domain model.
- Adapters must handle unsupported capabilities and infrastructure-specific limitations explicitly.
- The domain model must avoid introducing provider-specific abstractions merely to simplify one adapter.
- Supporting additional infrastructure targets may require extending the domain model when a new capability is genuinely part of Microcore's Gateway contract.

## References

- ADR-0002: Infrastructure Adapter Architecture
- ADR-0003: Envoy xDS as Configuration Adapter