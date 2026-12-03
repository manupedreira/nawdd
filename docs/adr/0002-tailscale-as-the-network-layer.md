# 2. Tailscale as the network layer

Date: 2026-12-01
Status: Accepted

## Context

Nawdd needs to make services on a home server reachable from the
user's devices while they are away from home. That requires:

- no open ports on the router, and no dependency on the ISP: many home
  connections are behind CG-NAT and have a changing public IP;
- stable addresses or names for the server, so clients don't break
  when the home IP changes;
- knowing *who* is connecting, and being able to list and revoke
  devices, since that is one of Nawdd's core features;
- encrypted traffic, and low cost and maintenance for a personal setup.

## Decision

We will use [Tailscale](https://tailscale.com) as the network layer. Nawdd and its clients
connect over a private tailnet, which provides NAT traversal, stable
names, end-to-end encryption (WireGuard), a per-node identity and an
API to manage devices, at no cost within the free personal plan.

## Alternatives considered

- **Port forwarding with a reverse proxy.** Open ports on the router
  and expose each service through a proxy such as Caddy. Rejected: it
  exposes the services directly to the internet, every app needs its
  own authentication, and it does not work behind CG-NAT.
- **Cloudflare Tunnel.** An outgoing tunnel from the server to
  Cloudflare. Rejected: TLS is terminated at Cloudflare, so Cloudflare
  can see the traffic, and it requires owning a domain.
- **A VPS as a relay.** A virtual private server in the cloud that
  clients connect to and that forwards traffic home. Postponed: it has
  a monthly cost, adds a machine to maintain and secure, and all
  traffic would go through it, limited by its bandwidth and data
  allowance.
- **[Headscale](https://github.com/juanfont/headscale).** An open-source, self-hosted coordination server
  compatible with Tailscale clients. Postponed: not needed while
  Tailscale's free plan is enough, and it would mean running and
  exposing one more server.
- **Plain WireGuard.** The VPN protocol Tailscale uses underneath,
  configured by hand. Rejected: keys must be distributed manually to
  every device, it cannot connect two peers that are both behind NAT,
  and it offers no user identity and no API to list or revoke devices.
- **Other mesh VPNs (ZeroTier, NetBird).** Rejected: none of them has
  an embeddable library as mature as tsnet (see [ADR 3](0003-embed-tailscale-with-tsnet.md)), and their
  ecosystems are smaller.

## Consequences

- Every client must be part of the tailnet. A device without Tailscale
  cannot reach the server, which is addressed in [ADR 3](0003-embed-tailscale-with-tsnet.md).
- Nawdd depends on Tailscale's coordination server. If it is down,
  existing connections keep working but new ones may fail.
- Tailscale can see metadata (which devices exist and when they
  connect), but not the content of the traffic.
- If Tailscale ever stops being suitable (the free plan falls short,
  the terms change, or the service disappears), Headscale is the exit
  path: tsnet can point to a different coordination server, so Nawdd
  would not need to be rewritten.
- Public access, if ever needed, should be added on top of the
  tailnet, not by replacing it.
