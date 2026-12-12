"""Exercise the published quickstart with the binary supplied by its installer."""
import argparse
from pathlib import Path
import re
import shlex
import subprocess
from tempfile import TemporaryDirectory


ROOT = Path(__file__).resolve().parents[2]
PAGE = ROOT / "mintlify/get-started/first-requirement.mdx"
AGENT_URL = "https://dotspec.md/setup.md"


def check_agent_guide(markdown):
    """Check the public setup instructions for all three requests."""
    def commands(text):
        # Mintlify adds presentation options to the opening fence.
        return re.findall(r"^```(\w+)[^\n]*\n(.*?)^```$", text, re.M | re.S)

    installers = (ROOT / "mintlify/snippets/install-alpha.mdx").read_text(encoding="utf-8")
    expected = commands(installers)
    if [language for language, _ in expected] != ["sh", "powershell"] or commands(markdown) != expected:
        raise ValueError("Expected the shell and PowerShell installers in the agent guide")
    for command in ("--version", "upgrade --dry-run --json", "upgrade", "docs adoption",
                    'init "<system name>"', "build", "check"):
        if f"`dotspec {command}`" not in markdown:
            raise ValueError(f"Missing setup command: dotspec {command}")


def release_tag(page):
    tags = re.findall(r"`(v[0-9][0-9A-Za-z.+-]*)`", page)
    if len(tags) != 1:
        raise ValueError("Expected one displayed quickstart release tag")
    return tags[0]


def instructions(page):
    blocks = list(re.finditer(r"^```(sh|markdown)[^\n]*\n(.*?)^```$", page, re.M | re.S))
    if [block[1] for block in blocks] != ["sh", "markdown", "sh", "markdown", "sh", "sh", "sh"]:
        raise ValueError("Expected project setup, two drafts, publication, a stale check and recovery")
    init, system, new, requirement, publish, stale, _ = blocks
    commands = [[shlex.split(line) for line in block[2].strip().splitlines()]
                for block in blocks if block[1] == "sh"]
    check = ["dotspec", "check"]
    build_check = [["dotspec", "build"], check]
    if commands != [
        [["dotspec", "init", "Booking desk"]],
        [["dotspec", "new", "requirement", "avoid-double-booking"]],
        build_check, [check], build_check,
    ]:
        raise ValueError("Expected the quickstart to create, build, check and revise Booking desk")

    def draft(command, block):
        names = re.findall(r"`(specs/[a-z0-9/-]+\.[a-z-]+\.spec\.md)`", page[command.end():block.start()])
        if len(names) != 1 or block[2] != (ROOT / "examples/booking-desk" / names[0]).read_text(encoding="utf-8"):
            raise ValueError("Expected the worked source and its draft path")
        return names[0], block[2]

    steps = page[publish.end():stale.start()]
    edits = re.findall(r"^\*\*(Statement|Criterion)\*\*\s*\n> (.+)$", steps, re.M)
    if len(edits) != 2 or {name for name, _ in edits} != {"Statement", "Criterion"}:
        raise ValueError("Expected one quoted addition each for Statement and Criterion")
    return commands, draft(init, system), draft(new, requirement), dict(edits)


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
    commands, system, requirement, edits = instructions(page)
    with TemporaryDirectory() as temporary:
        root = Path(temporary)

        def run(command):
            return subprocess.check_output([binary, *command[1:]], cwd=root, text=True)

        def fill(command, draft):
            name, text = draft
            source = root / name
            if name not in run(command) or not source.is_file():
                raise ValueError(f"Missing draft or output path {name}")
            source.write_text(text, encoding="utf-8")
            return source

        (init,), (new,), (build, verify), (stale,), (rebuild, recheck) = commands
        fill(init, system)
        source = fill(new, requirement)
        output = run(build)
        if not re.search(r"\b0 errors\b", run(verify)):
            raise ValueError("The initial project did not pass dotspec check")
        # Exercise the release selected by the public installers, even when
        # the checkout is about to publish a different report layout.
        entry, = (root / "specification").rglob("booking-desk.system.spec-report.md")
        path = entry.relative_to(root).as_posix()
        guidance = (root / "AGENTS.md").read_text(encoding="utf-8")
        if f"Built {path} " not in output or f"](<{path}>)" not in guidance:
            raise ValueError("Expected build and AGENTS.md to point to the same system report")
        report, = (entry.parent / "requirements").glob("*.requirement.spec-report.md")
        if f"[Prevent a second reservation](<requirements/{report.name}>)" not in entry.read_text(encoding="utf-8"):
            raise ValueError("Expected to reach the requirement from the system report")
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
        result = subprocess.run([binary, *stale[1:]], cwd=root, text=True, capture_output=True)
        if result.returncode != 1 or "[spec.stale]" not in result.stdout:
            raise ValueError(f"Expected a stale report after the edit: {result.stdout}{result.stderr}")
        run(rebuild)
        if not re.search(r"\b0 errors\b", run(recheck)):
            raise ValueError("The revised example did not pass dotspec check")
        rebuilt = report.read_text(encoding="utf-8")
        for name, addition in edits.items():
            if section(rebuilt, name) != section(original, name) + "\n\n" + addition:
                raise ValueError(f"The rebuilt report did not show the revised {name}")

        return path


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--binary", default="dotspec")
    parser.add_argument("--agent-guide", action="store_true", help="Also check the live setup.md")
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
