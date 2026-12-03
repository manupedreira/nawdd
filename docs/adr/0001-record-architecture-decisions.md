# 1. Record architecture decisions

Date: 2026-11-30
Status: Accepted

## Context

Nawdd is a long-lived project with decisions that are not obvious from
the code alone: why Tailscale, why the agent supervises its own apps,
why everything listens on loopback. Without a record of the reasoning,
a future contributor (or the author, a year from now) can only see
*what* was built, not *why*, and may undo a decision without knowing
the problem it solved.

For an overview of what Nawdd is and how it fits together, see
[the design document](../design.md).

## Decision

We will record every significant architectural decision as an
Architecture Decision Record (ADR), using the format described by
[Michael Nygard](https://cognitect.com/blog/2011/11/15/documenting-architecture-decisions). Each ADR lives in `docs/adr/` as a Markdown file named
`NNNN-short-title.md`, numbered in the order it is written.

An ADR is written when a decision is applied, not before.

## Alternatives considered

- **No written record.** Rely on commit messages and code comments.
  Rejected: commits explain changes, not the options that were weighed.
- **A single design document only.** Rejected as the only record: it
  describes the current system and gets rewritten, so the history of
  why it changed is lost. A design document is still kept alongside
  the ADRs ([design document](../design.md)).

## Consequences

- Accepted ADRs are not edited, except to fix typos or update their
  status. If a decision changes, a new ADR is written and the old one
  is marked `Superseded by ADR N`.
- Writing an ADR takes some time for each significant decision.
- The reasoning behind the project stays in the repository, versioned
  and reviewed together with the code it explains.
