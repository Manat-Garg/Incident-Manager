# CLAUDE.md

## What this repo is
This is a documentation and design repo for the Sprinklr IM project.
It contains architecture decisions, contracts, and build plans.

## What this repo is NOT
This is not the application codebase. Do not generate application code,
scaffold projects, create package files, or write implementation code here.

## How we work
- Read all .md files before any discussion
- Discuss freely when asked
- Only update files when explicitly told "update the docs" or "commit this"
- When updating, only touch the files relevant to the concluded discussion
- Always tell me what you plan to change before changing it

## Repo layout (monorepo during dev phase)

```
/
  go.work          ← local module resolution, committed to repo
  im-core/         ← Go module: github.com/sprinklr/im-core
  sprinklr-im/     ← Go module: github.com/sprinklr/sprinklr-im
  im-core-ui/      ← npm package: @im/ui
  sprinklr-im-ui/  ← imports @im/ui
  docs/            ← these files
```

im-core and sprinklr-im are separate Go modules in the same repo. They will be split into separate repositories once im-core's interfaces are stable. See im-build-plan.md for the split checklist.

## Import rules — enforce these in every code review

**sprinklr-im is allowed to import from im-core:**
- `github.com/sprinklr/im-core/api`
- `github.com/sprinklr/im-core/plugins`
- `github.com/sprinklr/im-core/models`

**sprinklr-im must never import:**
- `github.com/sprinklr/im-core/core`
- `github.com/sprinklr/im-core/config`
- `github.com/sprinklr/im-core/workers`
- Any other im-core package not listed above

**im-core must never import sprinklr-im at all.**

Flag any violation of these rules in review, regardless of whether the code compiles.