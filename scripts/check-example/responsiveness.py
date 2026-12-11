"""Compare warm focused and project checks of the same To-do checkout."""

import argparse
import json
import platform
from pathlib import Path
from statistics import median
from subprocess import check_output
from time import perf_counter

ROOT = Path(__file__).resolve().parents[2]
PROJECT = ROOT / "examples/todo"
TARGET = "specs/requirements/search.requirement.spec.md"


def sample(binary, focused):
    command = [binary, "check", "--json"]
    if focused:
        command.append(TARGET)
    start = perf_counter()
    output = check_output(command, cwd=PROJECT)
    elapsed = perf_counter() - start
    report = json.loads(output)
    expected = "out-of-scope" if focused else "checked"
    if not report["complete"] or report["generated_spec"] != expected:
        raise ValueError("unexpected inspection scope")
    return elapsed * 1000


def measure(binary):
    """Measure the end-to-end median for each command, alternating run order."""
    print(platform.system(), platform.machine(), check_output([binary, "--version"], text=True).strip())
    times = {True: [], False: []}
    for focused in times:
        sample(binary, focused)
    for pair in range(10):
        for focused in ((True, False) if pair % 2 == 0 else (False, True)):
            times[focused].append(sample(binary, focused))
    for focused, values in times.items():
        print("focused" if focused else "project", "ms", *(round(x, 1) for x in values))
        print("median ms", round(median(values), 1))
    if median(times[True]) >= median(times[False]):
        raise SystemExit("Focused feedback was no faster than a whole-project check.")


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("binary", type=Path, default=ROOT / "dist/dotspec", nargs="?")
    measure(parser.parse_args().binary.resolve())
