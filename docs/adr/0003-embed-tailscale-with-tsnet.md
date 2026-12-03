# 3. Embed Tailscale with tsnet

Date: 2026-12-03
Status: Accepted

## Context

[ADR 2](0002-tailscale-as-the-network-layer.md) makes Tailscale the network layer, so everything that talks to
Nawdd must be part of the tailnet. The usual way to join a tailnet is
to install and run the Tailscale client on each machine. That has
drawbacks for Nawdd:

- the user should not have to install or manage Tailscale on every
  device, nor on the server itself;
- with the system client, the whole server joins the tailnet, and
  every port it listens on becomes reachable from it;
- Nawdd must be the single entry point and must know who is behind
  each connection.

## Decision

We will embed Tailscale in Nawdd using [tsnet](https://pkg.go.dev/tailscale.com/tsnet), the official Go library
that runs a Tailscale node inside a program. Nawdd joins the tailnet as
its own node, with its own name and identity, and uses the node's
WhoIs to identify every incoming connection. Client apps can do the
same and embed Tailscale, so they join the tailnet without a separate
client installed on the device.

## Alternatives considered

- **System Tailscale client on the server.** Install Tailscale on the
  server and run Nawdd behind it. Rejected: one more piece of software
  to install and keep running, the whole machine is exposed to the
  tailnet, and the configuration lives outside Nawdd.
- **Tailscale client on every device.** Rejected: it is exactly what
  this project wants to avoid for end users.
- **libtailscale.** C bindings to embed Tailscale from other languages.
  Rejected: less mature than tsnet and unnecessary, since Nawdd is
  written in Go (see [ADR 4](0004-go-as-the-implementation-language.md)).

## Consequences

- Nawdd stores its node state (including its keys) in a directory on
  the server. That directory is a secret: it must be protected and
  must never be committed.
- The first start needs an auth key to join the tailnet. How Nawdd
  obtains it is decided separately, together with its OAuth client.
- tsnet works in userspace: only what Nawdd itself serves is reachable
  through it, not the rest of the machine. Remote administration of
  the server (SSH, remote desktop) needs its own path.
- A program can run several tsnet nodes, which makes it possible to
  give each service its own name in a later phase.
- The binary grows to tens of megabytes, and the tsnet dependency
  must be kept up to date with Tailscale's releases.
- Devices whose apps cannot embed Tailscale, such as a phone browser,
  still need the Tailscale app.
