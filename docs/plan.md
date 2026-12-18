# bigtui release plan

Work through the releases in order, one local branch at a time. Start from the v1.0.0 workspace. Track implementation, test evidence and remaining issues in each version's directory.

| Version | Branch | Goal | State |
| --- | --- | --- | --- |
| [v1.0.1](v1.0.1/plan.md) | `release/v1.0.1` | Stable queries, bounded views and offline preview | Verified locally |
| [v1.1](v1.1/plan.md) | `release/v1.1` | Responsive workspace and clearer SQL editing | Verified locally |
| [v1.2](v1.2/plan.md) | `release/v1.2` | Query control, cost estimates and paged results | Verified locally |
| [v1.3](v1.3/plan.md) | `release/v1.3` | Faster editing, data inspection, export and history | Verified locally |
| [v1.4](v1.4/plan.md) | `release/v1.4` | Preferences, panel resizing, keybindings and session recovery | Verified locally |
| [v1.5](v1.5/plan.md) | `release/v1.5` | Full-screen maps and customizable charts | Verified locally |

## Release workflow

1. Check `git status --short --branch`. Continue the current release until its checklist and preview checks pass. Create only the next branch, based on the completed release commit or its merged equivalent on main.
2. Keep the offline preview open during development. Verify each visible change before checking it off. Record unresolved issues and any test coverage gaps in the version plan.
3. Add regression tests, run `go test ./...` and `go vet ./...`, and check `git diff --check`. Run race tests for changes to background work. Verify the offline app at 80×24, 100×30, 120×40, 140×40 and 160×50.
4. Update the README and changelog for user-facing changes. Commit scoped changes on the release branch. Review the diff and preview before starting the next version. Branches are local development checkpoints. Publishing, pushing and tagging are separate actions.

## Live preview

Run `bash scripts/preview.sh` from the repository root in a terminal with Go, Bash, Git and tmux. This starts or reattaches to a dedicated tmux server. Use `bash scripts/preview.sh --detach` for a headless start.

- The preview uses `--mock`. No Google credentials, cloud queries or demo seeding are needed. Try `SELECT * FROM customers`, `SELECT 1` and `error` with Ctrl+R to see sample results, a narrower result and a simulated failure.
- The watcher checks Go sources, go.mod, go.sum and the current branch once per second. A successful build restarts the app in the same pane. **Unsaved preview tabs, history and edits reset on restart.** Use disposable SQL.
- A failed build leaves the last working preview open. Read `dist/preview/build.log` and save a fix to retry. Check the branch and build time in the tmux status bar.
- Detach with Ctrl+] then D in tmux, or close the terminal window. Reattach with `tmux -L bigtui-preview attach -t bigtui`. Stop only this preview with `tmux -L bigtui-preview kill-session -t bigtui`.
