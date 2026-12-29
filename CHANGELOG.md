# Changelog

Each release names the version of terminu design (tdp) it follows.

## v0.3.1 — tdp v1.3.11

- When the branch, tag or stash under `[2]`'s cursor moves to another commit (a pull, a commit, or a commit made
  outside gittu), `[3]` follows it to that commit at once (tdp v1.3.10); it used to stay where it was until the cursor
  moved
- After a commit, `[2]` goes to the current branch, and `[3]` names it with its cursor on the new commit; with `[2]`
  left on another branch, `[3]` used to name that branch while its cursor sat on the new commit
- A filter half typed in `[3]`, `[4]` or `[5]` stays when a change made outside gittu moves that panel on: the typing
  row, the text and the focus stay, and the filter applies to the new list; `[3]` follows the branch only to a commit
  its filter shows (tdp v1.3.11). The filter used to be cleared, and the next key landed on the list
- When an operation stops on conflicts and `[1]` goes to the first conflicted file, `[4]` keeps its filter on that
  file's history (tdp v1.3.11); it used to clear it

## v0.3.1-beta.1 — tdp v1.3.11

- When the branch, tag or stash under `[2]`'s cursor moves to another commit (a pull, a commit, or a commit made
  outside gittu), `[3]` follows it to that commit at once (tdp v1.3.10); it used to stay where it was until the cursor
  moved
- After a commit, `[2]` goes to the current branch, and `[3]` names it with its cursor on the new commit; with `[2]`
  left on another branch, `[3]` used to name that branch while its cursor sat on the new commit
- A filter half typed in `[3]`, `[4]` or `[5]` stays when a change made outside gittu moves that panel on: the typing
  row, the text and the focus stay, and the filter applies to the new list; `[3]` follows the branch only to a commit
  its filter shows (tdp v1.3.11). The filter used to be cleared, and the next key landed on the list
- When an operation stops on conflicts and `[1]` goes to the first conflicted file, `[4]` keeps its filter on that
  file's history (tdp v1.3.11); it used to clear it

## v0.3.0 — tdp v1.3.9

- `p` and `P` on a branch in `[2]` pull and push that branch without checking it out. Pull only moves it forward to its
  upstream; when both it and its upstream have commits the other lacks, it is to be checked out to merge or rebase.
  On the current branch they are the global Pull and Push
- Fetch and Pull all take out the remote branches deleted on the remote, so a local branch that tracked one says
  `upstream gone`; they used to stay, and the remote and local branches did not match. Tags stay as they are
- Push on a branch goes to its upstream even when the name there is another, and with no upstream it asks to push and
  track it, as the global Push does; it used to push to the same name and track nothing
- Comparing two commits is the Diffing mode now, as its frame says (tdp v1.3.7); `D` starts it as before
- On Windows, closing the console window no longer leaves gittu waiting to end
- The README shows gittu's icon under its title (tdp v1.3.9)

## v0.3.0-beta.1 — tdp v1.3.9

- `p` and `P` on a branch in `[2]` pull and push that branch without checking it out. Pull only moves it forward to its
  upstream; when both it and its upstream have commits the other lacks, it is to be checked out to merge or rebase.
  On the current branch they are the global Pull and Push
- Fetch and Pull all take out the remote branches deleted on the remote, so a local branch that tracked one says
  `upstream gone`; they used to stay, and the remote and local branches did not match. Tags stay as they are
- Push on a branch goes to its upstream even when the name there is another, and with no upstream it asks to push and
  track it, as the global Push does; it used to push to the same name and track nothing
- Comparing two commits is the Diffing mode now, as its frame says (tdp v1.3.7); `D` starts it as before
- On Windows, closing the console window no longer leaves gittu waiting to end
- The README shows gittu's icon under its title (tdp v1.3.9)

## v0.2.0 — tdp v1.3.6

- Every line between the panels moves, from the panel you are on: `>` and `<` make it wider and narrower, `+` and `-`
  taller and shorter, `=` puts every line back; kept by terminal width and height in `state.yaml`. `>` on a panel on
  the right now widens it, where `<` and `>` used to move the left's line the way they pointed. The `left` key they
  kept in `state.yaml` is no longer used: the lines are kept under `lines` now, so set them again, and delete it
- `gittu update` and the install scripts find the latest release on github.com, not through GitHub's API, which
  refuses a network that is not signed in after 60 lookups an hour

## v0.2.0-beta.1 — tdp v1.3.6

- Every line between the panels moves, from the panel you are on: `>` and `<` make it wider and narrower, `+` and `-`
  taller and shorter, `=` puts every line back; kept by terminal width and height in `state.yaml`. `>` on a panel on
  the right now widens it, where `<` and `>` used to move the left's line the way they pointed. The `left` key they
  kept in `state.yaml` is no longer used: the lines are kept under `lines` now, so set them again, and delete it
- `gittu update` and the install scripts find the latest release on github.com, not through GitHub's API, which
  refuses a network that is not signed in after 60 lookups an hour

## v0.1.1 — tdp v1.3.5

- Windows 10 1809 and later (amd64, arm64): Scoop, a PowerShell install script and `gittu update`. A conflicted file
  opens in the editor set in git, else in Microsoft Edit, else in vim; with none, gittu says what to install
- With no answer about the terminal's background (as in a tmux popup), the second row of a commit takes a flat colour
  instead of a fade cut short; in tmux the background is asked for first, so it is found
- A working tree file with CRLF where git keeps LF (core.autocrlf, Git for Windows' default) shows no change on those
  line endings, as `git diff` does

## v0.1.0 — tdp v1.3.3

- First version: a git client for the terminal, one screen of five panels: the files to commit above the branches,
  remote branches, tags and stashes on the left; the commits and their graph on the right, with the message and the
  files of the commit under the cursor below them
- The history graph: one row a commit, each line of history in its own colour, the branches and tags on their
  commits; `z` puts the commits or the message on the whole screen
- A commit's files and a file's two versions side by side; two commits compared the same way
- Every git operation from the `Space` menu: check out, merge, rebase, cherry-pick, revert, reset, branch, tag,
  rename, delete, stash, fetch, pull, push, each asking what it needs before it runs
- The files to commit: `s` stages and unstages, and the right shows the diff of the file under the cursor and the
  commits that changed it; discard, commit and amend
- Conflicts resolved in the editor git uses, or one block at a time (mine, theirs or both); `r` marks a file
  resolved, asking first only while conflict markers remain; abort or continue a merge, rebase, cherry-pick or revert
- `<` and `>` set the width of the left, kept for each terminal width in `state.yaml`
- It runs the git you have: your hooks, credential helper, ssh keys and settings work as they do in the shell
- macOS and Linux (WSL too)

## v0.1.0-beta.1 — tdp v1.3.3

- First version: a git client for the terminal, one screen of five panels: the files to commit above the branches,
  remote branches, tags and stashes on the left; the commits and their graph on the right, with the message and the
  files of the commit under the cursor below them
- The history graph: one row a commit, each line of history in its own colour, the branches and tags on their
  commits; `z` puts the commits or the message on the whole screen
- A commit's files and a file's two versions side by side; two commits compared the same way
- Every git operation from the `Space` menu: check out, merge, rebase, cherry-pick, revert, reset, branch, tag,
  rename, delete, stash, fetch, pull, push, each asking what it needs before it runs
- The files to commit: `s` stages and unstages, and the right shows the diff of the file under the cursor and the
  commits that changed it; discard, commit and amend
- Conflicts resolved in the editor git uses, or one block at a time (mine, theirs or both); `r` marks a file
  resolved, asking first only while conflict markers remain; abort or continue a merge, rebase, cherry-pick or revert
- `<` and `>` set the width of the left, kept for each terminal width in `state.yaml`
- It runs the git you have: your hooks, credential helper, ssh keys and settings work as they do in the shell
- macOS and Linux (WSL too)
