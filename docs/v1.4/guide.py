"""Self-paced v1.4 preview. Only the disposable mock pane is restarted."""
import json
import os
from pathlib import Path
import shlex
import subprocess
import sys
import tempfile
import termios
import time
import tty

ROOT = Path(__file__).resolve().parents[2]
APP = ROOT / "dist/preview/bigtui"
CONFIG = """theme = "dark"
restore_session = true
vim = true
max_bytes_billed = 1000000000
[editor]
line_numbers = false
keyword_case = "lower"
[panels]
explorer = "show"
history = "show"
explorer_width = 24
history_width = 26
[keys]
format_sql = "f12"
"""
STEPS = [
    ("Your workspace", "bigtui --mock --file report.sql",
     "Find the faint lines beside Explorer and History. The editor has no line numbers.",
     "The temporary config sets the panel widths to 24 and 26. The SQL has been opened for editing.", []),
    ("Widen Explorer", "Drag the divider on the right of Explorer 10 columns to the right",
     "Explorer grows to 34 columns. Query Editor and Results narrow together. History stays put.",
     "Grab the divider anywhere along its height. The footer shows the width while dragging.", ["left"]),
    ("Widen History", "Drag the divider on the left of History 6 columns to the left",
     "History grows to 32 columns. Explorer keeps its width. The two middle panels stay aligned.",
     "Only the side panels have draggable dividers.", ["right"]),
    ("Resize with the keyboard", "Click the Explorer title  →  Alt+-  →  Alt+-  →  Tab",
     "Explorer shrinks by four columns. Focus returns to the editor.",
     "Alt+= widens the focused side panel. Tab and Shift+Tab move focus.", ["focus", "M--", "M--", "Tab"]),
    ("Find your shortcut", "Ctrl+P  →  type format",
     "Format SQL shows f12. This profile sets format_sql to f12 in [keys].",
     "F1 lists the same shortcuts. Conflicting assignments give an error at startup.", ["C-p", "format"]),
    ("Format with F12", "Esc  →  F12",
     "The query breaks into three lines. The keywords change to lowercase.",
     "The profile sets keyword_case to lower. The original report.sql stays unchanged.", ["Escape", "F12"]),
    ("Keep a draft", "Alt+P  →  Ctrl+N  →  type SELECT 42",
     "The first tab has a star. A second tab contains an unsaved query. Results is empty.",
     "The guide opted in to private session recovery. The default is off.", ["M-p", "C-n", "SELECT 42"]),
    ("Vim navigation", "Esc  →  h  →  x  →  i  →  7",
     "In NORMAL mode h moves left and x removes the 4. In INSERT mode typing 7 gives SELECT 72.",
     "This profile enables vim. The cursor is on the 2. Wait for the one-second draft checkpoint.",
     ["Escape", "h", "x", "i", "7"]),
    ("Recover after interruption", "Stop the scratch pane after its checkpoint  →  bigtui --mock --theme light",
     "Both tabs, the pin, SELECT 72, the cursor and the widths return in the light theme.",
     "Look for Restored 2 tabs and an empty Results panel. The CLI overrides the dark setting.", ["light"]),
    ("Terminal colors", "bigtui --mock --theme terminal",
     "Your terminal supplies the colors. The focus marker and block cursor remain visible.",
     "The same two drafts are open. Result rows and previous jobs are excluded from recovery.", ["terminal"]),
    ("Open without recovery", "bigtui --mock --no-config",
     "A fresh tab appears with default panels, line numbers and no Vim mode.",
     "The saved session is still there. Use N to open it again.", ["defaults"]),
    ("Return to your drafts", "bigtui --mock",
     "The dark profile returns with two tabs and the saved widths. SELECT 72 is still unsubmitted.",
     "Q returns to the live workspace. Try dragging either divider yourself there.", ["restore"]),
]


def tm(*args):
    return subprocess.check_output(["tmux", "-L", "bigtui-preview", *args], text=True).strip()


def paint(index, stage):
    title, keys, result, note, _ = STEPS[index]
    width = os.get_terminal_size().columns - 4
    lines = [
        ("1;38;5;215", f"BIGTUI  v1.4   |   {index+1:02} / {len(STEPS)}    {title}    ·    {stage}"),
        ("1;38;5;117", "Input     " + keys),
        ("1;37", "Look for  " + result),
        ("38;5;250", "          " + note),
        ("0", ""),
        ("1;38;5;151", "N  Next       R  Replay this step       B  Back       Q  Return to your workspace"),
    ]
    print("\033[?25l\033[H\033[2J", end="")
    for color, line in lines:
        print(f"\033[{color}m  {line[:width]}\033[0m\r")
    sys.stdout.flush()


def wait_for(check, description):
    for _ in range(100):
        if check():
            return
        time.sleep(.06)
    raise RuntimeError("Timed out waiting for " + description)


class Demo:
    def __init__(self):
        self.lower = os.environ["TMUX_PANE"]
        self.pane = tm("split-window", "-bdvP", "-F", "#{pane_id}", "-t", self.lower, "sleep 30")
        tm("resize-pane", "-t", self.lower, "-y", "7")

    def start(self, root):
        self.folder = Path(tempfile.mkdtemp(dir=root))
        settings = "Library/Application Support" if sys.platform == "darwin" else ".config"
        self.data = self.folder / settings / "bigtui"
        self.data.mkdir(parents=True, mode=0o700)
        (self.data / "config.toml").write_text(CONFIG)
        (self.folder / "report.sql").write_text("SELECT name FROM customers WHERE active")
        self.launch("--file report.sql", "report.sql")

    def launch(self, flags, expected):
        home = shlex.quote(str(self.folder))
        command = f"exec env HOME={home} XDG_CONFIG_HOME={home}/.config {shlex.quote(str(APP))} --mock {flags}"
        tm("respawn-pane", "-k", "-t", self.pane, "-c", str(self.folder), command)
        wait_for(lambda: expected in self.screen(), expected)

    def screen(self):
        return tm("capture-pane", "-pt", self.pane)

    def mouse(self, x, y, code):
        # One-based SGR mouse coordinates, including motion while pressed.
        data = f"\033[<{32 if code == 'move' else 0};{x};{y}{'m' if code == 'up' else 'M'}"
        tm("send-keys", "-t", self.pane, "-H", *(f"{b:02x}" for b in data.encode()))

    def send(self, key, fast):
        if key in ("left", "right"):
            width = int(tm("display-message", "-pt", self.pane, "#{pane_width}"))
            x, direction, steps = (27, 1, 10) if key == "left" else (width-28, -1, 6)
            self.mouse(x, 9, "down")
            for _ in range(steps):
                x += direction
                self.mouse(x, 9, "move")
                time.sleep(.025 if fast else .14)
            self.mouse(x, 9, "up")
        elif key == "focus":
            self.mouse(6, 3, "down")
            self.mouse(6, 3, "up")
        elif key in ("light", "terminal", "restore"):
            path = self.data / "session-mock.json"
            wait_for(lambda: path.exists() and json.loads(path.read_text())["Tabs"][-1]["SQL"] == "SELECT 72",
                     "the draft checkpoint")
            flags = "" if key == "restore" else "--theme " + key
            self.launch(flags, "Restored 2 tabs")
        elif key == "defaults":
            self.launch("--no-config", "Write SQL")
        elif key in ("format", "SELECT 42"):
            tm("send-keys", "-t", self.pane, "-l", key)
        else:
            tm("send-keys", "-t", self.pane, key)
        time.sleep(.12 if fast else .55)


def drive(root, check):
    original = termios.tcgetattr(0)
    demo = Demo()
    try:
        tty.setcbreak(0)
        index, reset = 0, True
        while True:
            if reset:
                paint(index, "Preparing offline example")
                demo.start(root)
                for step in STEPS[:index]:
                    for key in step[-1]:
                        demo.send(key, True)
            paint(index, "Watch the panel above")
            time.sleep(.1 if check else .65)
            for key in STEPS[index][-1]:
                demo.send(key, check)
            paint(index, "Paused")
            if check:
                screen = demo.screen()
                expected = ["report.sql", "report.sql", "report.sql", "QUERY EDITOR", "f12", "from customers",
                            "SELECT 42", "SELECT 72", "Restored 2 tabs", "SELECT 72", "Write SQL", "SELECT 72"]
                if expected[index] not in screen:
                    raise RuntimeError(f"Unexpected screen at step {index+1}\n{screen}")
                if index in (1, 2, 3, 8, 11):
                    left, right = {1:(34, 26), 2:(34, 32)}.get(index, (30, 32))
                    border = screen.splitlines()[3]
                    if not border.startswith("╭"+"─"*left+"╮") or not border.endswith("╭"+"─"*right+"╮"):
                        raise RuntimeError(f"Wrong panel sizes at step {index+1}\n{border}")
                if index == len(STEPS)-1:
                    return
                index, reset = index+1, False
                continue
            while True:
                k = os.read(0, 1).lower()
                if k in (b"q", b""):
                    tm("select-window", "-t", "bigtui:preview")
                    return
                if k == b"r":
                    reset = True
                    break
                if k == b"b" and index > 0:
                    index, reset = index-1, True
                    break
                if k in (b"n", b" ", b"\n") and index+1 < len(STEPS):
                    index, reset = index+1, False
                    break
    finally:
        termios.tcsetattr(0, termios.TCSADRAIN, original)
        print("\033[?25h", end="", flush=True)
        tm("kill-pane", "-t", demo.pane)


if __name__ == "__main__":
    os.chdir(ROOT)
    if "--drive" in sys.argv:
        with tempfile.TemporaryDirectory(prefix="bigtui-v14-") as root:
            drive(root, "--check" in sys.argv)
    else:
        subprocess.run(["bash", "scripts/preview.sh", "--detach"], check=True)
        wait_for(lambda: os.access(APP, os.X_OK), "preview build")
        name = "v14-guide"
        if name not in tm("list-windows", "-t", "bigtui", "-F", "#{window_name}").splitlines():
            tm("new-window", "-d", "-t", "bigtui", "-n", name, "-c", os.getcwd(),
               "exec python3 docs/v1.4/guide.py --drive")
        tm("select-window", "-t", "bigtui:" + name)
        if sys.stdin.isatty() and not os.environ.get("TMUX"):
            os.execlp("tmux", "tmux", "-L", "bigtui-preview", "attach-session", "-t", "bigtui")
