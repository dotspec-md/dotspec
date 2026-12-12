"""Exercise the published quickstart with the binary supplied by its installer."""
import argparse
from pathlib import Path
import re
import shlex
import subprocess
from tempfile import TemporaryDirectory


ROOT = Path(__file__).resolve().parents[2]
PAGE = ROOT / "mintlify/get-started/first-requirement.mdx"
AGENT_URL = "https://dotspec.md/install.md"


def check_agent_guide(markdown):
    """Compare the commands an agent receives with the manual installer tabs."""
    def commands(text):
        # Mintlify adds presentation options to the opening fence.
        return re.findall(r"^```(\w+)[^\n]*\n(.*?)^```$", text, re.M | re.S)

    installers = (ROOT / "mintlify/snippets/install-alpha.mdx").read_text(encoding="utf-8")
    expected = commands(installers)
    if [language for language, _ in expected] != ["sh", "powershell"] or commands(markdown) != expected:
        raise ValueError("Expected the shell and PowerShell installers in the agent guide")
    if "`dotspec --version`" not in markdown:
        raise ValueError("Missing agent installation verification")


def release_tag(page):
    tags = re.findall(r"`(v[0-9][0-9A-Za-z.+-]*)`", page)
    if len(tags) != 1:
        raise ValueError("Expected one displayed quickstart release tag")
    return tags[0]


def instructions(page):
    blocks = list(re.finditer(r"^```sh[^\n]*\n(.*?)^```$", page, re.M | re.S))
    if len(blocks) != 2:
        raise ValueError("Expected the example setup and rebuild commands")
    setup, rebuild = blocks
    init = shlex.split(setup[1])
    commands = [shlex.split(line) for line in rebuild[1].strip().splitlines()]
    if init != ["dotspec", "init", "--example", "booking-desk"] or commands != [
        ["dotspec", "-C", "booking-desk", "build"],
        ["dotspec", "-C", "booking-desk", "check"],
    ]:
        raise ValueError("Expected the quickstart to initialize, build and check Booking desk")

    # Read the edits by their source field names, independent of the page headings.
    steps = page[setup.end():rebuild.start()]
    edits = re.findall(r"^\*\*(Statement|Criterion)\*\*\s*\n> (.+)$", steps, re.M)
    if len(edits) != 2 or {name for name, _ in edits} != {"Statement", "Criterion"}:
        raise ValueError("Expected one quoted addition each for Statement and Criterion")
    return init, dict(edits), commands


def section(text, name):
    heading = f"\n## {name}\n"
    if text.count(heading) != 1:
        raise ValueError(f"Expected one {name} section in the worked requirement")
    return text.split(heading, 1)[1].split("\n## ", 1)[0].strip()


def check(binary, page, version):
    actual = subprocess.check_output([binary, "--version"], text=True).strip()
    if not actual.startswith(f"dotspec {version} ("):
        raise ValueError(f"Quickstart targets {version}, installer supplied {actual}")
    exercise(binary, page)
    print(f"Verified the published quickstart with {actual}.")


def exercise(binary, page):
    init, edits, commands = instructions(page)
    with TemporaryDirectory() as temporary:
        def run(command):
            return subprocess.check_output([binary, *command[1:]], cwd=temporary, text=True)

        output = run(init)
        report = Path(temporary) / re.search(r"^Open (.+?\.md)$", output, re.M)[1]
        source = Path(temporary) / re.search(r"^Edit (.+?\.md) ", output, re.M)[1]
        original = source.read_text(encoding="utf-8")
        initial = report.read_text(encoding="utf-8")
        statement = section(original, "Statement")
        if "must decline a second request" not in statement or "keep the original reservation" not in statement:
            raise ValueError("First run did not produce the worked booking requirement")

        revised = original
        for name, addition in edits.items():
            before = section(original, name)
            if not before or section(initial, name) != before or addition in original:
                raise ValueError(f"Unexpected initial {name} in the worked example")
            revised = revised.replace(before, before + "\n\n" + addition, 1)
        source.write_text(revised, encoding="utf-8")
        build, verify = commands
        run(build)
        if not re.search(r"\b0 errors\b", run(verify)):
            raise ValueError("The revised example did not pass dotspec check")
        rebuilt = report.read_text(encoding="utf-8")
        for name, addition in edits.items():
            if section(rebuilt, name) != section(original, name) + "\n\n" + addition:
                raise ValueError(f"The rebuilt report did not show the revised {name}")


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--binary", default="dotspec")
    parser.add_argument("--agent-guide", action="store_true", help="Also check the live install.md")
    parser.add_argument("--tag", action="store_true", help="Print the release tag the page targets")
    args = parser.parse_args()
    page = PAGE.read_text(encoding="utf-8")
    tag = release_tag(page)
    if args.tag:
        print(tag)
    else:
        if args.agent_guide:
            from urllib.request import urlopen

            with urlopen(AGENT_URL, timeout=30) as response:
                check_agent_guide(response.read().decode("utf-8"))
        check(args.binary, page, tag[1:])
