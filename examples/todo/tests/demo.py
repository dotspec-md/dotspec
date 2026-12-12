"""Explore a saved list on two days and try a different suggestion policy in a temporary copy."""
import argparse
import hashlib
import json
from pathlib import Path
import shutil
import subprocess
import tempfile

from acceptance import PROJECT, verify_attention, verify_tomorrow


def pause(message, prompt):
    print(message, flush=True)
    input(prompt + " ")


def replace_once(path, original, replacement):
    source = path.read_text(encoding="utf-8")
    if source.count(original) != 1:
        raise RuntimeError(f"Update the walkthrough for {path.name}: expected one occurrence of {original!r}")
    path.write_text(source.replace(original, replacement), encoding="utf-8")


def revision(path):
    return "sha256-" + hashlib.sha256(path.read_bytes()).hexdigest()[:16]


def build_app(project, binary):
    subprocess.run(["go", "build", "-mod=readonly", "-o", binary, "."], cwd=project / "app", check=True)


def try_policy(project, binary, dotspec, interactive):
    # Try one new boundary case in the planner. Both binaries face the same revised table.
    rule = project / "specs/rules/attention.rule.spec.md"
    table = rule.with_name("attention.csv")
    replace_once(table, "open,earlier,none,future,suggestion,Unfinished from an earlier plan",
                 "open,earlier,none,future,omit,")
    replace_once(rule, "Otherwise, suggest an open task I chose on an earlier day and left unfinished.",
                 "Otherwise, suggest an unfinished earlier choice only if it has no future deadline.")
    print("Trial rule: wait until the deadline to suggest an unfinished earlier choice with a future deadline.")
    observations = []
    for stage in ("before", "after"):
        if stage == "after":
            planner = project / "app/internal/planning/planning.go"
            replace_once(planner, 'case selectedDay != "" && selectedDay < today:',
                         'case selectedDay != "" && selectedDay < today && task.Deadline == "":')
            build_app(project, binary)
        selection = {
            "product_revision": revision(binary),
            "specification_revision": revision(table),
            "conditions": "local SQLite, Monday choices reviewed Tuesday through the task forms",
        }
        try:
            verify_attention(binary, project.parent / f"{stage}.sqlite", project)
        except AssertionError as failure:
            if stage != "before" or "deadline future: expected omit, saw suggestion" not in str(failure):
                raise
            outcome = "fail"
            detail = str(failure)
        else:
            if stage == "before":
                raise AssertionError("Expected the original planner to disagree with the trial rule")
            outcome = "pass"
            detail = "Every row in the revised table matches its observed placement and suggestion reason."
        log = f"{stage}.txt"
        (project / log).write_text(detail + "\n", encoding="utf-8")
        observations.append({
            **selection,
            "subject": "specs/rules/attention.rule.spec.md#specification.today-decision-table",
            "procedure": "tests/acceptance.py#verify_attention",
            "outcome": outcome,
            "observation": log,
        })
        results = {"selection": selection, "results": observations}
        (project / "verification-results.json").write_text(json.dumps(results, indent=2) + "\n", encoding="utf-8")
        for command in ("build", "check"):
            result = subprocess.run([dotspec, command], cwd=project, text=True, stdout=subprocess.PIPE)
            if result.returncode:
                raise RuntimeError(result.stdout)
        report = project / "specification/systems/personal-task-list/rules/what-needs-attention-today.rule.spec-report.md"
        body = report.read_text(encoding="utf-8")
        assert f"Matching observation · {outcome}" in body
        if stage == "after":
            assert "Other recorded observation · fail" in body
        print(f"{stage.capitalize()} the planner edit · {outcome} · {detail}")
        if interactive:
            prompt = "Press Enter to change the planner." if stage == "before" else "Press Enter to remove the copy."
            pause(f"Open Verification in {report}", prompt)


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--check", action="store_true", help="run without stopping for input")
    parser.add_argument("--dotspec", default="dotspec", help="dotspec executable used to build the trial reports")
    args = parser.parse_args()
    executable = shutil.which(args.dotspec)
    if not executable:
        parser.error("Install dotspec or supply --dotspec with the path to its executable.")
    with tempfile.TemporaryDirectory(prefix="todo-walkthrough-") as temp:
        folder = Path(temp)
        project = folder / "todo"
        shutil.copytree(PROJECT, project, ignore=shutil.ignore_patterns(
            "specification", "verification-results.json", "*.sqlite*", "__pycache__"))
        binary = folder / "planner"
        build_app(project, binary)
        verify_tomorrow(binary, folder / "demo.sqlite", pause=None if args.check else pause)
        print("Monday and Tuesday checked on the same list.")
        try_policy(project, binary, Path(executable).resolve(), interactive=not args.check)


if __name__ == "__main__":
    main()
