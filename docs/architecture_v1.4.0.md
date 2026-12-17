# Pulse API Gateway v1.4.0 Architecture

## New Capabilities
- **Zero-Trust SPIFFE mTLS**: Workload SVID URI validation and multi-cluster trust bundle enforcement.
- **Shadow Dark-Launch Engine**: Lock-free async request mirroring preserving primary P99 latency.
- **OpenAPI 3.1 Contract Guard**: Edge JSON payload and query parameter allowlist enforcement.
- **RFC 6455 WebSocket Proxy**: Zone-aware upstream balancing with per-socket backpressure bounds.
- **Tenant Quota & Chaos Testing**: Multi-tier unit metering paired with deterministic fault injection.
