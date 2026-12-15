# Issue tracker: local markdown

Issues and specs for this repository live as markdown files under `.scratch/`, not in
GitHub Issues. The GitHub remote is used for code and pull requests only.

## Layout

- One feature per directory: `.scratch/<feature-slug>/`
- The spec is `.scratch/<feature-slug>/spec.md`
- Each implementation issue is a separate file under
  `.scratch/<feature-slug>/issues/<NN>-<slug>.md`, numbered from `01`. Never merge
  tickets into a single tickets file.
- Record the triage state in a `Status:` line near the top of each issue file. The
  role strings are defined in `triage-labels.md`.
- Append comments and conversation history at the bottom of the file under a
  `## Comments` heading.

## When a skill says "publish to the issue tracker"

Create the file (and its directory, if needed) under `.scratch/<feature-slug>/`.

## When a skill says "fetch the relevant tickets"

Read the files at the paths given. Users normally pass the path or the issue number
directly.

## Wayfinding operations

Used by `/wayfinder`. The **map** is one file; every ticket is its own **child** file.

- **Map**: `.scratch/<effort>/map.md` — Notes / Decisions-so-far / Fog body.
- **Child tickets**: `.scratch/<effort>/issues/NN-<slug>.md`, numbered from `01`, with
  the question in the body. A `Type:` line records the ticket type
  (`research`/`prototype`/`grilling`/`task`); a `Status:` line records
  `claimed`/`resolved`.
- **Blocking**: a `Blocked by: NN, NN` line near the top. The ticket unblocks when
  every file it lists is `resolved`.
- **Frontier**: scan `.scratch/<effort>/issues/` for open, unblocked, unclaimed files;
  the lowest number wins.
- **Claim**: set `Status: claimed` and save before doing any work.
- **Resolve**: append the answer under a `## Answer` heading, set `Status: resolved`,
  then append a context pointer (gist + link) to the map's Decisions-so-far.

## Repository conventions

- Write issue and ticket titles and bodies in English, matching the GitHub issue and
  pull request language rules in `AGENTS.md`.
- Never include API keys, provider credentials, tokens, cookies, unredacted environment
  files, or other secrets in a ticket.
- Keep `.scratch/` untracked in git: these are working files, not repository content.
  Commit them only when a ticket is deliberately meant to be shared.
