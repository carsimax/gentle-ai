# Claude permission modes (yolo / super-yolo / chuck-norris) and Claude settings TUI entry

Objective: port Gentle Shell's YOLO and Super Yolo permission modes to Claude Code, add a no-guard "chuck-norris" mode, and host both the permission mode and the orchestrator mode in one new TUI entry.
Branch: `feat/claude-permission-modes`. Delivery: ask-on-risk. Runner: `go test ./...` (focused: package tests).

## Specs

- **S1 — Three Claude permission modes.** User: "Podemos hacer el modo yolo y super yolo desde la tui?. ademas añador un tercero que sea un modo sin bloqueos y guards (seria el modo chuck norris)".
  - `super-yolo` = today's Claude overlay exactly (`defaultMode: bypassPermissions` + the gentle-ai deny list in `internal/components/permissions/inject.go`). It is the default; existing installs see no change. Decided with the user: "Si me parece bien".
  - `yolo` = super-yolo plus a Claude Code `PreToolUse` hook (matcher `Bash`) that runs a gentle-ai subcommand which returns `ask` for recognized destructive commands (recursive `rm`, `find -delete`, SQL `DROP`/`TRUNCATE`/unbounded `DELETE`, `git branch -D`, `git checkout -- …`, `git restore`, `git stash drop|clear`, `npm|pnpm|yarn publish`) and `deny` for `git reset --hard`, forced `git clean` (`-f`), and force push (`--force`, `-f`, `--force-with-lease`, `+ref` refspec) — mirroring gentle-shell docs/yolo-mode.md. Recognition is lexical over `&&`, `||`, `;`, `|` segments; text that is only an argument of `grep`/`echo`/`cat`-style data commands does not trigger. Ordinary commits, non-force pushes and PR creation pass. Anything else: no decision (exit 0, no output).
  - `chuck-norris` = `bypassPermissions` with no gentle-ai deny entries and no yolo hook. Only the entries gentle-ai owns (the exact overlay list) are removed; user-added deny/allow entries stay.
  - Switching back from chuck-norris to yolo/super-yolo re-adds the missing gentle-ai deny entries (union, no duplicates, user entries kept). Outside that transition the existing deny merge behavior is unchanged.
  - The yolo hook exists only in yolo mode; selecting another mode removes exactly that hook entry and keeps all other hooks.
- **S2 — Persistence and CLI.** Persist as `claude_permission_mode` in install state, omitted for super-yolo (mirrors `claude_orchestrator_mode`). `--permission-mode yolo|super-yolo|chuck-norris` on `install` and `sync`, invalid values rejected before writing files; sync without the flag keeps the saved mode. An explicit permission-mode choice applies the permissions component for that run even when the preset lacks it. Uninstall also removes the yolo hook entry.
- **S3 — New TUI entry.** User: "eso ponlo en un nueva entrada del tui, aprovecha y mete ahi el modo del orquestador que hicimos antes para que sea mas ubicable las funsioines que estamos havciendo nosotros".
  - New welcome menu entry "Claude Code settings" (after "Configure models") opens a screen with two rows: Permission mode (yolo / super-yolo / chuck-norris, each with a one-line description, current value seeded from state) and Orchestrator mode (organic / full-delegation, seeded from state). Confirm applies both through a Claude-only sync (`PendingSyncOverrides`); Esc returns without changes.
  - The orchestrator mode moves here: the `w` key on the Claude model picker and its label are removed; docs updated.
- **S4 — Docs and help.** Document the modes, the flag, the TUI entry and the limits: global setting (not per session), Claude's own catastrophic-`rm` safety net remains even in chuck-norris, chuck-norris exposes `.env`/SSH/cloud credentials to the agent, guard is lexical not a sandbox.

## Tasks

| ID | Specs | Route | Status | Commit |
|---|---|---|---|---|
| T1 | S1 (super-yolo, chuck-norris), S2, S4 (flag docs) | delegated (full-delegation mode) | done | 2e4347628 |
| T2 | S1 (yolo guard subcommand + hook install/remove), S2 (uninstall), S4 | delegated, continues T1 writer | done | see L6 |
| T3 | S3, S4 (TUI docs) | delegated, parallel with T2 (disjoint surfaces) | done | d9b616223 |

Risk: item 2 (security: permissions/guards) and item 3 (config format: new state field, TUI key `w` removed) → independent verifier at feature end.

## Log

- L1 (2026-12-09, user): "Podemos hacer el modo yolo y super yolo desde la tui?. ademas añador un tercero que sea un modo sin bloqueos y guards (seria el modo chuck norris)"
- L2 (2026-12-09, user): "Si me parece bien y eso ponlo en un nueva entrada del tui, aprovecha y mete ahi el modo del orquestador que hicimos antes para que sea mas ubicable las funsioines que estamos havciendo nosotros"
- L3: Explorer map: overlay merge `permissions/inject.go:191` (seeds deny only when absent; arrays replaced); hooks writer `agenthooks/claude.go:13`; orchestrator-mode plumbing `model/types.go:232`, `state/state.go:171,345,365`, `cli/install.go`, `cli/sync.go`, `cli/validate.go:101`, `cli/run.go:5266`, `app/app.go:924,977`; TUI welcome `screens/welcome.go:31`, `tui/model.go:~2140,1697,1708`; uninstall `uninstall/service.go:1235`; legacy PreToolUse retire `legacyassets/claude_hook.go:32` (new hook must not match it).
- L4: T1 done (2e4347628). Focused model/state/permissions/cli tests green; full ./internal/cli passed except one self-inflicted test, fixed and rerun focused. Gap carried to T2: explicit --permission-mode forced permissions for all agents; restrict to Claude.
- L5: T3 done (d9b616223). Verified on an isolated `git archive HEAD` copy: go build ./... ok, go test ./internal/tui/... ok (the live tree failed only from T2's in-progress sync.go). Surface extended to 3 index-only test files (custom_agents, shell_install, shell_original_ui).
- L6: T2 done. Guard `gentle-ai claude-guard pre-tool-use` (internal/components/claudeguard), PreToolUse hook only in yolo, uninstall removes it, explicit --permission-mode now forces permissions for Claude only (Selection.PermissionClaudeOnly, not persisted). Full ./internal/cli run: one refusal-wording failure, fixed and rerun focused. Parent probe: force push → deny.
- L7: Independent verifier: S1-S4 pass, no blockers. Advisories closed in one correction batch: backticks, find -exec/-execdir, timeout/doas wrappers, piped/heredoc shell scripts, npm/pnpm/yarn option values; heredoc bodies no longer classified. Verifier probe table added as TestVerifierProbes. Known residual: bare `sh`/`bash` asks; backticks inside double quotes not split; hook needs gentle-ai on PATH; mode survives uninstall; workspace scope skips permissions (reported).
- L8: Native review (lineage review-542a89aa08584a09, lenses risk+reliability, consent granted by user). Reliability: completed. Risk: CRITICAL R1-tui-apply-forces-bypass — TUI Apply always sent ClaudePermissionMode (super-yolo when unset), so an orchestrator-only change on an install without the permissions component wrote bypassPermissions. Correction plan 150 lines; fix delegated to T3 writer: send the permission override only when changed, seed 'not managed' when the component is absent.
- L9: Correction committed 95b35a4f5 (122 lines). Targeted validation approved; acknowledged, authority burned (lineage review-542a89aa08584a09). Advisory follow-ups (non-blocking): R1-guard-fail-open (hook needs gentle-ai on Claude's PATH; fails open, undocumented); R3-herestring-swallows-following-lines (`<<<` read as heredoc, later lines unclassified); R1-hook-input-truncation (>1 MiB payload → no decision). Push/PR: user decision.
- L10 (2026-12-09, user): "si corrije primero". Advisory fixes: guard hook records absolute gentle-ai path (LookPath, then os.Executable), add/remove/uninstall match any path by `claude-guard pre-tool-use` suffix; `<<<` treated as here-string; truncated hook payload → ask. Docs: re-run sync after moving the binary.
- L11: f0fd828d9 reviewed (lineage review-bc0930527b19cd83, risk+reliability, consent granted): approved and acknowledged. New advisories: hook path quoted only for spaces (other shell metacharacters break the hook → silent fail-open); IsClaudeGuardCommand suffix match does not check the executable basename is gentle-ai, so a user's hook ending in `claude-guard pre-tool-use` would be removed.
- L12 (2026-12-09, user): "ok" (fix the two advisories). fe0020f81: POSIX single-quoting of the hook path; guard hook matched only when the executable basename is gentle-ai(.exe); os.Executable fallback only when named gentle-ai. Assess: medium, under_budget → no review (boundary pending at 6cd1cec37).
