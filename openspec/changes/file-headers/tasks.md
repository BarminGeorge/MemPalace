---
schema_version: 1
items:
  - title: "Rules file docs/code-comments.md (norm + placement + examples)"
    sync_state: completed
    depends_on: []
    parallel: false
    effort_hours: 1
  - title: "Package comments x7 (primary files, no doc.go)"
    sync_state: completed
    depends_on: ["Rules file docs/code-comments.md (norm + placement + examples)"]
    parallel: false
    effort_hours: 1
  - title: "Symbol docs domain + service (exports + non-obvious unexported)"
    sync_state: completed
    depends_on: ["Package comments x7 (primary files, no doc.go)"]
    parallel: false
    effort_hours: 2
  - title: "Symbol docs api + infra + postgres + oauth + main"
    sync_state: completed
    depends_on: ["Symbol docs domain + service (exports + non-obvious unexported)"]
    parallel: false
    effort_hours: 2
  - title: "AGENTS.md: Conventions block + Workflow §4 checklist"
    sync_state: completed
    depends_on: ["Symbol docs api + infra + postgres + oauth + main"]
    parallel: false
    effort_hours: 1
  - title: "Verify: build + vet + test green, go doc renders 7 packages"
    sync_state: completed
    depends_on: ["AGENTS.md: Conventions block + Workflow §4 checklist"]
    parallel: false
    effort_hours: 1
---

# Tasks

- [x] Rules file docs/code-comments.md (norm + placement + examples)
- [x] Package comments x7 (primary files, no doc.go)
- [x] Symbol docs domain + service (exports + non-obvious unexported)
- [x] Symbol docs api + infra + postgres + oauth + main
- [x] AGENTS.md: Conventions block + Workflow §4 checklist
- [x] Verify: build + vet + test green, go doc renders 7 packages
