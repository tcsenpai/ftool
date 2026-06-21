# ftool — file primitives for a terminal-trapped agent

You run inside Tabby with only terminal tools (`exec_command`, `get_terminal_buffer`).
You have no `write_file`. `ftool` gives you one. Call it through `exec_command`.

**Two rules that make it reliable:**
1. **Pass all file content as base64** (`--b64`). It survives the shell intact —
   no heredoc, no quote escaping, no newline corruption. Encode once, send.
2. **Every command prints ONE JSON object** to stdout. Parse that, don't scrape text.

Read-content also comes back base64 (`content_b64`) so any bytes round-trip.

## Commands

```bash
# 🥇 write / overwrite   (--mkdirs to create parent dirs; off by default)
ftool write <path> --b64 <BASE64> [--mkdirs]
# -> {"ok":true,"path":"/abs","bytes":N,"created":true|false}

# 🥈 edit (search/replace)   refuses non-unique match unless --all
ftool edit <path> --old-b64 <B64> --new-b64 <B64> [--all]
# -> {"ok":true,"path":...,"replacements":N}
# -> {"ok":false,"error":"old string not unique (3 matches); pass --all","matches":3}

# 🥉 read   1-based lines; --end -1/omitted = EOF; content is base64
ftool read <path> [--start N] [--end N]
# -> {"ok":true,"start":1,"end":40,"total_lines":40,"content_b64":"..."}

# 4 grep   literal substring by default; --regex for patterns
ftool grep <pattern> <path> [--glob '*.go'] [--regex] [--ignore-case]
# -> {"ok":true,"matches":[{"file":...,"line":12,"text":...}],"count":1}
# (recurses dirs, skips binaries and .git/)

# 5 ls   --recursive [--depth N]; symlinks reported, not followed
ftool ls <path> [--recursive] [--depth N]
# -> {"ok":true,"entries":[{"name":"x","type":"file","size":10,"mode":"0644"}]}

# 6 diff   PREVIEW ONLY, never writes. on-disk vs proposed.
ftool diff <path> --b64 <NEW_B64>
# -> {"ok":true,"changed":true,"diff":"  a\n- b\n+ B\n  c\n"}

ftool version
```

## How to call it (you, the agent)

Build the base64 yourself, then issue one `exec_command`:

```bash
exec_command:  ftool write /tmp/note.txt --b64 SGVsbG8sIHdvcmxkIQo=
```

For multi-line / quote-heavy content, base64 is mandatory — that's the whole point.
On every result, read the terminal buffer and `json.parse` the single line.

## SSH guard (important)

`write` and `edit` **refuse to run inside an SSH session** (detected via
`$SSH_CONNECTION`/`$SSH_TTY`) and return:

```json
{"ok":false,"error":"refusing file op inside SSH session (pass --force-local to override)","ssh":true}
```

Reason: this binary writes the **local** filesystem. In an SSH tab you'd be
writing the wrong machine. Either run an `ftool` on the remote host, or — if you
truly mean the local cwd — pass `--force-local`. Read-only commands (`read`,
`grep`, `ls`, `diff`) always work.

## Errors

On failure: `{"ok":false,"error":"<message>", ...}` and a non-zero exit. Common:
`invalid base64`, `old string not found`, `parent dir does not exist (pass --mkdirs)`.

## Build / install

```bash
./build.sh                       # cross-compiles to dist/
cp dist/ftool /usr/local/bin/    # or the matching dist/ftool-<os>-<arch>
```
