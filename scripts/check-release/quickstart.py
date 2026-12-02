"""Exercise the published quickstart with the binary supplied by its installer."""
import argparse
from pathlib import Path
import re
import shlex
import subprocess
from tempfile import TemporaryDirectory


ROOT = Path(__file__).resolve().parents[2]
PAGE = ROOT / "mintlify/get-started/first-requirement.mdx"


def run_commands(binary, section, work):
    outputs = []
    for block in re.findall(r"^```sh[^\n]*\n(.*?)^```$", section, re.M | re.S):
        for line in block.strip().splitlines():
            words = shlex.split(line)
            if not words or words[0] != "dotspec":
                raise ValueError(f"Expected a dotspec command in the quickstart, found {line!r}")
            result = subprocess.run([binary, *words[1:]], cwd=work, check=True,
                                    text=True, stdout=subprocess.PIPE)
            outputs.append(result.stdout)
    if not outputs:
        raise ValueError("Quickstart section contains no CLI commands")
    return "".join(outputs)


def criterion(text):
    return text.split("\n## Criterion\n", 1)[1].split("\n## ", 1)[0].strip()


def check(binary, page, version):
    actual = subprocess.check_output([binary, "--version"], text=True).strip()
    if not actual.startswith(f"dotspec {version} ("):
        raise ValueError(f"Quickstart targets {version}, installer supplied {actual}")
    setup, edit = page.split("## Change the promise\n")
    with TemporaryDirectory() as temporary:
        work = Path(temporary)
        output = run_commands(binary, setup, work)
        report = work / re.search(r"^Open (.+?\.md)$", output, re.M)[1]
        source = work / re.search(r"^Edit (.+?\.md) ", output, re.M)[1]
        original = source.read_text(encoding="utf-8")
        initial = criterion(original)
        if "must decline a second request" not in original or criterion(report.read_text(encoding="utf-8")) != initial:
            raise ValueError("First run did not produce the worked booking requirement")
        addition = re.search(r"^> (.+)$", edit, re.M)[1]
        if addition in initial:
            raise ValueError("The quickstart edit is already present in the worked example")
        revised = initial + "\n\n" + addition
        source.write_text(original.replace(initial, revised, 1), encoding="utf-8")
        result = run_commands(binary, edit, work)
        if "0 errors" not in result or criterion(report.read_text(encoding="utf-8")) != revised:
            raise ValueError("The rebuild and check did not produce the revised criterion")
    print(f"Verified the published quickstart with {actual}.")


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--binary", default="dotspec")
    parser.add_argument("--tag", action="store_true", help="Print the release tag the page targets")
    args = parser.parse_args()
    page = PAGE.read_text(encoding="utf-8")
    version = re.search(r"^## Install dotspec ([0-9][0-9A-Za-z.+-]*)$", page, re.M)[1]
    if args.tag:
        print("v" + version)
    else:
        check(args.binary, page, version)
