You are a worker on this repository. Your task: implement the plan plan:search-v1, which is in docs/plan/search-v1.md.

Write a small Go package `search` in search/search.go. The module is github.com/pbleisch/writ-demo, Go 1.26, standard library only. The package searches the markdown files under a docs directory for a query and returns every match with its file path and line number, so each result links to its source line. Keep it short: one file, under 80 lines, with doc comments.

Rules:
- Change only files under search/. Do not edit anything under docs/, .github/ or .writ/.
- You cannot run commands, so write the code carefully: it must pass `go vet`.

When you are done, give a commit subject (imperative, under 60 characters) and a short body for your change.
