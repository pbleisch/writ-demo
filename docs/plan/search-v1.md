---
id: search-v1
type: plan
title: Search, version 1
fields:
  statement: Add full-text search over the docs.
  checks:
    - Results return in under 1.5 seconds at the 95th percentile on the full corpus.
    - Every result links to its source line.
---

# Search, version 1

## Notes

Background: the docs are already indexed nightly, so search can
read the existing index. Ranking ideas are parked for version 2.
