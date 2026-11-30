# Pulse API Gateway v1.3.0 Architecture

## Overview
Pulse API Gateway v1.3.0 brings enterprise-grade traffic engineering, eBPF TC kernel filtering, and adaptive concurrency control.

### Core Innovations:
- **eBPF SYN Flood & L4 Mitigation**: Sub-millisecond drop of anomalous connection floods without context switching to user space.
- **Adaptive Concurrency Limits**: Dynamic RPC queue management using Gradient Descent and TCP Vegas.
- **Wasm Filter Extensions**: Hot-reloading WebAssembly request/response transformers.
