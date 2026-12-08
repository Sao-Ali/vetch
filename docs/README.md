# Vetch documentation

This directory contains the detailed design and project guidance for Vetch.

| Document | Purpose |
| --- | --- |
| [Architecture](architecture.md) | Target system design, component responsibilities, and worker semantics |
| [Roadmap](roadmap.md) | Project milestones, success criteria, and final demonstration |
| [Evaluation](evaluation.md) | Cloud/edge benchmark and routing evaluation plan |
| [Development](development.md) | Local setup, verification commands, and repository layout |

## Source of truth

The 2026–2027 *Vetch Full Proposal* and *Vetch Advisor Overview: Inference
Infrastructure* provide the original direction and deliverables. The accepted
direction uses a self-hosted central machine, with AWS optional and edge
integration following local inference. The proposals' broader content is
consolidated into these version-controlled documents. The source PDFs remain
local and are ignored by Git.

When project materials disagree, use this order:

1. The accepted self-hosted plan and subsequent explicit decisions for intended direction.
2. The checked-in API, controller, and tests for behavior that exists today.
3. The original proposals and older design notes where they do not conflict
   with the accepted refinement or implemented behavior.

Planned components are identified as planned and must not be presented as
current capabilities.
