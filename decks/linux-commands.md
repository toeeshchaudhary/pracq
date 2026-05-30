---
name: Linux Commands
tags: [linux, cli]
---

# What does `ls -l` show?
Long listing: permissions, links, owner, group, size, mtime, name.

---

# What do `ls -a` and `ls -A` show?
`-a` shows all including `.` and `..`; `-A` shows hidden but excludes `.`/`..`.

---

# Q: Which `ls` flag prints human-readable sizes (KB, MB, GB)?
- [ ] `-H`
- [ ] `-s`
- [x] `-h`
- [ ] `--readable`
> `-h` works with `-l` or `-s` to format sizes like `4.2K`, `1.5G`.

---

# What does `ls -t` do?
Sorts by modification time, newest first. Combine with `-r` to reverse.

---

# What do `cd` (no args) and `cd -` do?
`cd` goes to `$HOME`. `cd -` goes to the previous directory and prints it.

---

# What does `pwd` print?
The absolute path of the current working directory.

---

# What does `mkdir -p a/b/c` do?
Creates the full path, including any missing parents, with no error if it exists.

---

# Q: What does `rm -rf /tmp/x` do?
- [ ] Removes only empty directories
- [x] Recursively force-deletes the path, ignoring missing files and prompts
- [ ] Prompts before each deletion
- [ ] Moves to trash
> `-r` recurses, `-f` forces and suppresses prompts. Dangerous with globs or variables.

---

# How do you copy a directory recursively?
`cp -r src/ dst/` (or `cp -a` to also preserve perms, links, timestamps).

---

# What does `mv` do besides moving files?
Renames them: `mv old new`. Same syscall — no copy if on the same filesystem.

---

# What does `touch file` do?
Creates `file` if missing; otherwise updates its access and modification times.

---

# Difference between `cat` and `less`?
`cat` dumps the whole file to stdout. `less` paginates with search (`/`) and scrolling.

---

# What does `head -n 20 file` do? And `tail`?
`head` prints first 20 lines; `tail -n 20` prints the last 20.

---

# Q: What does `tail -f file` do?
- [ ] Prints the file and exits
- [x] Streams new lines as they're appended to the file
- [ ] Prints the first line forever
- [ ] Follows file renames automatically
> Use `tail -F` to also follow across rotations/renames.

---

# What does `grep -r 'foo' .` do?
Recursively searches for `foo` in all files under the current directory.

---

# What do `grep -i`, `-v`, and `-E` do?
`-i` case-insensitive, `-v` invert match (lines NOT matching), `-E` extended regex.

---

# How do you find files by name with `find`?
`find . -name '*.log'` (case-sensitive) or `-iname` for case-insensitive.

---

# `find` flags for type, size, and mtime?
`-type f|d|l`, `-size +10M`, `-mtime -7` (modified within last 7 days).

---

# What does `awk '{print $2}'` do?
Prints the 2nd whitespace-separated field of each line.

---

# Q: What does `sed 's/foo/bar/g' file` do?
- [ ] Replaces only the first `foo` on each line
- [x] Replaces every `foo` with `bar` on every line, printing to stdout
- [ ] Edits the file in place
- [ ] Deletes lines containing `foo`
> Add `-i` to edit in place. Without `g`, only the first match per line.

---

# What does `sort | uniq -c` do?
Sorts lines, then collapses adjacent duplicates and prefixes each with its count.

---

# What does `wc -l` count?
Lines. `wc` also gives `-w` (words), `-c` (bytes), `-m` (chars).

---

# What does `cut -d',' -f2,4` do?
Splits each line on `,` and prints the 2nd and 4th fields.

---

# What does `tr 'a-z' 'A-Z'` do?
Translates lowercase to uppercase on stdin. Also `tr -d` deletes chars.

---

# What does `xargs` do?
Builds and runs commands from stdin args, e.g. `find . -name '*.tmp' | xargs rm`.

---

# What does `ps aux` show?
All processes for all users with CPU/mem usage and full command lines.

---

# What does `top` do?
Live, sorted view of running processes. Press `q` to quit, `M` to sort by memory.

---

# Q: What does `kill -9 PID` do?
- [ ] Sends SIGTERM (graceful)
- [ ] Sends SIGHUP (reload)
- [x] Sends SIGKILL — the kernel kills the process, no cleanup
- [ ] Asks the process to dump core
> SIGKILL cannot be caught or ignored. Prefer plain `kill` (SIGTERM) first.

---

# What do `jobs`, `fg`, `bg`, and `&` do?
`jobs` lists background jobs; `fg %1` foregrounds job 1; `bg` resumes stopped in background; `&` runs in background.

---

# What does `nohup cmd &` do?
Runs `cmd` immune to SIGHUP so it survives shell logout; output goes to `nohup.out`.

---

# Numeric chmod: what is `chmod 755 file`?
`rwxr-xr-x` — owner read/write/exec, group and others read/exec.

---

# Symbolic chmod: what does `chmod u+x,go-w file` do?
Adds execute for user; removes write for group and others.

---

# What does `chown user:group file` do?
Changes the file's owner to `user` and group to `group`. Needs root for most cases.

---

# What does `df -h` show?
Filesystem disk space usage in human-readable units, per mount point.

---

# What does `du -sh dir` show?
Total size of `dir` summarized (`-s`) in human-readable form (`-h`).

---

# What does `free -h` show?
Memory usage (total/used/free/buffers/cache) and swap in human-readable units.

---

# What does `mount` (no args) print?
All currently mounted filesystems and their options.

---

# What does `ln -s target link` do?
Creates a symbolic link named `link` pointing to `target`.

---

# How do you create and extract a gzipped tarball?
Create: `tar czf out.tgz dir/`. Extract: `tar xzf out.tgz`. Add `v` for verbose.

---

# What does `gzip file` do?
Compresses `file` to `file.gz`, removing the original. `gunzip` reverses it.

---

# `curl -O` vs `curl -L`?
`-O` saves to a file named after the URL. `-L` follows redirects. Often combined.

---

# What does `curl -X POST -d 'k=v' url` do?
Sends a POST request with `k=v` as form-encoded body.

---

# Q: What's the difference between `wget` and `curl` by default?
- [ ] `wget` only does HTTPS
- [x] `wget` saves to a file by default; `curl` writes to stdout
- [ ] `curl` cannot download files
- [ ] They are identical
> Use `curl -O` or `curl -o name` to save. `wget` follows redirects by default.

---

# What does `ssh user@host` do?
Opens an interactive shell on `host` as `user` over SSH. Append a command to run it remotely.

---

# What does `scp file user@host:/path` do?
Copies `file` to the remote path over SSH. `-r` for directories.

---

# What does `rsync -a src/ dst/` do?
Archive-mode sync: recursive, preserves perms/times/symlinks; only transfers diffs.

---

# `systemctl` start, stop, status — what do they do?
`start svc` runs it now; `stop svc` halts it; `status svc` shows state and recent logs.

---

# What does `journalctl -u nginx -f` do?
Follows (`-f`) the systemd journal for the `nginx` unit in real time.

---

# Cron syntax: what are the five fields?
`min hour day-of-month month day-of-week command` — e.g. `*/5 * * * * job`.

---

# What do `history`, `!!`, and `!42` do?
`history` lists past commands; `!!` reruns the last; `!42` reruns command 42.

---

# `which` vs `type`?
`which` shows the binary path on disk. `type` also identifies aliases, functions, and builtins.

---

# What is `$PATH`?
Colon-separated list of directories the shell searches for executables.

---

# What does `export FOO=bar` do?
Sets `FOO` and marks it for export so child processes inherit it.

---

# Q: Difference between `source script.sh` and `./script.sh`?
- [ ] They are identical
- [x] `source` runs it in the current shell; `./` runs it in a subshell
- [ ] `./` requires bash; `source` requires sh
- [ ] `source` cannot read variables
> Use `source` (or `.`) when the script must modify your environment (e.g. set vars).

---

# Redirects: `>`, `>>`, `2>`, `&>`?
`>` overwrite stdout, `>>` append stdout, `2>` redirect stderr, `&>` redirect both.

---

# What does `cmd < file` do?
Feeds `file` to `cmd` on stdin.

---

# What does `a | b` do?
Pipes `a`'s stdout into `b`'s stdin.

---

# What is command substitution?
`$(cmd)` — replaces with the stdout of `cmd`. Example: `echo "today is $(date)"`.

---

# What does `tee` do?
Reads stdin and writes to both stdout AND named files: `cmd | tee log.txt`.
