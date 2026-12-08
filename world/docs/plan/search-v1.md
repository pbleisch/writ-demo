---
id: search-v1
type: plan
title: Search, version 1
fields:
  statement: Add full-text search over the docs.
  checks:
    - Results return in under 200 ms on the full corpus.
    - Every result links to its source line.
---

# Search, version 1

## Notes

Background: the docs are already indexed nightly, so search can
read teh existing index. Ranking ideas are parked for version 2.
