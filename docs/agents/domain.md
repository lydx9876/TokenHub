# Domain docs

How engineering skills consume this repository's domain documentation while exploring
the codebase.

## Read these before exploring

- **`GLOSSARY.md`** at the repository root, or
- **`GLOSSARY-MAP.md`** at the repository root if it exists, which points to one
  `GLOSSARY.md` per context. Read every one relevant to the topic.
- **`docs/adr/`** — read the ADRs that touch the area you are about to work in. In a
  multi-context repository, also check `src/<context>/docs/adr/` for context-scoped
  decisions.

Legacy filenames `CONTEXT.md` and `CONTEXT-MAP.md` are read the same way when present;
`GLOSSARY.md` / `GLOSSARY-MAP.md` take precedence.

If none of these files exist, **continue silently**. Do not flag their absence and do
not suggest creating them up front. The `/domain-modeling` skill (reached via
`/grill-with-docs` and `/improve-codebase-architecture`) creates them lazily when terms
or decisions are actually settled.

## File structure

Single-context repository (this repository):

```text
/
├── GLOSSARY.md
├── docs/adr/
│   ├── 0001-example-decision.md
│   └── 0002-another-decision.md
└── (backend/, frontend/, sdk/, ...)
```

Multi-context repository (a root `GLOSSARY-MAP.md` exists):

```text
/
├── GLOSSARY-MAP.md
├── docs/adr/                          ← system-level decisions
└── src/
    ├── ordering/
    │   ├── GLOSSARY.md
    │   └── docs/adr/                  ← context-specific decisions
    └── billing/
        ├── GLOSSARY.md
        └── docs/adr/
```

## Use the glossary's vocabulary

When your output names a domain concept (in an issue title, a refactoring proposal, a
hypothesis, a test name), use the terms defined in `GLOSSARY.md`. Do not drift to
synonyms the glossary explicitly avoids.

If a concept you need is not in the glossary, that is a signal: either you are inventing
language the project does not use (reconsider), or there is a real gap (record it for
`/domain-modeling`).

## Flag ADR conflicts

If your output contradicts an existing ADR, surface it explicitly instead of silently
overriding it:

> _Conflicts with ADR-0007 (event-sourced orders) — but worth reopening because…_
