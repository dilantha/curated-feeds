# Implementation plan

## Stage 1 — Import

Implement a small Go CLI with OPML import, source validation, deterministic
OPML and Markdown generation, and bounded feed health checks. Import the
supplied Apple collection without removing feeds, preserving its groups,
descriptions and noisy flags. Test import, validation, generation and health
classification. Stop for review with group counts and health results.

The curator bio and links in config.yaml remain a draft pending owner review.
Imported descriptions are supplied text; editorial review belongs to curation.

## Stage 2 — Curate

Verify candidate feeds for self-hosting and AI coding and present shortlists
for owner selection. Do not add candidates without approval.

## Stage 3 — Publish-ready

Finish documentation, licensing, contribution guidance and workflows; test
fork customisation and have the owner test OPML in a reader. The repository is now public and maintained through GitHub Issues and pull
requests. Follow AGENTS.md for privacy review before publishing changes.
