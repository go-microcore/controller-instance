# ADR-0023: Inline Downstream TLS Certificates

**Status:** Accepted

## Context

Microcore Gateway must provide downstream TLS termination using certificates configured through TLS Profiles.

The Controller manages Gateway configuration and generates infrastructure-specific resources from the domain model. Certificate material must therefore be available to the infrastructure adapter when generating the corresponding TLS configuration.

Microcore currently stores certificate chains and private keys as part of its persistent Gateway configuration.

The architecture must define how this material is supplied to Envoy without introducing an additional certificate-discovery dependency.

## Alternatives Considered

### 1. Reference Externally Managed Certificate Files

Store filesystem paths or external references in TLS Profile configuration and require the Envoy runtime to access the corresponding certificate material.

This separates certificate storage from Gateway configuration but introduces external provisioning, filesystem synchronization, and deployment-specific dependencies.

### 2. Use a Dedicated Secret Discovery Service

Store certificate material in an external secret-management system and distribute it dynamically to Envoy through a dedicated secret-discovery mechanism.

This provides independent secret distribution and rotation capabilities but introduces additional infrastructure and operational complexity.

### 3. Embed Certificate Material in Generated TLS Configuration

Store certificate chains and private keys in the Gateway configuration and translate them directly into the target infrastructure's downstream TLS configuration.

This provides a self-contained configuration model and avoids requiring a separate secret-discovery system for the initial implementation.

## Decision

Microcore stores downstream TLS certificate chains and private keys directly in its persistent TLS certificate configuration.

The Envoy adapter embeds this material into the generated downstream TLS configuration using inline certificate configuration.

Certificate material is delivered through the xDS resources required by the corresponding TLS-enabled Listener.

Private keys must be treated as sensitive configuration data. They must not be exposed through public Gateway APIs, ordinary logs, diagnostic output, or unauthorized administrative operations.

Access to certificate configuration must be protected by the appropriate authorization and operational security controls.

This decision applies to downstream TLS termination. It does not define upstream TLS certificate management.

## Consequences

**Benefits:**

- TLS configuration is self-contained within Microcore.
- Envoy does not require an additional certificate-discovery dependency.
- Certificate configuration participates in the existing Controller-managed configuration lifecycle.
- Infrastructure adapters can generate downstream TLS resources directly from the domain model.

**Trade-offs and constraints:**

- Private keys become part of the Controller's sensitive persistent configuration.
- Access control, database protection, backups, and operational diagnostics must account for private-key confidentiality.
- Certificate changes require regeneration and publication of the corresponding infrastructure configuration.
- Inline distribution couples certificate updates to the configuration delivery mechanism.
- Independent certificate rotation through a dedicated secret-discovery mechanism may be considered in a future architectural decision.

## References

- ADR-0003: Envoy xDS as Configuration Adapter
- ADR-0005: xDS Snapshot-Based Configuration
- ADR-0019: TLS Profile as a Listener Extension
- ADR-0022: SNI-Based TLS Certificate Selection

- [Envoy Downstream TLS Configuration](https://www.envoyproxy.io/docs/envoy/latest/intro/arch_overview/security/ssl.html)
- [Envoy Downstream TLS Context](https://www.envoyproxy.io/docs/envoy/latest/api-v3/extensions/transport_sockets/tls/v3/tls.proto)