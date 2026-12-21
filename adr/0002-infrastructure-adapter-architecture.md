# ADR-0002: Infrastructure Adapter Architecture

**Status:** Accepted

## Context

Microcore Controller must support different infrastructure platforms while maintaining a consistent Gateway configuration model.

Each platform exposes its own resource types, configuration APIs, lifecycle mechanisms, and operational constraints. These differences must be handled without introducing infrastructure-specific dependencies into the domain layer or application logic.

A clear architectural boundary is therefore required between the infrastructure-independent Gateway model and the mechanisms responsible for applying that model to a specific platform.

This boundary must also allow infrastructure implementations to evolve independently without forcing changes to unrelated parts of the Controller.

## Alternatives Considered

### 1. Infrastructure Logic Inside the Domain Layer

Implement platform-specific configuration generation directly in domain services.

This approach reduces the number of architectural components but couples business logic to infrastructure APIs and makes the domain layer difficult to reuse.

### 2. A Single Universal Infrastructure Adapter

Introduce one adapter responsible for supporting all infrastructure platforms through conditional logic and provider-specific branches.

This approach centralizes infrastructure integration but creates a growing abstraction that must accommodate unrelated resource models and operational semantics.

### 3. Separate Adapters for Each Infrastructure Platform

Define an independent adapter for each supported infrastructure target. Each adapter consumes the same domain model and translates it into platform-specific resources and configuration.

This approach isolates infrastructure concerns and allows each integration to follow the conventions and capabilities of its target platform.

## Decision

Microcore uses separate infrastructure-specific adapters to translate the shared Gateway domain model into target-specific configurations.

Each adapter is responsible for:

- Translating domain resources into infrastructure-specific resources.
- Mapping domain relationships and configuration semantics to the target platform.
- Handling infrastructure-specific constraints and validation.
- Managing the lifecycle of resources generated for its target.
- Reporting translation or application failures through the appropriate application boundary.

The domain model and application logic must not depend on infrastructure-specific resource types or APIs.

Each adapter may use internal abstractions and implementation strategies appropriate to its target platform. These abstractions must remain isolated within the adapter unless they represent a genuine infrastructure-independent Gateway capability.

The Envoy adapter is responsible for generating and publishing xDS resources.

A future Kubernetes adapter may manage Kubernetes resources and associated workloads using the same domain configuration model.

Adapters are not required to produce identical internal resource structures. They are required to preserve the semantics of the Gateway configuration to the extent supported by their respective infrastructure targets.

## Consequences

**Benefits:**

- Infrastructure integrations remain isolated from domain and application logic.
- Different infrastructure platforms can be supported independently.
- Platform-specific APIs and dependencies do not leak into the shared configuration model.
- Each adapter can use native mechanisms and capabilities of its target platform.
- Infrastructure integrations can evolve without requiring changes to unrelated adapters.

**Trade-offs and constraints:**

- Every infrastructure adapter introduces translation and integration responsibilities.
- The same domain concept may require different implementation strategies across platforms.
- Some domain capabilities may not be supported by every infrastructure target.
- Adapters must explicitly handle unsupported capabilities rather than silently changing configuration semantics.
- Shared behavior must remain in the domain or application layers only when it is genuinely independent of infrastructure.

## References

- ADR-0001: Infrastructure-Agnostic Gateway Model
- ADR-0003: Envoy xDS as Configuration Adapter