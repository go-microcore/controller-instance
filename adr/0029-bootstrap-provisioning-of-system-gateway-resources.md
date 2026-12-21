# ADR-0029: Bootstrap Provisioning of System Gateway Resources

**Status:** Accepted

## Context

Microcore Gateway requires system-managed Listener and Virtual Host resources to provide its platform-level HTTP and gRPC endpoints.

These resources must exist before the Gateway can generate and publish a complete configuration for the data plane.

Creating them manually would introduce deployment dependencies and make clean installations less predictable.

System resources must also remain consistent across repeated application starts and infrastructure initialization procedures.

The platform therefore needs a controlled provisioning mechanism that creates the required resources during bootstrap.

## Alternatives Considered

### 1. Require Manual Resource Creation

Require operators to create system Listeners and Virtual Hosts through administrative APIs or database operations before starting the Gateway.

This provides explicit operational control but introduces manual setup requirements and increases the risk of incomplete deployments.

### 2. Provision System Resources Through Database Migrations

Create the required resources as part of database schema migrations.

This guarantees that resources are created during database initialization but couples application-level configuration provisioning to schema migration lifecycle.

### 3. Provision System Resources Through Application Bootstrap

Create the required system resources through an application bootstrap procedure that runs during initialization.

This keeps resource provisioning within the application lifecycle and allows the Controller to initialize its required domain configuration before generating infrastructure resources.

## Decision

Microcore provisions required system Gateway resources through an application bootstrap procedure.

During initialization, the bootstrap process ensures that the required system Listeners and their corresponding system Virtual Hosts exist.

Provisioning follows create-if-missing semantics: existing resources are preserved, and missing required resources are created.

System resource creation is performed through the application's normal domain and persistence mechanisms rather than through infrastructure-specific deployment configuration.

The bootstrap procedure is responsible for establishing the minimum Gateway configuration required for subsequent Controller operation and xDS resource generation.

Database uniqueness constraints provide additional protection against duplicate system resources.

Bootstrap provisioning does not imply that every resource associated with a system Virtual Host is itself system-managed. For example, a CORS Policy associated with a system Virtual Host remains an independently managed resource unless explicitly classified otherwise.

## Consequences

**Benefits:**

- Clean installations receive the required Gateway resources automatically.
- Operators do not need to create foundational resources manually.
- System resource provisioning is integrated into the application lifecycle.
- Repeated initialization preserves existing system resources.
- The Controller can generate Gateway infrastructure configuration from an established domain state.

**Trade-offs and constraints:**

- Bootstrap execution must be safe to repeat.
- Resource creation must handle concurrent initialization attempts consistently.
- Existing resources must not be overwritten merely because bootstrap executes again.
- Create-if-missing semantics alone do not provide migration, repair, or reconciliation of existing resources.
- Deliberately deleted resources may be recreated by subsequent bootstrap execution.
- Optional or user-managed resources require lifecycle semantics distinct from mandatory system resources.

## References

- ADR-0004: Centralized Gateway Configuration Management
- ADR-0028: System-Managed Gateway Resources
- ADR-0007: xDS Resource Consistency

