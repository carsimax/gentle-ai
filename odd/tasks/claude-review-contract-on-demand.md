# Claude Code: load the review execution contract on demand

Objective: cut the always-injected Claude Code orchestrator (~/.claude/CLAUDE.md, 92 KB) by moving the 18.4 KB review execution contract out of the prompt into an installed file that the orchestrator reads only when a review lifecycle runs.
Branch: `feat/claude-review-contract-on-demand` (base `main` 7565bda0f). Delivery: ask-on-risk; forecast ~250 authored lines. Runner: `go test ./internal/components/agentguidance/... ./internal/components/reviewassets/... ./internal/components/uninstall/... ./internal/cli/...`, `go run ./internal/gofmtcheck`, `go build ./...`, `go test ./...` at close.

## Specs

- **S1** (user, verbatim L1/L2): "mejorar la parte del contexto que se inyecta" / "Vamos con el primero" (first lever: "Pasar el lifecycle de review a una skill y dejar en `CLAUDE.md` solo el disparador"). For Claude Code only, the rendered orchestrator keeps the `#### Review Execution Contract` heading but its body becomes a short pointer: the "Native Compact Review Orchestration" title, the entry rule (when to run `gentle-ai review assess` and enter the lifecycle), and one instruction to read the full contract file from the runtime's installed skills directory before running any review lifecycle command. The full contract text stays exactly what `reviewassets.ReviewExecutionContractFor(claude-code)` returns today.
- **S2** The full Claude contract (`ReviewExecutionContractFor(claude-code)` bytes) is installed as a file under the Claude skills directory (proposed `~/.claude/skills/_shared/review-execution-contract.md`), written by install and refreshed by `gentle-ai sync`, tracked by the same ownership mechanism as the other managed Claude review assets, and removed on uninstall. A stale install reports `managed_assets_outdated` as today.
- **S3** Every other runtime (Codex, OpenCode, Kilo, generic, Pi) renders byte-identical to the base commit; `contractBytes`/`contractSHA256` baselines for them are unchanged. Only the Claude baseline rows change.
- **S4** Tests: RED first. The Claude render no longer contains the full contract but contains the pointer and the entry rule; the installed file equals `ReviewExecutionContractFor(claude-code)`; sync refreshes it; uninstall removes it; other runtimes unchanged. Scratch HOME via `t.TempDir()`/`t.Setenv`.
- **S5** Measure: installed CLAUDE.md byte size before vs after.

Risk: item 3 (mirrored prompt/contract consumed by the Claude orchestrator and review lifecycle) → independent verifier at feature end; native review on the high-risk commit (RDD on).

## Tasks

| ID | Specs | Route | Status | Commit |
|----|-------|-------|--------|--------|
| T1 | S1-S5 | delegated (full-delegation mode) | done | f0d5a7d2d, 4ef97387d |

## Log

- **L1** 2026-12-10 user: "descartemos esto que lo que quiero es mejorar la parte del contexto que se inyecta, investiga a fondo como claude llena su ventana de contexto con con cada claude.md,skill,rules etc, adems investiga sobre el punto de lo vigente en claude code que no puede servir (funciones) y lo que es capaz sus modelos actuales (sonnet 5.5,haiku 5.5,opus 5.5)"
- **L2** 2026-12-10 user: "Vamos con el primero"
- **L3** Research: CLAUDE.md 92,615 bytes / 609 lines, loaded every request and inherited by every subagent (none sets `omitClaudeMd`). Correction: the review contract is 18,426 bytes (baseline `contractBytes`), not ~30 KB.
- **L4** Map: render branch `internal/components/agentguidance/orchestrator.go:233-241` (`replaceSectionBody` with `reviewExecutionHeading`), module path `orchestrator_modules.go`; contract source `internal/components/reviewassets/contract.go:37-62`; `_shared` injector `internal/components/skills/support.go:53-72,186` does plain runtime-ID substitution only, so the Claude-specific contract (transport swap + concurrent group) needs its own writer. Tests pinning the section: `rdd_gating_test.go:87-128`, `orchestrator_test.go:270-284`, `orchestrator_install_test.go:203-232`, baseline/budget `orchestrator_module_baseline_test.go`, `orchestrator_module_budget_test.go`, `uninstall/claude_module_uninstall_test.go`.
- **L5** T1 (f0d5a7d2d): Claude pointer + `reviewassets.InstallReviewExecutionContract` writing `<skills>/_shared/review-execution-contract.md` (install, sync snapshot/refresh, skills uninstall). `RenderOrchestrator(claude-code)` 50,250 → 33,458 bytes (-16,792); baseline monolith 82,164 → 65,372. RED/GREEN observed by worker. Checks: targeted packages ok; gofmtcheck ok; build ok; `go test -timeout 40m ./...` 88 ok, failures pre-existing on base (`reviewassets TestOwnershipReuseRejectsLedgerWithoutMutation/hash_number`, `internal/update TestReleaseSecurityScriptsAreSyntacticallyValidAndFailClosed`, `TestCanonicalReleasePublicKeysControlRealLinkerBuild`). Decision: overwrite semantics (no ownership-ledger entry), same as other `_shared` references; ledger extension would break downgrade. Known gap: workspace-scope install path not removed by uninstall (home only), same as native agents.
- **L6** Independent verifier: S1-S4 PASS, S5 partial (installed-size figure from Linux-gated baseline; render drop 50,250 → 33,458 observed). Differential probe vs base: only claude-code rows differ across 18 agents. Regression probes added as tests in 4ef97387d (non-entry headings absent; `_shared` blocked by a file; sync recreates deleted file). Hash-pin probe for other runtimes declined: duplicates the Linux baseline.
