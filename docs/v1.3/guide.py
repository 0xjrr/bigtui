"""Self-paced v1.3 walkthrough. All SQL, exports and settings stay in a temporary directory."""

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

SQL = ("select c.name,o.amount from events.customers c join warehouse.orders o "
       "on c.customer_id=o.customer_id where c.")
STEPS = [
    ("Find a command", "Ctrl+P  →  type format",
     "A centered palette narrows to Format SQL. Its shortcut is on the right.",
     "The guide opened example.sql using --file. Opening it did not submit the SQL.",
     ["C-p", "=format"]),
    ("Format the open file", "Enter",
     "SELECT, FROM, JOIN and WHERE start separate lines. The cursor is at the end of WHERE c.",
     "This changes the text in the editor. The original file is untouched.",
     ["Enter"]),
    ("Undo and redo", "Ctrl+Z  →  Ctrl+Y",
     "Watch the query return to one line, then expand into four lines again.",
     "Undo and redo belong to this tab. R replays the change.",
     ["C-z", "C-y"]),
    ("Complete a join alias", "Type n after WHERE c.",
     "The suggestion name appears under c.n. The alias c refers to events.customers.",
     "The joined orders table uses o. Its amount column is outside the c. suggestions.",
     ["=n"]),
    ("Finish the condition", "Enter  →  type  IS NOT NULL  →  Esc",
     "The last line reads WHERE c.name IS NOT NULL.",
     "Enter accepts the highlighted completion. Esc closes any remaining suggestions.",
     ["Enter", "= IS NOT NULL", "Escape"]),
    ("Find a reference", "Ctrl+F  →  type customer_id  →  Enter",
     "The first customer_id in the JOIN condition is highlighted. F3 finds the next occurrence.",
     "Use Replace all from the palette to change every matching occurrence.",
     ["C-f", "=customer_id", "Enter"]),
    ("Save a separate file", "Alt+S  →  Ctrl+U  →  type report.sql  →  Enter",
     "The tab becomes report.sql. The status reports Saved report.sql.",
     "This is a scratch folder. Existing files require a separate overwrite confirmation.",
     ["M-s", "C-u", "=report.sql", "Enter"]),
    ("Pin this tab", "Alt+P  →  Ctrl+W",
     "A star marks report.sql. The close request leaves the pinned query open.",
     "Alt+P toggles the pin. Alt+T restores the most recently closed tab.",
     ["M-p", "C-w"]),
    ("Run the details fixture", "Ctrl+N  →  type details  →  Ctrl+R",
     "Three rows load out of seven. The note column shows NULL, empty text and a multiline value.",
     "This guide uses --mock --page-size 3. No BigQuery connection is involved.",
     ["C-n", "=details", "C-r"]),
    ("Inspect a nested cell", "Tab  →  Right three times  →  Alt+I",
     "CELL DETAILS shows the full profile, including the orders array and the long description.",
     "Arrow keys scroll a long value. Esc closes the inspector.",
     ["Tab", "Right", "Right", "Right", "M-i"]),
    ("Filter one page", "Esc  →  Ctrl+P  →  filter rows  →  Enter  →  Grace  →  Enter",
     "The grid now shows just Grace. Page view reports 1/3 rows and preserves row number 2.",
     "The filter applies only to the loaded page. The job still has seven rows.",
     ["Escape", "C-p", "=filter rows", "Enter", "=Grace", "Enter"]),
    ("Export all seven rows", "Ctrl+P  →  export json  →  Enter  →  all.json  →  Enter",
     "The status confirms the full export. The guide checks all seven rows in all.json.",
     "The filtered view stays open. The scratch files are removed when the guide closes.",
     ["C-p", "=export json", "Enter", "=all.json", "Enter"]),
    ("Search history across tabs", "Alt+H  →  type details",
     "The matching run shows its duration, seven rows, billing project, tab and SQL.",
     "This guide keeps history in memory. --history enables private disk history.",
     ["M-h", "=details"]),
    ("Select a resource", "Esc  →  Ctrl+N  →  Ctrl+S  →  customers  →  Enter",
     "Explorer selects the customers table in events. The path appears below the panels.",
     "The palette also offers Favorites, Recent resources and a wider project search.",
     ["Escape", "C-n", "C-s", "=customers", "Enter"]),
    ("Insert explicit columns", "Ctrl+P  →  insert explicit  →  Enter",
     "The new tab lists customer_id, name and segment followed by the qualified table path.",
     "The SQL is ready to edit. Q returns to the watched preview, where you can try the commands.",
     ["C-p", "=insert explicit", "Enter"]),
]
NAMES = {"C-p": "Ctrl+P", "C-z": "Ctrl+Z", "C-y": "Ctrl+Y", "C-u": "Ctrl+U",
         "M-s": "Alt+S", "C-f": "Ctrl+F", "M-p": "Alt+P", "C-w": "Ctrl+W",
         "C-n": "Ctrl+N", "C-r": "Ctrl+R", "M-i": "Alt+I", "M-h": "Alt+H",
         "C-s": "Ctrl+S", "Escape": "Esc"}


def tm(*args):
    return subprocess.check_output(["tmux", "-L", "bigtui-preview", *args], text=True).strip()


def paint(index, stage):
    title, keys, result, note, _ = STEPS[index]
    width = os.get_terminal_size().columns - 4
    lines = [
        ("1;38;5;215", f"BIGTUI  v1.3    |    {index+1:02} / {len(STEPS)}    {title}    ·    {stage}"),
        ("1;38;5;117", "Keys      " + keys),
        ("1;37", "Look for  " + result),
        ("38;5;250", "          " + note),
        ("0", ""),
        ("1;38;5;151", "N  Next       R  Replay this step       B  Back       Q  Return to your workspace"),
    ]
    print("\033[?25l\033[H\033[2J", end="")
    for color, line in lines:
        print(f"\033[{color}m  {line[:width]}\033[0m\r")
    sys.stdout.flush()


def start(lower, root):
    folder = Path(tempfile.mkdtemp(dir=root))
    (folder / "example.sql").write_text(SQL)
    app = shlex.quote(str(Path("dist/preview/bigtui").resolve()))
    command = f"exec env XDG_CONFIG_HOME={shlex.quote(str(folder))} {app} --mock --page-size 3 --file example.sql"
    pane = tm("split-window", "-bdvP", "-F", "#{pane_id}", "-t", lower, "-c", str(folder), command)
    tm("resize-pane", "-t", lower, "-y", "7")
    for _ in range(80):
        screen = tm("capture-pane", "-pt", pane)
        if "OFFLINE DEMO" in screen and "example.sql" in screen:
            return pane, folder
        time.sleep(.08)
    raise RuntimeError("The offline workspace did not start")


def send(pane, key):
    if key.startswith("="):
        # tmux treats a trailing semicolon as its own command separator.
        tm("send-keys", "-t", pane, "-H", *(f"{b:02x}" for b in key[1:].encode()))
    else:
        tm("send-keys", "-t", pane, key)


def drive(root):
    lower = os.environ["TMUX_PANE"]
    original = termios.tcgetattr(0)
    pane = None
    try:
        tty.setcbreak(0)
        index, reset = 0, True
        while True:
            if reset:
                paint(index, "Preparing offline example")
                if pane:
                    tm("kill-pane", "-t", pane)
                pane, folder = start(lower, root)
                for step in STEPS[:index]:
                    for key in step[-1]:
                        send(pane, key)
                        time.sleep(.22 if key in ("C-r", "F5", "F8", "F6") else .07)
            paint(index, "Watch the panel above")
            time.sleep(.6)
            for key in STEPS[index][-1]:
                label = "Type " + key[1:] if key.startswith("=") else NAMES.get(key, key)
                paint(index, "Now    " + label)
                time.sleep(.25)
                send(pane, key)
                time.sleep(.5)
            time.sleep(.25)
            if index == 11:
                rows = json.loads((folder / "all.json").read_text())
                if len(rows) != 7 or rows[0]["note"] is not None or rows[1]["note"] != "":
                    raise RuntimeError("The export check failed")
            paint(index, "Paused")
            while True:
                k = os.read(0, 1).lower()
                if k in (b"q", b""):
                    tm("select-window", "-t", "bigtui:preview")
                    return
                if k == b"r":
                    reset = True
                    break
                if k == b"b" and index > 0:
                    index, reset = index - 1, True
                    break
                if k in (b"n", b" ", b"\n") and index + 1 < len(STEPS):
                    index, reset = index + 1, False
                    break
    finally:
        termios.tcsetattr(0, termios.TCSADRAIN, original)
        print("\033[?25h", end="", flush=True)
        if pane:
            tm("kill-pane", "-t", pane)


if __name__ == "__main__":
    os.chdir(Path(__file__).resolve().parents[2])
    if "--drive" in sys.argv:
        with tempfile.TemporaryDirectory(prefix="bigtui-guide-") as root:
            drive(root)
    else:
        subprocess.run(["bash", "scripts/preview.sh", "--detach"], check=True)
        for _ in range(120):
            if os.access("dist/preview/bigtui", os.X_OK):
                break
            time.sleep(.5)
        else:
            sys.exit("Check dist/preview/build.log for build errors.")
        name = "v13-guide"
        target = "bigtui:" + name
        if name not in tm("list-windows", "-t", "bigtui", "-F", "#{window_name}").splitlines():
            tm("new-window", "-d", "-t", "bigtui", "-n", name, "-c", os.getcwd(),
               "exec python3 docs/v1.3/guide.py --drive")
        tm("select-window", "-t", target)
        if sys.stdin.isatty() and not os.environ.get("TMUX"):
            os.execlp("tmux", "tmux", "-L", "bigtui-preview", "attach-session", "-t", "bigtui")
