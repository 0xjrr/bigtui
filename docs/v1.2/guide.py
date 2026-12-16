"""Self-paced v1.2 walkthrough in a disposable pane of scripts/preview.sh."""

import os
from pathlib import Path
import subprocess
import sys
import termios
import time
import tty

APP = "exec ./dist/preview/bigtui --mock --page-size 5"
STEPS = [
    ("Estimate before running", "Type SELECT 1;",
     "At the bottom, Script estimate shows 18.2 MB. RESULTS is still empty.",
     "The top right shows the billing project and Max. All data in this guide is simulated.",
     ["=SELECT 1;"]),
    ("Run the whole editor", "Ctrl+R",
     "RESULTS shows one value, 1. The bottom line above the status starts with script.",
     "Read across for duration, bytes processed, cache hit and the demo job ID.",
     ["C-r"]),
    ("Run just the second statement", "Enter  →  type pages;  →  F5",
     "Both lines stay in the editor. The summary now says statement. RESULTS shows 1–5 of 1025.",
     "pages is a demo command. This preview uses --page-size 5 to make paging easy to see.",
     ["Enter", "=pages;", "F5"]),
    ("Fetch another page", "Tab  →  Page Down",
     "RESULTS gains the focus marker and shows 6–10 of 1025. Row numbers continue from 6.",
     "The first page was replaced. The job ID stays the same because the query did not run again.",
     ["Tab", "NPage"]),
    ("Go back a page", "Page Up",
     "The range returns to 1–5 of 1025. The first customer is Ada Lovelace.",
     "Use the arrow keys to navigate within a page when using the app yourself.",
     ["PPage"]),
    ("Run a selection", "Shift+Tab  →  Up  →  End  →  Shift+Home  →  F8",
     "Line 1 is highlighted. The summary says selection and RESULTS shows just 1.",
     "F8 uses the highlighted SQL. F5 uses the statement at the cursor. Ctrl+R runs both lines.",
     ["BTab", "Up", "End", "S-Home", "F8"]),
    ("Set a billing limit", "F7  →  type 1000000000  →  Enter",
     "Max changes to 1.0 GB in the top right. This limit applies to every tab in this session.",
     "F7 accepts a number in bytes. Zero restores the project default.",
     ["F7", "=1000000000", "Enter"]),
    ("Exceed that limit", "Ctrl+N  →  type large  →  Ctrl+R",
     "The bottom message says the 5.0 TB estimate exceeds the 1.0 GB limit. There are no rows.",
     "large simulates an expensive query. Check the cap in the header of this new tab.",
     ["C-n", "=large", "C-r"]),
    ("Locate an error in selected SQL", "Ctrl+N  →  type SELECT 1;  →  Enter  →  type error  →  Shift+Home  →  F8",
     "The cursor points to error on line 2. The status reports line 2, column 1.",
     "The fixture reports [1:1] within the selection. The editor translates it to the full script.",
     ["C-n", "=SELECT 1;", "Enter", "=error", "S-Home", "F8"]),
    ("Cancel a slow job", "Ctrl+N  →  type slow  →  Ctrl+R twice  →  watch the timer  →  F6",
     "Watch the same job ID count up. A second Ctrl+R is blocked. F6 ends with Query cancelled.",
     "Replay with R to watch it again. The guide sends F6 after a few seconds.",
     ["C-n", "=slow", "C-r", "C-r", "F6"]),
    ("Pause before a write", "Ctrl+N  →  type DROP TABLE demo;  →  Ctrl+R",
     "The centered dialog shows Run and Cancel. The arrow marks Cancel as the default.",
     "Tab or the arrow keys change the choice. The next step presses Enter without moving.",
     ["C-n", "=DROP TABLE demo;", "C-r"]),
    ("Cancel by default", "Enter",
     "The status says Query not submitted. The SQL stays in the editor and the history is empty.",
     "Q returns to your live preview. B and R let you revisit any step.",
     ["Enter"]),
]
NAMES = {"C-r": "Ctrl+R", "BTab": "Shift+Tab", "NPage": "Page Down",
         "PPage": "Page Up", "C-n": "Ctrl+N", "S-Home": "Shift+Home", "Escape": "Esc"}


def tm(*args):
    return subprocess.check_output(["tmux", "-L", "bigtui-preview", *args], text=True).strip()


def paint(index, stage):
    title, keys, result, note, _ = STEPS[index]
    width = os.get_terminal_size().columns - 4
    lines = [
        ("1;38;5;215", f"BIGTUI  v1.2    |    {index+1:02} / {len(STEPS)}    {title}    ·    {stage}"),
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


def start(lower):
    # Only ever replace the pane created here. The watched preview stays open.
    pane = tm("split-window", "-bdvP", "-F", "#{pane_id}", "-t", lower, "-c", os.getcwd(), APP)
    tm("resize-pane", "-t", lower, "-y", "7")
    for _ in range(60):
        screen = tm("capture-pane", "-pt", pane)
        if "OFFLINE DEMO" in screen and "Write SQL" in screen:
            return pane
        time.sleep(.08)
    raise RuntimeError("The offline workspace did not start")


def send(pane, key):
    if key.startswith("="):
        # tmux treats a trailing semicolon as its own command separator.
        tm("send-keys", "-t", pane, "-H", *(f"{b:02x}" for b in key[1:].encode()))
    else:
        tm("send-keys", "-t", pane, key)


def drive():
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
                pane = start(lower)
                for step in STEPS[:index]:
                    for key in step[-1]:
                        send(pane, key)
                        time.sleep(.22 if key in ("C-r", "F5", "F8", "F6") else .07)
            paint(index, "Watch the panel above")
            time.sleep(.6)
            for key in STEPS[index][-1]:
                if key == "F6":
                    time.sleep(2.5)
                label = "Type " + key[1:] if key.startswith("=") else NAMES.get(key, key)
                paint(index, "Now    " + label)
                time.sleep(.25)
                send(pane, key)
                time.sleep(.5)
            time.sleep(.25)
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
    if sys.argv[1:] == ["--drive"]:
        drive()
    else:
        subprocess.run(["bash", "scripts/preview.sh", "--detach"], check=True)
        for _ in range(120):
            if os.access("dist/preview/bigtui", os.X_OK):
                break
            time.sleep(.5)
        else:
            sys.exit("Check dist/preview/build.log for build errors.")
        target = "bigtui:v12-guide"
        if "v12-guide" not in tm("list-windows", "-t", "bigtui", "-F", "#{window_name}").splitlines():
            tm("new-window", "-d", "-t", "bigtui", "-n", "v12-guide", "-c", os.getcwd(),
               "exec python3 docs/v1.2/guide.py --drive")
        tm("select-window", "-t", target)
        if sys.stdin.isatty() and not os.environ.get("TMUX"):
            os.execlp("tmux", "tmux", "-L", "bigtui-preview", "attach-session", "-t", "bigtui")
