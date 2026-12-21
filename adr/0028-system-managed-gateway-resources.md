# ADR-0028: System-Managed Gateway Resources

**Status:** Accepted

## Context

Microcore Gateway requires a minimum set of Listener and Virtual Host resources to provide its system-level HTTP and gRPC endpoints.

These resources are essential to the operation of the platform and must exist independently of user-defined Gateway configuration.

Treating system infrastructure as ordinary user-managed configuration would allow accidental modification or deletion of resources required for platform operation.

The Gateway therefore needs an explicit distinction between system-managed resources and user-managed resources, together with a mechanism to identify and enforce their ownership.

## Alternatives Considered

### 1. Treat All Gateway Resources as User-Managed

Create system and application Gateway resources through the same configuration lifecycle without distinguishing their ownership.

This simplifies the domain model but makes it difficult to protect platform-critical resources from accidental modification or deletion.

### 2. Maintain System Resources Outside the Gateway Domain Model

Configure system listeners and routing directly in infrastructure-specific deployment files.

This avoids exposing system resources through the domain model but creates a separate configuration authority and weakens consistency between the Controller and the data plane.

### 3. Represent System Resources Explicitly in the Domain Model

Use an explicit system classification to distinguish platform-managed resources from ordinary user-managed configuration.

This preserves centralized configuration management while making resource ownership identifiable and enforceable by the application layer.

## Decision

Microcore introduces explicit system classification for Gateway Listeners and Virtual Hosts.

System-managed resources are represented within the same infrastructure-agnostic domain model as user-managed resources, but are distinguished through their system ownership attribute.

The system classification identifies resources required for platform operation and establishes that their lifecycle is controlled by Microcore rather than ordinary user configuration.

The Gateway enforces the required ownership restrictions through its application and management layers.

Database constraints additionally enforce the uniqueness of system resources:

- Only one system Listener may exist for each Listener type.
- Only one system Virtual Host may exist for a given Listener.

These uniqueness constraints do not, by themselves, guarantee resource immutability or prevent deletion. Such protections remain the responsibility of the application layer.

System-managed resources are not equivalent to automatically discovered service Clusters. Service Clusters generated from registered service instances follow their own discovery and lifecycle model.

## Consequences

**Benefits:**

- Platform-critical Gateway resources have explicit ownership.
- System and user-managed configuration share one domain model.
- Application-level management can distinguish protected resources from ordinary resources.
- Database constraints prevent duplicate system Listeners and system Virtual Hosts within their defined scopes.
- Infrastructure adapters can process system resources through the same translation mechanisms as other Gateway resources.

**Trade-offs and constraints:**

- Application services must enforce system-resource lifecycle restrictions.
- Database uniqueness constraints do not guarantee immutability.
- Bootstrap procedures must create the required system resources before dependent Gateway functionality becomes available.
- System-resource ownership must be preserved during configuration updates and infrastructure reconciliation.
- System classification must not be confused with service discovery or automatically generated infrastructure resources.

## References

- ADR-0001: Infrastructure-Agnostic Gateway Model
- ADR-0004: Centralized Gateway Configuration Management
- ADR-0013: Transport-Oriented Gateway Listeners
- ADR-0014: Virtual Host-Based Routing

