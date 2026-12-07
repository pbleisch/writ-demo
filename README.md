# writ demo: trunk

This branch is the demo's world: a small corpus with one plan,
[`plan:search-v1`](docs/plan/search-v1.md), and a merge gate. The driver on
`main` builds it, plays the demo on it, and resets it.

- `docs/` is the corpus: `docs/_schema/plan.yaml` says a plan's `statement`
  and `checks` bind, so editing them ends an approval and editing the notes
  does not.
- `.github/workflows/writ-gate.yml` runs `writ check` on every pull request
  into trunk. A pull request merges only when each plan, as it stands at the
  pull request's head, has an approval in force.
- `.writ/signers` lists the one key whose acts count: the trusted agent's.
  The gate reads it from trunk, never from the pull request.
- Approvals live on the `writ` branch. Only the trusted agent's deploy key may
  push it.
