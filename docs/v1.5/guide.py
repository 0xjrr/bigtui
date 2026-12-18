"""Step through a temporary, offline page of geometry and numeric results."""
import os
from pathlib import Path
import shlex
import subprocess
import sys
import termios
import time
import tty

ROOT = Path(__file__).resolve().parents[2]
APP = ROOT / "dist/preview/bigtui"
STEPS = [
    ("Map the page", "bigtui --mock --no-config  →  type atlas  →  Ctrl+R  →  Alt+A",
     "All seven districts appear together. The diamond marks Northbank. Its empty middle is a hole.",
     "The left panel assigns boundary to Geometry and district to Label. No map service is used.",
     ["atlas", "C-r", "M-a"], "All shapes"),
    ("Polygon", "F", "Only Northbank remains. The dotted fill stops at the inner ring.",
     "F fits the selected row. Use + or - to zoom around its first vertex and 0 to reset.", ["f"], "1 polygon hole"),
    ("MultiPolygon", "Down", "Islands contains two separate polygons. Both belong to row 2.",
     "There is no line connecting the two islands.", ["Down"], "MultiPolygon"),
    ("LineString", "Down", "Canal is a single open path through seven vertices.",
     "The shape type appears below the selected district.", ["Down"], "LineString"),
    ("Point", "Down", "Harbour is one diamond. Its longitude and latitude appear on the left.",
     "Use Up or Down to browse rows. The wheel zooms over the map and browses rows over the sidebar.", ["Down"], "Harbour"),
    ("MultiPoint", "Down", "Westport consists of four point markers.",
     "The markers share one row in the results.", ["Down"], "MultiPoint"),
    ("MultiLineString", "Down", "Junction has two line paths meeting at a junction.",
     "The separate paths retain their original endpoints.", ["Down"], "MultiLineString"),
    ("GeometryCollection", "Down", "Eastside includes a point, a line and a polygon.",
     "The three components stay together in one record.", ["Down"], "GeometryCollection"),
    ("Change the geometry column", "0  →  Right", "All seven rows return as points. Geometry now reads hub.",
     "Left and Right cycle the selected field. You can also click it to choose a column.", ["0", "Right"], "hub  ·  district"),
    ("Compare revenue", "2", "A horizontal bar shows revenue for each district.",
     "The charts use the same seven rows. The selected district stays highlighted.", ["2"], "revenue by district"),
    ("Choose another measure", "Tab  →  Enter  →  Up", "The Value column list opens and orders is highlighted.",
     "Enter applies the choice. Esc cancels it.", ["Tab", "Enter", "Up"], "CHOOSE COLUMN"),
    ("Apply the column", "Enter", "The bars now compare orders. Junction has the largest value.",
     "Use the same controls on Category to choose different labels.", ["Enter"], "orders by district"),
    ("Line chart", "3", "The line connects revenues in the current page order.",
     "Each chart has its own field assignments. Sort the results first to change the order.", ["3"], "Page order"),
    ("Scatter chart", "4", "Orders are on X and revenue is on Y. A diamond marks the selected row.",
     "Tab moves between X and Y. Both accept numeric fields.", ["4"], "X · number"),
    ("Back to the grid", "Esc", "The atlas result page and original SQL are still in place.",
     "Press Q for the watched workspace. Run atlas and press Alt+A to try your own column choices.", ["Escape"], "7 rows"),
]


BASEMAP = "--basemap" in sys.argv
if BASEMAP:
    STEPS = [
        ("World", "bigtui --mock --no-config  →  world  →  Ctrl+R  →  Alt+A  →  W",
         "Seven cities sit on the world map. The diamond marks London.",
         "The executable includes all map layers. This example runs offline.",
         ["world", "C-r", "M-a", "w"], "Local · World"),
        ("Countries", "+ until Countries", "Country borders and more detailed coastlines surround Europe.",
         "Zoom follows London, the selected row.", ["zoom"], "Local · Countries"),
        ("Regions", "+ until Regions", "Regional boundaries and rivers appear.",
         "More city labels become available as space opens up.", ["zoom"], "Local · Regions"),
        ("Highways", "+ until Highways", "Major routes appear across southern England.",
         "The legend in the sidebar uses the map colors.", ["zoom"], "Local · Highways"),
        ("Districts", "+ until Districts", "Finer administrative boundaries surround London.",
         "These are simplified boundaries. Coverage varies by country.", ["zoom"], "Local · Districts"),
        ("Roads", "+ until Roads", "More roads join the highways around London.",
         "The map includes selected roads. Small residential streets may be missing.", ["zoom"], "Local · Roads"),
        ("Pan", "Shift+Right", "London moves left as the view shifts east.",
         "You can also drag the map or use the wheel over it to zoom.", ["S-Right"], "Local · Roads"),
        ("Hide the basemap", "B in the app", "The map lines disappear. The result point stays in place.",
         "B toggles the local layers in the app. In this guide, use N to continue.", ["b"], "Basemap off"),
        ("Fit the page", "B  →  0", "The basemap returns and all seven result points fit again.",
         "Press Q for the watched workspace. Run world with Ctrl+R, then Alt+A to explore.", ["b", "0"], "All shapes"),
    ]


def tm(*args):
    return subprocess.check_output(["tmux", "-L", "bigtui-preview", *args], text=True).strip()


def paint(index, stage):
    title, keys, result, note, _, _ = STEPS[index]
    width = os.get_terminal_size().columns - 3
    lines = [
        ("1;38;5;215", f"BIGTUI  v1.5   |   {index+1:02} / {len(STEPS)}    {title}    ·    {stage}"),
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


def wait_for(pane, expected):
    for _ in range(80):
        screen = tm("capture-pane", "-pt", pane)
        if expected in screen:
            return
        time.sleep(.06)
    raise RuntimeError(f"Expected {expected!r} in the preview\n{screen}")


def run_step(pane, index, fast):
    for key in STEPS[index][4]:
        if key == "zoom":
            # The geographic extent of a zoom step depends on the terminal aspect ratio.
            for _ in range(12):
                if STEPS[index][5] in tm("capture-pane", "-pt", pane):
                    break
                tm("send-keys", "-t", pane, "+")
                time.sleep(.2 if fast else .65)
            continue
        tm("send-keys", "-t", pane, key)
        if key == "C-r":
            wait_for(pane, "Returned 7 rows")
        time.sleep(.09 if fast else .65)
    wait_for(pane, STEPS[index][5])


def drive(check):
    original = termios.tcgetattr(0)
    lower = os.environ["TMUX_PANE"]
    command = f"exec {shlex.quote(str(APP))} --mock --no-config"
    pane = tm("split-window", "-bdvP", "-F", "#{pane_id}", "-t", lower, command)
    try:
        tm("resize-pane", "-t", lower, "-y", "7")
        tty.setcbreak(0)
        index, reset = 0, False
        wait_for(pane, "OFFLINE DEMO")
        while True:
            if reset:
                paint(index, "Rebuilding example")
                tm("respawn-pane", "-k", "-t", pane, command)
                wait_for(pane, "Write SQL")
                for i in range(index):
                    run_step(pane, i, True)
            paint(index, "Watch the panel above")
            run_step(pane, index, check)
            paint(index, "Paused")
            if check:
                if index + 1 == len(STEPS):
                    return
                index += 1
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
        tm("kill-pane", "-t", pane)


if __name__ == "__main__":
    os.chdir(ROOT)
    if "--drive" in sys.argv:
        drive("--check" in sys.argv)
    else:
        subprocess.run(["bash", "scripts/preview.sh", "--detach"], check=True)
        for _ in range(120):
            if os.access(APP, os.X_OK):
                break
            time.sleep(.5)
        else:
            sys.exit("Check dist/preview/build.log for build errors.")
        name = "v15-map" if BASEMAP else "v15-guide"
        if name not in tm("list-windows", "-t", "bigtui", "-F", "#{window_name}").splitlines():
            tm("new-window", "-d", "-t", "bigtui", "-n", name, "-c", os.getcwd(),
               "exec python3 docs/v1.5/guide.py --drive" + (" --basemap" if BASEMAP else ""))
        tm("select-window", "-t", "bigtui:" + name)
        if sys.stdin.isatty() and not os.environ.get("TMUX"):
            os.execlp("tmux", "tmux", "-L", "bigtui-preview", "attach-session", "-t", "bigtui")
