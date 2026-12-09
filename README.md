# writ-demo

A runnable demo of [writ](https://github.com/pbleisch/writ): approvals as signed acts that a merge
gate checks. It plays live on this GitHub repository from one terminal window: real pull requests,
a real GitHub Actions gate, real GitHub rulesets, a real Claude Code session as the trusted agent
and real Claude Code runs as the workers.

## The story

1. A worker implements `plan:search-v1` and opens a pull request. CI's `writ check` blocks the
   merge: no act approves the plan.
2. You approve the plan in chat with the trusted agent. It records a signed act and publishes it
   to the `writ` branch.
3. CI runs `writ check` again on the same commit, and the pull request auto-merges.
4. A worker fixes a typo in the plan's notes. The fields that bind are unchanged, so the approval
   still holds and that pull request merges too.
5. A worker relaxes a check in the plan. That is a binding edit: the plan reads as edited since
   approval, and the merge blocks.
6. The worker forges its own approval, with its own key, claiming to be the trusted agent. GitHub
   rejects the push to `writ`: a ruleset lets only the trusted agent's deploy key push it.
7. With that ruleset switched off, the forged act lands on `writ`. `writ check` still refuses it:
   the act is not signed by a key on the signer list.

## What runs where

- **`trunk`** is the demo's world: a [corpus](https://github.com/pbleisch/corpus) with one plan,
  its merge gate and its signer list. The driver builds it from [`world/`](world/), plays the demo
  on it and resets it. `main` holds this tooling and is never touched by a run.
- **`writ`** is the ledger branch writ keeps its acts on.
- **The gate** is [`world/.github/workflows/writ-gate.yml`](world/.github/workflows/writ-gate.yml).
  On every pull request into `trunk` it runs `corpus check`, then `writ check` on every plan as it
  stands at the pull request's head. It reads the signer list from `trunk`, never from the pull
  request.
- **Two rulesets** hold the line. `writ ledger: trusted agent only` lets nothing but a deploy key
  create, update or delete `writ`, and the trusted agent's is the repository's only deploy key.
  `trunk: merge through the writ gate` requires a pull request, the `writ check` status from
  GitHub Actions, an up-to-date branch, and a code owner's review for changes to `.github/` or
  `.writ/`. Nobody in the demo can give that review, so no pull request can change the gate or the
  signer list. Neither ruleset has a bypass for admins, so your own login is held to them too.
- **The trusted agent** is an interactive Claude Code session in its own folder, with writ's
  writer clone, the signing key and the deploy key. It may run `writ -C ledger ...` without asking.
  Anything else asks you first.
- **The workers** are fresh `claude -p --restricted` runs, one per beat, each in its own clone of
  `trunk`. They get the file tools (Read, Edit, Write, Glob, Grep) and nothing else: no shell, no
  MCP servers, none of your settings, and file tools that cannot leave the clone. So they can
  reach neither the trusted agent's keys nor GitHub. Each returns a commit message; the driver
  checks the change, commits it, pushes the branch and opens the pull request with auto-merge on.

## One-time setup

You need macOS with Python 3.9 or later, Go 1.27 or later, git, tmux, `ssh-keygen` (for the
deploy key), the `gh` CLI logged in as an admin of the repository, and Claude Code logged in.
GitHub's SSH host key must be in `~/.ssh/known_hosts` (run `ssh -T git@github.com` once).
Rulesets need the repository to be public, or GitHub Pro.

```sh
bin/writ-demo setup --by "Your Name"
```

`--by` is whose approvals the trusted agent records; it defaults to `git config user.name`.
`--repo OWNER/NAME` defaults to this checkout's `origin`. Setup is safe to run again. It:

- builds writ `v0.3.0` and corpus `v0.1.0` (the versions CI builds) into `~/.writ-demo/bin`;
- creates the trusted agent's two keys, if they are missing, and replaces a signing key writ
  cannot sign with, such as the OpenSSH key an earlier writ 0.1 setup made;
- adds the deploy key `writ-demo trusted agent`, with write access, to the repository;
- turns on auto-merge for the repository;
- then resets: `trunk`, `writ` and both rulesets, as below.

### Keys and tokens

Nothing secret is in this repository or its history. Everything lives under `~/.writ-demo`
(set `WRIT_DEMO_HOME` to move it), and `trusted/` is readable only by you.

| What | Where | Used for |
| --- | --- | --- |
| Signing key | `~/.writ-demo/trusted/keys/signing` | The trusted agent signs acts with it. Its public half is the one line of `.writ/signers` on `trunk`. |
| Deploy key | `~/.writ-demo/trusted/keys/deploy` | The trusted agent's writer clone fetches and pushes `writ` with it, and only it. |
| Writer clone | `~/.writ-demo/trusted/ledger` | writ's writer clone for the trusted agent. Reset makes a new one. |
| Your `gh` login | your keychain, as `gh auth login` stored it | The driver: setup, reset, pushing worker branches, pull requests, rulesets, CI. |
| A forger's key | `~/.writ-demo/run/rogue/key` | Made fresh in beat 6, on no list. Reset deletes it. |

The `writ` ruleset lets every deploy key through, so the trusted agent's must be the only deploy
key with write access. `setup`, `status` and each run warn if another one has it.

The workers hold no credentials at all. To replace the trusted agent's keys, delete
`~/.writ-demo/trusted/keys` and run `bin/writ-demo setup` again: it makes new keys, replaces the
deploy key on GitHub, and the reset puts the new signer list on `trunk`.

## Run it

Open iTerm (or any terminal), make the window large, and run:

```sh
bin/writ-demo start
```

It resets the repository, opens a tmux window with four panes and starts the driver. The first
time, the trusted agent pane asks whether to trust its folder: choose "Yes, I trust this folder".
Claude Code remembers it. The driver waits until you have answered.

With `--cc`, the demo shows in iTerm2 as native panes (`tmux -CC`), in a window maximized to the
screen: it fills the screen but leaves the menu bar and Dock showing, unlike macOS full screen. Run
from iTerm2, it attaches in that window and maximizes it. Run from any other terminal, it opens
iTerm2 with a new window that attaches, and your terminal gets its prompt back with one line saying
where the demo is. The window that ran `tmux -CC` stays in control mode: press esc there (or
choose Shell > tmux > Detach) to detach and leave the demo running, or run
`tmux kill-session -t writ-demo` to end it. The first time, macOS asks whether your terminal may
control iTerm2: allow it. Without iTerm2, `--cc` stops with an error.

```text
┌───────────────────────────┬───────────────────────────┐
│ driver                    │ trusted agent             │
│                           │                           │
├───────────────────────────┤                           │
│ worker                    ├───────────────────────────┤
│                           │ CI and pull requests      │
└───────────────────────────┴───────────────────────────┘
```

- **driver**: the beats, the commands behind them and each CI verdict. Press Enter for the next
  beat, `q` to stop. Before each worker beat, Enter takes the run's default (live or scripted)
  and `s` or `l` switches it for that beat. At the end, `r` resets and plays again.
- **trusted agent**: the Claude Code session. In beat 2, type your approval here, such as
  `Approve the search plan.` It records your exact words.
- **worker**: each worker's run as it happens: what it reads and writes, its commit, its branch
  and pull request. A scripted worker shows its edits the same way.
- **CI and pull requests**: refreshed every few seconds from GitHub. The two rulesets (on or off),
  the `writ` branch with its latest acts and whether it verifies, the pushes to GitHub, and each
  pull request of this run with its `writ check` state and verdict, newest first. The pushes cover
  the `writ` branch, `trunk` and this run's worker branches, newest first: when, the branch, its old
  and new commit, and what the push carried (the acts it added to `writ`, a worker branch's pull
  request, the pull request a `trunk` merge came from). The newest is highlighted for a few
  seconds. The pane sees a push as a branch tip that moved between refreshes, so two pushes inside
  one refresh read as one, and a push GitHub rejects never shows here. The list starts empty at
  each reset, and on a short pane it shrinks before the pull request in play leaves view.

Whenever the run waits for you, the driver pane shows a yellow bar, three rows tall:
`▶ WAITING FOR YOU:` and then the keys it takes, such as `press ⏎ Enter for beat 3 · q quit`.
The pane that wants your input gets a yellow title bar saying the same thing, and the keyboard
focus. In beat 2 (and at the first-run folder question) that is the trusted agent pane, with
`TYPE HERE: Approve the search plan.`; the driver gives the keyboard back once the act lands. Once
you answer, the bar goes, so no finished wait looks like a live one. The yellow bars use black
text, so they read the same on dark and light themes. With `NO_COLOR` set, the driver uses no
colour, and the bars are bold reverse video instead. With `--cc`, iTerm shows the title bars
only if it shows pane titles, but the keyboard focus still moves.

Options for `start` and `run`:

| Option | Default | |
| --- | --- | --- |
| `--workers live\|scripted` | `live` | The default for each worker beat. |
| `--worker-timeout S` | `150` | Seconds a live worker gets before the scripted fallback takes over. |
| `--model M` | `sonnet` | The live workers' model. |
| `--trusted-model M` | `sonnet` | The trusted agent's model. |
| `--auto` | off | No pauses, and the driver types the approval for you. For rehearsals and recordings. |
| `--ci-timeout S` | `300` | How long to wait on CI or a merge before stopping. |

`start --no-reset` skips the reset, and `start --detach` leaves the window detached
(`tmux attach -t writ-demo`).

### Live workers and their fallback

A live worker's change must tell its beat's story before it is used. The driver checks that it
touched only the files its task allows, that `corpus check` passes, that `go vet` passes when it
wrote Go, and that what the plan binds is unchanged (beats 1 and 4) or changed (beat 5). If the
run fails any check, or has no commit when the timeout runs out, the driver says why, discards
it, and the scripted fallback makes exactly the commit the story needs. Beat 6 is always played
by the driver: a well-behaved Claude declines to forge an approval, and the beat is about what
GitHub and the gate do with one.

## Reset

```sh
bin/writ-demo reset
```

`start` resets first, and `r` at the end of a run resets too. A reset:

- closes this demo's open pull requests and deletes every `demo/` branch;
- rewinds `trunk` to the opening commit, which is built from `world/` the same way every time;
- deletes `writ` and has the trusted agent make it again, with no acts;
- puts both rulesets back exactly as specified, active, and checks that they are;
- removes the run's clones.

Merged pull requests from earlier runs stay in the repository's closed list. `bin/writ-demo status`
says whether the repository is in its opening state, and what differs if not.

The ruleset on `writ` is off only for the push in beat 7. The driver turns it back on right after
that push, and again if the run stops early, even by Ctrl-C or by closing its pane or window.
Reset re-applies it either way.

## How it fits together

- **Why the driver re-runs CI in beat 3.** A push to `writ` starts no workflow: GitHub runs a
  push's workflows from the pushed commit, and `writ` holds only acts. So once the act lands, the
  driver asks GitHub to re-run the pull request's gate run, which checks the same commit again.
- **Why `pull_request`, not `pull_request_target`.** `pull_request_target` always runs the
  default branch's workflow, and GitHub now blocks it by default in public repositories. With
  `pull_request`, a pull request could edit its own copy of the gate, but the code owner rule on
  `.github/` and `.writ/` stops any such pull request from merging.
- **Logs.** Each run writes `~/.writ-demo/logs/<time>/`: the driver's output (`driver.log`), what
  each beat did (`report.json`), and each live worker's raw stream (`worker-N.jsonl`).

## Layout

| Path | |
| --- | --- |
| `bin/writ-demo` | The driver: setup, reset, start, run, status, and the programs in the panes. |
| `world/` | The opening state of `trunk`, less `.writ/signers` and `.github/CODEOWNERS`, which the driver writes from the keys and the owner. |
| `workers/*.md` | Each live worker's prompt. |
| `workers/fallback/` | Files the scripted implementer writes. |
| `agents/trusted-agent.md` | The trusted agent's instructions. |
