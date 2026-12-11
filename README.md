# Nawdd

*Nawdd* is medieval Welsh for "protection".

A self-hosted gatekeeper for your home server. Nawdd is a single entry
point to your services over a private [Tailscale](https://tailscale.com)
network: it decides who can reach each service, shows which devices
have access, and keeps the services running.

> **Status:** early development. The design is documented and the
> implementation is starting. Nothing is ready to use yet.

## Why

Running a few services at home is easy. Reaching them safely from
outside is not: every service brings its own port and its own login,
nobody remembers which devices still have access, and things stop
working without anyone noticing.

Nawdd aims to solve this from one place, without opening a single port
on the router.

## How it will work

```mermaid
flowchart LR
    D[Your devices] -->|tailnet| N[Nawdd]
    N -->|127.0.0.1| A[Media server]
    N -->|127.0.0.1| B[Web app]
    N -->|127.0.0.1| C[Other services]
```

- **One way in.** Services listen on loopback only, so every request
  goes through Nawdd.
- **Identity on every request.** Nawdd knows which user or device is
  connecting and checks it against each service's allowlist.
- **Devices under control.** List the devices on the network and revoke
  the ones that should no longer be there.
- **Supervised services.** See their health, restart them, or stop them.
- **No surprises.** Nawdd reports any listening port that no service
  declares.

## Key decisions

| Decision | Why |
| --- | --- |
| [Tailscale as the network layer](docs/adr/0002-tailscale-as-the-network-layer.md) | Works behind CG-NAT, encrypts traffic end to end and gives every device an identity. |
| [Embedded with tsnet](docs/adr/0003-embed-tailscale-with-tsnet.md) | Only Nawdd joins the network, not the whole server. |
| [Written in Go](docs/adr/0004-go-as-the-implementation-language.md) | A single binary for Windows, macOS and Linux. |
| [AGPL-3.0](docs/adr/0005-license-agpl-3.0.md) | Hosted versions must share their improvements. |

Each one is recorded with the alternatives that were considered and
its consequences.

## Documentation

- [Design document](docs/design.md): architecture, request flow,
  security model and open questions.
- [Architecture Decision Records](docs/adr/README.md): why it is built
  this way.

## Roadmap

- [x] **Foundations:** design, network layer, language and license.
- [ ] **Read-only:** devices, service status and unknown ports.
- [ ] **Supervisor:** run as a system service and manage the others.
- [ ] **Gateway:** one name per service, with per-service access.
- [ ] **External access:** still under discussion.

## Building from source

Requires Go 1.27 or later.

```bash
git clone https://github.com/manupedreira/nawdd.git
cd nawdd
go run ./cmd/nawdd
```

For now, it only prints a greeting.

## License

[AGPL-3.0](LICENSE)
