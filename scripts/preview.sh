#!/usr/bin/env bash
# Keep the preview in its own tmux server, separate from everyday sessions.
set -euo pipefail
cd "$(dirname "$0")/.."
preview_tmux() { tmux -L bigtui-preview "$@"; }

if [[ ${1:-} == --watch ]]; then
    pane=$2
    mkdir -p dist/preview
    last=""
    while preview_tmux list-panes -a -F '#{pane_id}' | grep -Fxq "$pane"; do
        branch=$(git branch --show-current)
        # Include untracked source files and ignore generated binaries and docs.
        signature=$(find cmd internal \( -name '*.go' -o -name 'world.bin' \) ! -name '*_test.go' -exec cksum {} + | LC_ALL=C sort | cksum)
        signature="$branch $signature $(cksum go.mod go.sum)"
        if [[ "$signature" != "$last" ]]; then
            last=$signature
            preview_tmux set-option -t bigtui status-right ' Building… '
            if [[ ! -f internal/bigquery/offline.go ]]; then
                preview_tmux set-option -t bigtui status-right ' Paused · checkout lacks offline demo '
            elif go build -o dist/preview/bigtui ./cmd/bigtui >dist/preview/build.log 2>&1; then
                preview_tmux respawn-pane -k -t "$pane" -c "$PWD" 'exec ./dist/preview/bigtui --mock'
                preview_tmux set-option -t bigtui status-right " $branch · rebuilt $(date +%T) "
            else
                cat dist/preview/build.log
                preview_tmux set-option -t bigtui status-right ' Build failed · dist/preview/build.log '
            fi
        fi
        sleep 1
    done
    exit 0
fi

if ! preview_tmux has-session -t bigtui 2>/dev/null; then
    pane=$(preview_tmux -f /dev/null new-session -d -P -F '#{pane_id}' -s bigtui -n preview -x 160 -y 45 -c "$PWD" 'echo "Building offline preview…"; sleep infinity')
    preview_tmux set-environment -t bigtui COLORTERM truecolor
    preview_tmux set-option -t bigtui prefix 'C-]'
    preview_tmux set-option -t bigtui status-style 'bg=#20262b,fg=#f4b860'
    preview_tmux set-option -t bigtui status-left ' OFFLINE '
    preview_tmux set-option -t bigtui status-right-length 80
    preview_tmux new-window -d -t bigtui -n build -c "$PWD" "bash scripts/preview.sh --watch $pane"
    preview_tmux split-window -d -v -l 9 -t "$pane" -c "$PWD" "bash scripts/test-panel.sh"
fi
if [[ ${1:-} != --detach ]]; then
    exec tmux -L bigtui-preview attach-session -t bigtui
fi
