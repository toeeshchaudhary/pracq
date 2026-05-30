---
name: Git Essentials
tags: [git, vcs]
---

# What does `git init` do?
Creates a new empty `.git/` directory, turning the current folder into a repo.

---

# What does `git clone <url>` do?
Copies a remote repo locally, sets `origin` to the URL, and checks out the default branch.

---

# What does `git status` show?
Current branch, staged changes, unstaged changes, and untracked files.

---

# Difference between `git add file`, `git add -p`, and `git add .`?
`add file` stages one file; `add -p` stages hunks interactively; `add .` stages everything in cwd.

---

# What does `git commit -m "msg"` do?
Records the staged snapshot with the given message as a new commit on the current branch.

---

# Q: What does `git commit --amend` do?
- [ ] Creates a new commit alongside the previous one
- [x] Replaces the last commit with a new one (new SHA) including staged changes
- [ ] Reverts the last commit
- [ ] Pushes the last commit to origin
> Rewrites history — avoid amending commits that have been pushed and shared.

---

# What does `git log --oneline --graph` show?
A compact, graphical history showing branches and merges, one commit per line.

---

# What does `git log -p` add?
The full patch (diff) introduced by each commit.

---

# `git diff` vs `git diff --staged` vs `git diff HEAD`?
`diff` shows unstaged; `--staged` shows what's staged; `HEAD` shows all uncommitted changes.

---

# How do you diff two branches?
`git diff main..feature` (commits in feature not in main) or `main...feature` (symmetric).

---

# How do you list, create, and delete branches?
List: `git branch`. Create: `git branch name`. Delete: `git branch -d name` (or `-D` to force).

---

# Q: When does `git branch -d feature` refuse to delete?
- [ ] Always — you need `-D`
- [x] When the branch has unmerged commits not reachable from HEAD
- [ ] When the branch is older than 30 days
- [ ] When you're on the branch
> `-D` (force) overrides the safety check.

---

# `git checkout` vs `git switch`?
`switch` is the newer, branch-only version of `checkout`. Use `switch -c name` to create.

---

# Fast-forward vs `--no-ff` merge?
Fast-forward moves the branch pointer forward when possible. `--no-ff` forces a merge commit.

---

# How do you resolve a merge conflict?
Edit the files (remove `<<<<<<<`/`=======`/`>>>>>>>` markers), `git add` them, then `git commit`.

---

# What does `git rebase main` do on a feature branch?
Reapplies your commits one-by-one on top of `main`'s tip, giving a linear history.

---

# What does `git rebase -i HEAD~5` let you do?
Interactively reorder, squash, fixup, edit, or drop the last 5 commits.

---

# What does `git rebase --onto newbase oldbase branch` do?
Moves commits in `branch` that come after `oldbase` onto `newbase`. Useful for surgical history rewrites.

---

# Q: What does `git reset --soft HEAD~1` do?
- [ ] Discards the last commit and all its changes
- [x] Undoes the last commit but keeps changes staged
- [ ] Undoes the last commit and unstages changes
- [ ] Reverts the last commit with a new commit
> `--mixed` (default) keeps changes unstaged; `--hard` throws them away.

---

# `git reset --mixed` vs `--hard`?
`--mixed` (default) keeps working tree changes but unstages them. `--hard` discards everything.

---

# `git reset` vs `git revert`?
`reset` rewrites history (moves HEAD). `revert` creates a NEW commit that undoes a prior one — safe for shared branches.

---

# What does `git restore file` do?
Discards unstaged changes in `file`. Use `--staged` to unstage without changing working tree.

---

# What does `git stash` (or `stash push`) do?
Saves your dirty working tree and index, then resets to clean HEAD.

---

# `git stash pop` vs `git stash apply`?
`pop` applies and drops the stash. `apply` keeps it in the stash list.

---

# How do you list and drop stashes?
`git stash list` shows them; `git stash drop stash@{0}` removes one.

---

# What does `git cherry-pick <sha>` do?
Applies the diff from a single commit onto the current branch as a new commit.

---

# Lightweight vs annotated tag?
Lightweight: `git tag v1.0` — just a pointer. Annotated: `git tag -a v1.0 -m "msg"` — full object with author, date, message.

---

# How do you add and inspect remotes?
`git remote add origin <url>`; `git remote -v` lists them with URLs.

---

# How do you change a remote's URL?
`git remote set-url origin <new-url>`.

---

# What does `git push -u origin feature` do?
Pushes `feature` and sets `origin/feature` as its upstream so future `git push`/`pull` work without args.

---

# Q: Difference between `--force` and `--force-with-lease`?
- [ ] They're aliases
- [x] `--force-with-lease` refuses if the remote moved since you fetched, preventing clobbering teammates
- [ ] `--force-with-lease` is faster
- [ ] `--force-with-lease` only works on tags
> Always prefer `--force-with-lease` when force-pushing rewritten history.

---

# `git pull` vs `git pull --rebase`?
Plain `pull` does fetch + merge (may create merge commit). `--rebase` replays your local commits on top, keeping history linear.

---

# `git fetch` vs `git pull`?
`fetch` downloads remote objects/refs only. `pull` = `fetch` + `merge` (or rebase) into your branch.

---

# What does `git reflog` show?
A local log of every move of HEAD — your safety net for recovering "lost" commits after resets/rebases.

---

# What does `git bisect` do?
Binary-search through history (`good`/`bad` markers) to find the commit that introduced a bug.

---

# What does `git blame file` show?
For each line, the last commit and author that modified it.

---

# What is `.gitignore`?
A file listing path patterns Git should never track. Already-tracked files must be `git rm --cached`'d first.

---

# What is a submodule?
A pinned reference to another repo nested inside yours. Init with `git submodule update --init --recursive`.

---

# Q: What's the difference between fast-forward and three-way merge?
- [ ] Three-way is faster
- [x] Fast-forward just moves the branch pointer; three-way creates a merge commit with two parents
- [ ] Fast-forward always loses commits
- [ ] Three-way only works with rebases
> Three-way is needed when both branches have diverging commits.

---

# What is detached HEAD?
HEAD points directly at a commit instead of a branch. New commits made here are easily lost — create a branch to keep them.

---

# `HEAD` vs `HEAD~1` vs `HEAD^`?
`HEAD` = current commit. `HEAD~1` and `HEAD^` both = its first parent. `HEAD^2` = second parent (merge commits).

---

# What does `origin/main` refer to?
Your local cached pointer to where `main` was on the remote `origin` as of your last fetch.
