"""Check the runnable reference through the public CLI and the app's forms."""
import argparse
import json
import os
from pathlib import Path
import re
import shutil
import subprocess
import sys
import tempfile
from urllib.parse import unquote, urlsplit

ROOT = Path(__file__).resolve().parents[2]
TODO = ROOT / "examples/todo"
REQUIREMENT = Path("specs/requirements/restart.requirement.spec.md")
ACCEPTANCE = Path("tests/acceptance.py")
TYPES = {
    "system": ("", "Personal task list"),
    "domain": ("daily-planning", "Daily planning"),
    "feature": ("capture", "Quick capture"),
    "rule": ("completion", "Keep completed tasks until the owner removes them"),
    "job": ("plan-my-day", "Decide what I can get done today"),
    "use-case": ("work-through-list", "Work through a list and pick up where I stopped"),
    "concept": ("task", "Task"),
    "requirement": ("restart", "Preserve tasks across restart"),
    "quality-model": ("personal-data", "Personal data quality"),
}
# Relationships COVERAGE.md asks reviewers to find in the generated specification.
REPORTS = [
    ("personal-task-list.system.spec-report.md", "[Task list forms](<interfaces/task-list-forms.interface.spec-report.md>)"),
    ("personal-task-list.system.spec-report.md", "A completed task must stay"),
    ("personal-task-list.system.spec-report.md",
     "[Preserve tasks across restart](<requirements/preserve-tasks-across-restart.requirement.spec-report.md>)"),
    ("personal-task-list.system.spec-report.md",
     "### [Daily planning](<domains/daily-planning.domain.spec-report.md>) · Core"),
    ("personal-task-list.system.spec-report.md", "The owner chooses which suggestions to add to the day’s plan."),
    ("components/daily-planner/daily-planner.component.spec-report.md",
     "[remembers the tasks chosen for each day](<../../domains/daily-planning.domain.spec-report.md>)"),
    ("interfaces/task-list-forms.interface.spec-report.md",
     "## Adopts\n\n### Redirect after an accepted form submission"),
    ("requirements/preserve-tasks-across-restart.requirement.spec-report.md",
     "## Refines\n\n[Resume a partly finished list]"),
    ("jobs/pick-up-where-i-left-off.job.spec-report.md", "### Recall outstanding work"),
    ("jobs/pick-up-where-i-left-off.job.spec-report.md", "### Less reconstruction"),
    ("use-cases/work-through-a-list-and-pick-up-where-i-stopped.use-case.spec-report.md", "**Illustrates:** [Complete]"),
]


def run(args, cwd=ROOT, status=0):
    result = subprocess.run(args, cwd=cwd, capture_output=True, text=True, encoding="utf-8")
    if result.returncode != status:
        raise RuntimeError(f"{args} returned {result.returncode}, expected {status}\n"
                           f"{result.stderr}\n{result.stdout[:2500]}")
    return result.stdout


class CLI:
    def __init__(self, binary):
        self.binary = binary
        self.exercised = set()

    def __call__(self, command, *args, cwd=ROOT, status=0):
        self.exercised.add(command)
        return run([self.binary, *command.split(), *args], cwd, status)

    def public_commands(self):
        # Discover using the built binary so a stale generated reference cannot hide a command.
        def walk(command):
            help_text = run([self.binary, *command.split(), "--help"])
            yield command
            if " [command]\n" not in help_text:
                return
            # Cobra lists subcommands under group headings. Ignore usage, examples and flags.
            children = re.findall(r"^  (?!dotspec )([a-z][a-z0-9-]*) +\S", help_text, re.M)
            assert children, f"cannot read commands from {command!r} help"
            for child in children:
                yield from walk((command + " " + child).strip())
        return set(walk(""))


def project_copy(tmp, name):
    return shutil.copytree(TODO, tmp / name, ignore=shutil.ignore_patterns("*.sqlite*", "__pycache__"))


def check_project(cli, project, tmp):
    def report(command, *args):
        return json.loads(cli(command, *args, "-C", project, "--json"))

    checked = report("check")
    assert checked["complete"] and checked["scope"]["project"]["name"] == "todo"
    sources = report("sources")
    assert sources["complete"] and Path(sources["scope"]["path"]) == project.resolve()
    files = {Path(f["path"]): f for f in sources["files"]}
    referring = files.get(project / ACCEPTANCE, {}).get("referenced_by", [])
    assert any(Path(link["path"]) == project / REQUIREMENT for link in referring), (
        "restart requirement must link to tests/acceptance.py")

    snapshot = tmp / "snapshot.json"
    snapshot.write_text(cli("snapshot export", "-C", project), encoding="utf-8")
    assert json.loads(cli("snapshot validate", snapshot, "--json"))["valid"]
    model = json.loads(snapshot.read_bytes())
    elements = model["elements"]

    def one(kind, **fields):
        value, = [e for e in elements if e["kind"] == kind and
                  all(e.get(k) == v for k, v in fields.items())]
        return value

    def targets(owner, role):
        return {r["resolution"]["target"] for r in model["references"]
                if r.get("context_owner") == owner["id"] and r.get("role") == role
                and r["resolution"]["status"] == "resolved"}

    requirement = one("Requirement", slug="restart")
    domain = one("Domain", slug="daily-planning")
    calendar = one("Domain", slug="calendaring")
    generic = one("DomainAssessment", strategic_role="generic")
    assert targets(generic, "assessed_domain") == {calendar["id"]}
    lists = one("Domain", slug="task-lists")
    supporting = one("DomainAssessment", strategic_role="supporting")
    assert targets(supporting, "assessed_domain") == {lists["id"]}
    assessment = one("DomainAssessment", strategic_role="core")
    assert targets(assessment, "assessed_domain") == {domain["id"]}
    assert len(domain["glossary"]) == 3 and len(lists["glossary"]) == 5 and len(calendar["glossary"]) == 1
    system = one("System")
    assert assessment["owner"] == system["id"] and system["domain_strategy"] == [assessment["id"], supporting["id"], generic["id"]]
    assert targets(system, "domain_responsibilities") == {domain["id"]}
    roles = {e["slug"]: targets(e, "domain_responsibilities") for e in elements if e["kind"] == "Component"}
    assert roles == {"daily-planner": {domain["id"]}, "task-lists": {lists["id"]},
                     "appointment-reader": {calendar["id"]}, "task-application": set()}
    adoption, = [e for e in elements if e["kind"] == "AdoptedProvision"]
    provision, = [r for r in model["references"] if r["id"] == adoption["provision"]]
    assert "rfc9110" in provision["authored_target"]
    procedures = {e["source"] for e in elements if e["kind"] == "VerificationProcedure"
                  and e["owner"] == requirement["id"]}
    assert any(ref["id"] in procedures and ref["authored_target"] == "../../tests/acceptance.py#verify"
               and ref["resolution"]["status"] == "resolved"
               for ref in model["references"]), "restart requirement must list the acceptance procedure"
    use = one("UseCase", slug="work-through-list")
    job = one("Job", slug="pick-up-work")
    resumption = one("Requirement", slug="resume-list", authored_id="resume-a-partly-finished-list")
    assert resumption["id"] in targets(requirement, "refines"), "missing restart refinement"
    assert one("Rule", slug="completion")["id"] in targets(resumption, "derived_from")
    assert any(resumption["id"] in targets(step, "illustrates") for step in elements
               if step["kind"] == "ScenarioStep" and step["source_document"] == use["source_document"])
    assert job["id"] in targets(use, "supports")
    assert one("DesiredOutcome", owner=job["id"], authored_id="less-reconstruction")["id"] in targets(requirement, "supports")
    sources = {s["id"]: s for s in model["sources"]}
    # This project exercises each specification type and the quality model reference type.
    root_types = {"System", "Component", "Job", "UseCase", "Concept", "Rule",
                  "Requirement", "Feature", "Domain", "QualityModel", "SystemQualityAttribute"}
    primary = {e["id"]: e for e in elements if e["kind"] in root_types}
    assert {e["kind"] for e in primary.values()} == root_types
    for doc in model["documents"]:
        source = sources[doc["source"]]
        if not source.get("selected"):
            continue
        root_id, = [key for key in doc["elements"] if key in primary]
        kind = doc["declared_type"].removesuffix("-spec")
        expected = "SystemQualityAttribute" if kind == "quality-attribute" else kind.title().replace("-", "")
        assert primary[root_id]["kind"] == expected and primary[root_id]["source_document"] == doc["source"]
        suffix = ".quality-model.md" if kind == "quality-model" else "." + kind + ".spec.md"
        assert source["locator"].endswith(suffix)
    described = {"System", "Component", "Feature", "ConceptUse"}
    for subject in (e for e in elements if e["kind"] in described):
        kind = subject["kind"]
        spans = subject["description"]["spans"]
        assert spans and all(span["source"] == subject["source_document"] for span in spans), kind
        data = sources[subject["source_document"]]["markdown"].encode()
        assert all(data[span["start"]:span["end"]].strip() for span in spans), kind
    system = one("System")
    assert targets(use, "subject_system") == {system["id"]}
    attribute = one("SystemQualityAttribute", specification_system=system["id"], authored_id="durability")
    assert any(r["owner"] == requirement["id"] and r["resolution"].get("target") == attribute["id"]
               for r in model["label_occurrences"])
    uses = [e for e in elements if e["kind"] == "ConceptUse"]
    definitions = [targets(use, "definition") for use in uses]
    assert len(uses) == 5 and all(len(refs) == 1 for refs in definitions)
    assert set.union(*definitions) == {one("Concept", slug=name)["id"]
                                      for name in ("task", "task-list", "day-plan", "follow-up", "deadline")}
    assert one("QualityModel", slug="personal-data")["quality_attributes"]
    for report, marker in REPORTS:
        page = project / "specification/systems/personal-task-list" / report
        assert marker in page.read_text(encoding="utf-8"), f"missing {marker} in {report}"


def markdown_links(page):
    body = page.read_text(encoding="utf-8")
    links = []
    definitions = dict(re.findall(r"^\[([^]\n]+)\]: <([^>\n]+)>$", body, re.M))
    for match in re.finditer(r"\[([^]\n]+)\](?:\((<[^>\n]+>|[^\s)]+)\)|\[([^]\n]+)\])", body):
        dest = match[2] or definitions.get(match[3])
        if dest is None:
            continue
        url = urlsplit(dest.strip("<>"))
        if not url.scheme and not url.netloc:
            target = (page.parent / unquote(url.path)).resolve() if url.path else page
            links.append((match[1], target, unquote(url.fragment), match[0]))
    return links


def follow(page, name):
    matches = {link[1] for link in markdown_links(page) if link[1] != page and link[0].casefold() == name.casefold()}
    assert len(matches) == 1, f"{page}: expected one destination for {name!r}, got {matches}"
    target, = matches
    assert target.is_file(), target
    return target


def spec_journey(cli, tmp):
    project = project_copy(tmp, "reader")
    entry = project / "AGENTS.md"
    original = entry.read_bytes()
    shutil.rmtree(project / "specification")
    cli("build", cwd=project)
    assert entry.read_bytes() == original
    root = follow(entry, "system specification")
    assert root == project / "specification/systems/personal-task-list/personal-task-list.system.spec-report.md"
    assert len(markdown_links(entry)) == 1
    assert not list(project.rglob("SPEC.md"))
    assert all(target != entry for page in (project / "specification").rglob("*.md")
               for _, target, _, _ in markdown_links(page))
    overview = root.read_text(encoding="utf-8")
    navigation_groups = [
        ("Context", ["Purpose", "Overview", "Goals", "Stakeholders", "Jobs",
                     "Scope", "Domains", "Environment", "Assumptions", "Rules"]),
        ("Functionality", ["Features", "Use cases"]),
        ("Requirements", ["Requirements", "Quality Attributes"]),
        ("Design", ["Concepts", "Synchronizations", "Architecture", "Contracts"]),
        ("", ["Verification"]),
    ]
    sections = [title for _, titles in navigation_groups for title in titles]
    assert re.findall(r"^## (.+)$", overview, re.M) == sections
    scope = overview.split("\n## Scope\n", 1)[1].split("\n## ", 1)[0]
    included, excluded = scope.split("\n### Out of scope\n")
    assert "choose work for the current day" in included and "deadlines" in included and "sending reminders" in excluded
    navigation = overview.split("\n## Purpose\n", 1)[0]
    panels = re.findall(r"<details>\n<summary>([^<]+)</summary>\n\n(.+?)\n\n</details>", navigation, re.S)
    assert [label for label, _ in panels] == ["On this page", "Browse specifications"]
    local = panels[0][1]
    assert panels[1][1].splitlines() == ["- [Domains](<domains.md>)", "- [Specifications](<specifications.md>)"]
    catalog = (root.parent / "specifications.md").read_text(encoding="utf-8")
    assert "Preserve tasks across restart" in catalog
    for label, source in [
        ("Renaming an entry by identity", "specs/concepts/rename.als"),
        ("Follow-up decision table", "specs/rules/follow-up.csv"),
        ("Task form actions and fields", "app/internal/web/list.html"),
    ]:
        declaring_page = follow(root.parent / "specifications.md", label)
        assert follow(declaring_page, label) == project / source

    for category, title, label, filename in [
        ("Use cases", "Returning to errands between visits", "library and parcel scenario", "return-to-errands.feature"),
        ("Contracts", "Return destinations after a task update", "return destinations", "return-views.csv"),
    ]:
        section = overview.split(f"\n## {category}\n", 1)[1].split("\n## ", 1)[0]
        ordinary, linked = section.split("\n### Linked\n")
        assert title not in ordinary and f"- [{title}](<../../../specs/{filename}>)" in linked.splitlines()
        assert all(line.startswith("- [") for line in linked.strip().splitlines())
        governing_source = project / ("specs/requirements/restart.requirement.spec.md" if category == "Use cases" else "specs/personal-task-list.system.spec.md")
        assert follow(governing_source, label) == follow(root, title) == project / "specs" / filename

    contracts = overview.split("\n## Contracts\n", 1)[1].split("\n## ", 1)[0]
    label = "Task form actions and fields"
    assert f"- [{label}](<components/task-application/task-application.component.sources.md#task-form-actions-and-fields>)" in contracts
    service_contract = follow(root, label)
    assert follow(service_contract, "Task application") == follow(root, "Task application")
    section = follow(root, "Task application").read_text(encoding="utf-8").split("\n## Contracts\n", 1)[1].split("\n## ", 1)[0]
    assert section.index("The browser submits") < section.index("### Linked") < section.index("- [Task form actions and fields]")
    assert follow(service_contract, label) == project / "app/internal/web/list.html"

    blocks = []
    for group, titles in navigation_groups:
        links = " · ".join(f"[{title}](<#{title.lower().replace(' ', '-')}>)" for title in titles)
        if group == "Context":
            links = links.replace(" · [Scope]", "\\\n[Scope]")
        blocks.append(f"**{group}**\\\n{links}" if group else links)
    assert local.split("\n\n") == blocks
    goals = overview.split("\n## Goals\n", 1)[1].split("\n## ", 1)[0]
    assert "After a break the owner can tell what is finished" in goals
    assert "**Supported by**" not in goals and "**Relied on by**" not in overview
    for title, collection, anchor, related, inverse in (
        ("Reduce the effort of figuring out what still needs attention", "goals", "reduce-the-effort-of-figuring-out-what-still-needs-attention", "Pick up where I left off", "Supported by"),
        ("The owner returns to the same saved list", "assumptions", "the-owner-returns-to-the-same-saved-list", "Preserve tasks across restart", "Relied on by"),
    ):
        detail = follow(root, title)
        assert detail == root.parent / f"{collection}.md"
        assert f"## {title}\n" in detail.read_text(encoding="utf-8")
        assert f"**{inverse}**\n\n- [{related}]" in detail.read_text(encoding="utf-8")
        entry = detail.read_text(encoding="utf-8").split(f"\n## {title}\n", 1)[1].split("\n## ", 1)[0]
        citations = entry.partition("**Referenced by**")[2].split("**", 1)[0].strip()
        if collection == "goals":
            assert citations == "- [Personal task list · Daily planning](<personal-task-list.system.spec-report.md#daily-planning--core>)"
        else:
            assert not citations
        for page in (root, follow(detail, related)):
            assert any(target == detail and fragment == anchor for _, target, fragment, _ in markdown_links(page))
    rule = follow(root, "Keep completed tasks until the owner removes them")
    statement = rule.read_text(encoding="utf-8").split("## Statement\n\n", 1)[1].split("\n\n", 1)[0]
    assert statement in overview.split("\n## Rules\n", 1)[1].split("\n## ", 1)[0]
    stakeholders = overview.split("## Stakeholders\n", 1)[1].split("\n## ", 1)[0]
    assert 'personal-task-list.system.spec.md#list-owner"} -->' in stakeholders
    assert "[View section source]" not in stakeholders
    architecture = overview.split("## Architecture\n", 1)[1].split("\n## ", 1)[0]
    diagram, components, interfaces = re.split(r"^### (?:Components|Interfaces)$", architecture, flags=re.M)
    assert diagram.count('```mermaid') == 1 and 'subgraph owner["Personal task list"]' in diagram
    assert '["Task application"]' in diagram and '(["Task list forms"])' in diagram
    assert diagram.count("---|interacts with|") == 3
    assert diagram.count("---|contract|") == 2
    assert "[Task application]" in components and "- [Task list forms]" in interfaces
    for component_name, domain_name, domain_slug, role in [
        ("Daily planner", "Daily planning", "daily-planning", "Core"),
        ("Task lists", "Task lists", "task-lists", "Supporting"),
        ("Appointment reader", "Calendaring", "calendaring", "Generic"),
    ]:
        entry = components.split(f"- [{component_name}]", 1)[1].split("\n- ", 1)[0]
        assert f"Domains: [{domain_name}](<domains/{domain_slug}.domain.spec-report.md>) · {role}" in entry
        assert f'["{component_name}"]' in diagram
    assert components.count("  Domains:") == 3
    assert "Daily planning" not in diagram and "Domains:" not in interfaces
    planner = follow(root, "Daily planner").read_text(encoding="utf-8")
    declaration = overview.split("\n### [Daily planning]", 1)[1].split("\n## ", 1)[0]
    assert "Core for Personal task list" not in declaration and "(<#daily-planning>)" not in declaration
    assert overview.count("The owner chooses which suggestions") == 1
    assert "Systems and components" not in declaration and "[Task application]" not in declaration
    assert '<a id="domain.' not in overview
    assert "### [Calendaring](<domains/calendaring.domain.spec-report.md>) · Generic" in overview
    assert "### [Task lists](<domains/task-lists.domain.spec-report.md>) · Supporting" in overview
    contribution = planner.split("\n## Domain responsibilities\n", 1)[1].split("\n## ", 1)[0]
    assert contribution.count("daily-planning.domain.spec-report.md>") == 1
    assert "```mermaid" not in planner
    concepts = overview.split("\n## Concepts\n", 1)[1].split("\n## ", 1)[0]
    assert "<a id=" not in concepts
    for name, use in (("Task", "My tasks"), ("Task list", "My lists"), ("Day plan", "My day plan"),
                      ("Follow-up", "My follow-ups"), ("Deadline", "My deadlines")):
        slug = name.lower().replace(" ", "-")
        use_slug = use.lower().replace(" ", "-")
        assert concepts.count(f"- [{name}](<concepts/{slug}.concept.spec-report.md>)") == 1
        assert f"  - [{use}](<concept-uses/{use_slug}.concept-use.spec-report.md>)" in concepts
        # A domain glossary can have the same link text as the concept.
        assert follow(follow(root, use), name) == root.parent / f"concepts/{slug}.concept.spec-report.md"
    settlement = follow(root, "Settle a task across views")
    for action, concept in (("Complete", "Task"), ("Remove", "Day plan"), ("Clear", "Follow-up")):
        assert follow(settlement, action) == follow(root, concept)
    for collection, name, fragment in (
        ("Rules", "Keep completed tasks until the owner removes them", "rules"),
        ("Jobs", "Pick up where I left off", "jobs"),
        ("Requirements", "Preserve tasks across restart", "requirements"),
        ("Use cases", "Work through a list and pick up where I stopped", "use-cases"),
        ("Components", "Task application", "components"),
        ("Interfaces", "Task list forms", "interfaces"),
        ("Features", "Quick capture", "features"),
        ("Concepts", "My tasks", "concepts"),
        ("Concepts", "Task", "concepts"),
        ("Quality attributes", "Durability", "quality-attributes"),
    ):
        filename = collection.lower().replace(" ", "-")
        assert not (root.parent / f"{filename}.md").exists()
        assert any(label == collection and target == root and anchor == fragment
                   for label, target, anchor, _ in markdown_links(follow(root, name)))
    feature = follow(root, "Quick capture")
    promise = follow(feature, "Preserve tasks across restart")
    for name, (collection, source) in {
        "Personal task list": (None, "specs/personal-task-list.system.spec.md"),
        "Quick capture": ("Features", "specs/features/capture.feature.spec.md"),
        "Task application": ("Components", "app/internal/application/specs/task-application.component.spec.md"),
        "My tasks": ("Concepts", "specs/personal-task-list.system.spec.md"),
    }.items():
        declaration = (project / source).read_text(encoding="utf-8")
        subject = re.search(r"^#+ " + re.escape(name) + r"\n\n#+ Description\n\n([^\n]+)", declaration, re.M)
        description = subject[1]
        page = follow(root, name) if collection else root
        text = page.read_text(encoding="utf-8")
        if name in ("Personal task list", "Task application"):
            assert f"# {name}\n\n{description}\n" in text
        else:
            assert re.search(r"^# " + re.escape(name) + r"\n\n## Description\n\n" + re.escape(description), text, re.M)
        assert text.count(description) == 1
        if collection:
            directory = re.search(rf"^#{{2,3}} {collection}$\n(.*?)(?=^#|\Z)", overview, re.M | re.S)[1]
            line, = [line.lstrip() for line in directory.splitlines() if line.lstrip().startswith(f"- [{name}]")]
            preview = line.split(" — ", 1)[1].removesuffix("\\")
            assert preview == description or (preview.endswith(" …") and description.startswith(preview[:-2]))
    # Every source in this fixture gets one report documenting its H1. Pages
    # for inline subjects document a deeper heading in that same source.
    claims = {}
    for page in (project / "specification").rglob("*.md"):
        text = page.read_text(encoding="utf-8")
        origins = [dest for label, dest, _, _ in markdown_links(page)
                   if label in ("View source", "View section source", "Term source")]
        assert len(origins) == len(set(origins)), page
        if not page.name.endswith("-report.md"):
            assert "[View source](" not in text, page
            continue
        header = text.split("---\n", 2)[1]
        primary, = re.findall(r'^source: "([^"]+)"$', header, re.M)
        footer = text.rstrip().rpartition("\n---\n\n")[2]
        assert "\n" not in footer, page
        assert footer.split(" · ", 1)[0] == f"[View source](<{primary}>)", page
        uri = urlsplit(primary)
        key = ((page.parent / unquote(uri.path)).resolve(), unquote(uri.fragment))
        assert key[0].is_file() and key[1], page
        assert [(dest, frag) for label, dest, frag, _ in markdown_links(page) if label == "View source"] == [key]
        assert key not in claims, (page, claims.get(key))
        claims[key] = page
    for source in [*project.rglob("*.spec.md"), *project.rglob("*.quality-model.md")]:
        title = re.search(r"^# (.+)$", source.read_text(encoding="utf-8"), re.M)[1]
        anchor = re.sub(r"[^a-z0-9 -]", "", title.lower()).replace(" ", "-")
        assert (source.resolve(), anchor) in claims, source
    component = follow(root, "Task application")
    assert component == project / "specification/systems/personal-task-list/components/task-application/task-application.component.spec-report.md"
    component_requirements = follow(component, "Requirements")
    acknowledgement = follow(component_requirements, "Acknowledge after commit")
    assert follow(acknowledgement, "Requirements") == component_requirements
    assert follow(acknowledgement, "Task application") == component
    assert acknowledgement.parent == component.parent / "requirements"
    assert "**Applies here**" not in component.read_text(encoding="utf-8")
    assert follow(component, "Acknowledge after commit") == acknowledgement
    statement = acknowledgement.read_text(encoding="utf-8").split("## Statement\n\n", 1)[1].split("\n\n", 1)[0]
    assert component_requirements.read_text(encoding="utf-8").count(statement) == 1
    assert follow(feature, "Capture a task before I forget") == follow(root, "Capture a task before I forget")
    remaining = follow(follow(root, "Task completion"), "Work through a list and pick up where I stopped")
    assert follow(remaining, "Resume a partly finished list") == follow(root, "Resume a partly finished list")
    follow_up = follow(root, "Follow-ups")
    use_case = remaining
    review_reply = follow(follow_up, "Follow up on an expected reply")
    assert follow(follow_up, "Record a reply I’m waiting for") == follow(root, "Record a reply I’m waiting for")
    assert "## Goal" in use_case.read_text(encoding="utf-8")
    assert any(label == "List owner" and target == root
               and fragment == "list-owner" for label, target, fragment, _ in markdown_links(use_case))
    assert "## Stakeholders\n\n### List owner\n" in overview
    qualities = follow(root, "Durability")
    quality_section = overview.split("\n## Quality Attributes\n", 1)[1].split("\n## ", 1)[0]
    attribute_source = project / "specs/quality/durability/durability.quality-attribute.spec.md"
    definition = attribute_source.read_text(encoding="utf-8").split("## Definition\n\n", 1)[1].split("\n\n", 1)[0].strip()
    excerpt = next(row for row in quality_section.splitlines() if row.startswith("- [Durability]")).split(" — ", 1)[1]
    assert excerpt.endswith(" …") and definition.startswith(excerpt[:-2])
    assert definition in qualities.read_text(encoding="utf-8")
    assert "[Acknowledge after commit](" not in quality_section and "[Preserve tasks across restart](" not in quality_section
    assert follow(promise, "Durability") == qualities
    for page in (root, promise):
        assert any(target == qualities and not fragment
                   for _, target, fragment, _ in markdown_links(page))
    assert qualities == project / "specification/systems/personal-task-list/quality/durability/durability.quality-attribute.spec-report.md"
    assert promise == project / "specification/systems/personal-task-list/requirements/preserve-tasks-across-restart.requirement.spec-report.md"
    for attribute, title in (("Accessibility", "Identify and change a task by keyboard"),
                             ("Usability", "Recognize today’s commitments"),
                             ("User error protection", "Review the current task after a stale action"),
                             ("Fault tolerance", "See appointments alongside today’s choices"),
                             ("Responsiveness", "Capture a task and open Today promptly")):
        quality_page = follow(root, attribute)
        requirement_page = follow(quality_page, title)
        assert requirement_page == follow(root, title)
        assert follow(requirement_page, attribute) == quality_page
        assert "## Verification" in requirement_page.read_text(encoding="utf-8")
    assert follow(qualities, "Acknowledge after commit") == acknowledgement
    assert follow(qualities, "Preserve tasks across restart") == promise
    definitions = follow(qualities, "Source definition")
    assert follow(follow(root, "Quality models"), "Personal data quality") == definitions
    assert definitions == project / "specification/systems/personal-task-list/quality-models/personal-data-quality.quality-model-report.md"
    assert claims[project / "specs/quality-models/personal-data.quality-model.md", "personal-data-quality"] == definitions
    assert any(label == "The list cannot record the decision" and target == use_case and fragment == "the-list-cannot-record-the-decision"
               for label, target, fragment, _ in markdown_links(use_case))
    resumption = follow(use_case, "Resume a partly finished list")
    assert resumption == claims[project / "specs/requirements/resume-list.requirement.spec.md", "resume-a-partly-finished-list"]
    assert follow(promise, "Resume a partly finished list") == resumption
    assert follow(root, "Resume a partly finished list") == resumption
    assert claims[project / "specs/concepts/task.concept.spec.md", "task"] == follow(use_case, "Complete")
    headings = re.findall(r"^## (.+)$", promise.read_text(encoding="utf-8"), re.M)
    assert headings[:3] == ["Statement", "Applies to", "Criterion"]
    text = " ".join(promise.read_text(encoding="utf-8").split())
    for phrase in ("acknowledges a change", "same database", "identity, title and state", "expected reply and follow-up date",
                   "Deleted entries must stay absent", "Zero discrepancies across Open, Waiting and Completed"):
        assert phrase in text, phrase
    assert follow(promise, "restart acceptance test") == project / ACCEPTANCE
    cue = follow(review_reply, "Review a task that is waiting for a reply")
    job = follow(root, "Pick up where I left off")
    job_text = job.read_text(encoding="utf-8")
    for outcome, title, requirement in (("Notice a stalled errand", "Review a task that is waiting for a reply", cue),
                                        ("Less reconstruction", "Preserve tasks across restart", promise)):
        section = job_text.split(f" {outcome}\n", 1)[1].split("\n#", 1)[0]
        assert f"[{title}]" in section.split("**Supported by**", 1)[1]
        assert follow(job, title) == requirement
    assert follow(component, "Preserve tasks across restart") == promise
    assert follow(follow_up, "Review a task that is waiting for a reply") == cue
    assert follow(cue, "Check for a reply from the chosen follow-up day onward") == follow(root, "Check for a reply from the chosen follow-up day onward")
    assert follow(cue, "form acceptance test") == project / ACCEPTANCE
    planning = follow(root, "Decide what I can get done today")
    plan = follow(planning, "Choose and revise today’s tasks")
    scenario = follow(root, "Plan my day")
    assert follow(plan, "The owner chooses the day’s plan") == follow(root, "The owner chooses the day’s plan")
    outcome = "less-time-deciding-what-still-fits"
    for page in (plan, follow(root, "Adjust my plan when the day changes")):
        assert any(target == planning and fragment == outcome for _, target, fragment, _ in markdown_links(page))
    revised = follow(root, "Adjust my plan when the day changes")
    assert follow(scenario, "adjust my plan") == revised
    assert follow(revised, "Choose and revise today’s tasks") == plan
    assert "### My original plan still works" in revised.read_text(encoding="utf-8")
    lists = follow(root, "Inbox and lists")
    assert follow(lists, "Sort out the tasks I’ve collected") == follow(root, "Sort out the tasks I’ve collected")
    assert follow(lists, "Preserve tasks across restart") == promise
    search = follow(root, "Task search")
    for member in ("Find a task I filed earlier", "Find tasks across lists", "Identify and change a task by keyboard"):
        assert follow(search, member) == follow(root, member)
    assert follow(search, "Less reconstruction") == follow(root, "Pick up where I left off")
    requirements = overview.split("\n## Requirements\n", 1)[1].split("\n## ", 1)[0].strip().splitlines()
    assert follow(follow(root, "Calendar dates accepted for follow-up"), "Calendar dates accepted for follow-up") == project / "app/internal/tasklists/follow_up_date_test.go"
    assert follow(follow_up, "Calendar dates accepted for follow-up") == project / "app/internal/tasklists/follow_up_date_test.go"
    assert follow(follow(root, "Saved follow-up dates across time zones"), "Saved follow-up dates across time zones") == project / ACCEPTANCE
    assert follow(qualities, "Saved follow-up dates across time zones") == project / ACCEPTANCE
    # Each authored promise should be reachable exactly once, including component refinements.
    expected_titles = [re.search(r"^# (.+)$", source.read_text(encoding="utf-8"), re.M)[1]
                       for source in project.rglob("*.requirement.spec.md")]
    rows = [re.fullmatch(r"- \[([^]]+)\]\(<[^>]+>\) — .+", row)[1]
            for row in requirements if " — " in row]
    assert rows == sorted(expected_titles, key=str.casefold), rows
    assert follow(root, "Acknowledge after commit") == acknowledgement
    assert "## Refines\n\n[Resume a partly finished list]" in promise.read_text(encoding="utf-8")
    assert follow(root, "Work through a list and pick up where I stopped") == use_case
    assert not (component.parent / "use-cases.md").exists()
    root.write_text(overview.replace("The owner chooses which suggestions",
                                     "Today records all calendar events as tasks"), encoding="utf-8")
    report = json.loads(cli("check", "--json", cwd=project, status=1))
    assert "spec.content" in {item["rule"] for item in report["diagnostics"]}, report
    cli("build", cwd=project)
    # The component row must lead to the declared domain.
    root.write_text(overview.replace("Domains: [Daily planning](<domains/daily-planning.domain.spec-report.md>)",
                                     "Domains: [Daily planning](<#domains>)"), encoding="utf-8")
    report = json.loads(cli("check", "--json", cwd=project, status=1))
    assert "spec.membership" in {item["rule"] for item in report["diagnostics"]}, report
    cli("build", cwd=project)
    cli("check", cwd=project)
    for page, rule in [(promise, "spec.content"), (feature, "spec.navigation"),
                       (qualities, "spec.content"), (root, "spec.navigation"),
                       (root, "spec.membership"), (qualities, "spec.document-type"),
                       (promise, "spec.document-type"), (definitions, "spec.document-type")]:
        body = page.read_text(encoding="utf-8")
        if rule == "spec.document-type":
            if page == definitions:
                changed = re.sub(r"^source: .+$", 'source: "wrong.spec.md"', body, flags=re.M)
            elif page == qualities:
                changed = body.replace('durability.quality-attribute.spec.md#durability"', 'personal-task-list.system.spec.md#personal-task-list"')
            else:
                changed = body.replace("type: requirement-spec-report", "type: feature-spec-report")
        elif rule == "spec.membership":
            changed = body.replace("\n- [Preserve tasks across restart]", "\n\nSee [Preserve tasks across restart]")
        elif page == promise:
            changed, count = re.subn(r"same\s+database", "different database", body)
            assert count >= 1
        elif page == qualities:
            changed = body.replace("acknowledged decisions", "submitted decisions")
        else:
            changed = body
            destination = qualities if page == root else promise
            for label, target, _, link in markdown_links(page):
                if target == destination:
                    changed = changed.replace(link, label)
        assert changed != body
        page.write_text(changed, encoding="utf-8")
        report = json.loads(cli("check", "--json", cwd=project, status=1))
        assert rule in {item["rule"] for item in report["diagnostics"]}, report
        cli("build", cwd=project)
        assert page.read_text(encoding="utf-8") == body
    cli("check", cwd=project)


def inspect(cli):
    listed = dict(TYPES, component=("", "Task application"), **{"quality-attribute": ("", "Durability")})
    for kind, (_, title) in listed.items():
        assert title in cli("list " + kind, "-C", TODO)
        entries = json.loads(cli("list " + kind, "-C", TODO, "--json"))["entries"]
        entry, = [e for e in entries if e["name"] == title]
        assert entry["kind"] == kind and Path(entry["path"]).is_absolute()
        if kind == "domain":
            assert not entry.get("system")
        checked = json.loads(cli("check", entry["path"], "-C", TODO, "--json"))
        assert checked["complete"] and checked["summary"]["files_checked"] >= 1
    assert "Preserve tasks across restart" in cli("list requirement", cwd=TODO / "app")
    assert "Snapshot" in json.loads(cli("snapshot schema"))["$defs"]
    assert "Jobs to be done" in cli("docs")
    assert "examples/todo/specs/jobs/plan-my-day.job.spec.md" in cli("docs", "job")
    catalog = json.loads((ROOT / "docs/cli-handbook/topics.json").read_bytes())
    coverage = (TODO / "COVERAGE.md").read_text(encoding="utf-8")
    exercises = coverage.split("## Handbook and authoring exercises", 1)[1].split("## Field inventory", 1)[0]
    for entry in catalog:
        assert f"`{entry['topic']}`" in exercises, f"assign a review exercise for {entry['topic']}"
        menu = cli("docs", entry["topic"])
        for destination in entry["pages"]:
            page = destination["page"]
            address = page.removeprefix("docs/cli-handbook/").replace(".md", "", 1) if page.startswith("docs/cli-handbook/") else page
            content = cli("docs", address)
            assert content, address
            if len(entry["pages"]) == 1 and address.startswith("guides/"):
                assert menu == content, address
            else:
                assert f"dotspec docs {address}\n" in menu, address
            for rule, anchor in destination.get("rules", {}).items():
                target = address.split("#")[0] + "#" + anchor if anchor else address
                assert cli("docs", rule) == cli("docs", target), rule


def start_project(cli, tmp):
    project = tmp / "started"
    project.mkdir()
    run(["git", "init", "-q"], cwd=project)
    cli("build", cwd=project, status=2)
    created = cli("init", "Booking desk", cwd=project)
    assert "Created specs/booking-desk.system.spec.md" in created, created
    assert (project / "dotspec.yaml").read_text(encoding="utf-8") == "name: booking-desk\n"
    cli("build", cwd=project)
    cli("check", cwd=project)
    manifest = (project / "dotspec.yaml").read_bytes()
    cli("init", "Booking desk", "--name", "other", cwd=project, status=2)
    assert (project / "dotspec.yaml").read_bytes() == manifest
    kiosk = project / "kiosk"
    kiosk.mkdir()
    assert "nested in project booking-desk" in cli("init", "Kiosk", cwd=kiosk)


def author(cli, tmp):
    project = project_copy(tmp, "author")
    # Create a system that is part of To-do inside the scratch copy and run the real initializers.
    draft = project / "draft"
    draft.mkdir()
    cli("new system", "New system", "-C", draft, "--part-of", "../specs/personal-task-list.system.spec.md", cwd=project)
    component = draft / "intake"
    component.mkdir()
    # --part-of resolves against the directory -C selects.
    cli("new component", "Intake", "-C", component, "--part-of", "../specs/new-system.system.spec.md", cwd=project)
    for kind in TYPES.keys() - {"system"}:
        cli("new " + kind, "sample", "-C", draft, cwd=project)
        filename = "sample.quality-model.md" if kind == "quality-model" else f"sample.{kind}.spec.md"
        assert list((draft / "specs").rglob(filename))
    # Extend the ordinary drafts with context and a project-specific vocabulary.
    scenario = draft / "specs/use-cases/sample.use-case.spec.md"
    with scenario.open("a", encoding="utf-8") as file:
        file.write("\n## Supporting actors\n\nThe calendar provides appointment times.\n"
                   "\n## Stakeholder interests\n\nThe owner needs to see conflicts before committing.\n")
    model = draft / "specs/quality-models/sample.quality-model.md"
    with model.open("a", encoding="utf-8") as file:
        file.write("\n### Timeliness\n\n**ID:** timeliness\n\nHow soon a change is visible.\n"
                   "\n### Calendar freshness\n\n**ID:** calendar-freshness\n"
                   "**Sub-attribute of:** timeliness\n\nHow soon schedule changes reach the plan.\n")
    for path in (scenario, model):
        cli("check", path, cwd=project)
    target = draft / "specs/new-system.system.spec.md"
    (draft / "release-plan.md").write_text(
        "# Release plan\n\nThe release lead reviews the durability checks before rollout.\n", encoding="utf-8")
    with target.open("a", encoding="utf-8") as file:
        file.write("\n## Project references\n\nThe [release plan](../release-plan.md) assigns the durability review.\n")
    # Adoption targets the nearest enclosing system, which -C selects.
    args = ("durability", "--from", "../specs/quality-models/personal-data.quality-model.md", "-C", draft)
    before = target.read_bytes()
    preview = cli("new quality-attribute", *args, "--dry-run", cwd=project)
    assert target.read_bytes() == before
    cli("new quality-attribute", *args, cwd=project)
    copied = draft / "specs/quality/durability/durability.quality-attribute.spec.md"
    assert copied.read_text(encoding="utf-8") in preview and target.read_bytes() == before
    vocabulary = project / "specs/quality-models/personal-data.quality-model.md"
    with vocabulary.open("a", encoding="utf-8") as file:
        file.write("\nTeams can review how their preservation needs change.\n")
    assert copied.read_text(encoding="utf-8") in preview, "changing a model altered its applied definition"
    with copied.open("a", encoding="utf-8") as file:
        file.write("\n## Adopts\n\n### Retention review\n\n[Release review](../../../release-plan.md#release-plan)."
                   "\n\n#### Edition\n\nevolving\n\n#### Applicability\n\nReview the copied definition before releasing the local storage change.\n")
    child = copied.parent / "acknowledgement/acknowledgement.quality-attribute.spec.md"
    child.parent.mkdir()
    child.write_text("---\ntype: quality-attribute-spec\nsubattribute_of: [durability]\n---\n"
                     "# Acknowledgement\n\n## Definition\nKeep the last accepted edit.\n", encoding="utf-8")
    # Classifications live in Markdown and resolve in the requirement's governing system.
    for owner in (draft, component):
        cli("new requirement", "save-draft", "-C", owner, cwd=project)
        requirement = owner / "specs/requirements/save-draft.requirement.spec.md"
        source = requirement.read_text(encoding="utf-8")
        assert "quality_attributes:" not in source
        requirement.write_text(source.replace("type: requirement-spec\n",
                                              "type: requirement-spec\nquality_attributes: [durability]\n"),
                               encoding="utf-8")
        focused = json.loads(cli("check", requirement, "--json", cwd=project))
        assert focused["complete"] and focused["summary"]["errors"] == 0
        assert not any(d["rule"] == "requirement.undefined-attribute" for d in focused["diagnostics"])
    # A named attribute the system already declares is never adopted again.
    cli("new quality-attribute", *args, cwd=project, status=2)
    assert "### Recoverability" in cli("docs", "quality-models/iso-25010-2023", cwd=project)
    adopted = json.loads(cli("new quality-attribute", "recoverability", "--from", "iso-25010-2023",
                             "-C", draft, "--json", cwd=project))
    assert adopted["added"] == ["reliability", "recoverability"]
    assert target.read_bytes() == before
    with (project / REQUIREMENT).open("a", encoding="utf-8") as file:
        file.write("\n[Missing verification file](missing.py)\n")
    # A concept cannot be what a requirement supports, so the export records a
    # relationship finding against the requirement itself.
    source = (project / REQUIREMENT).read_text(encoding="utf-8")
    outcome = "[Less reconstruction](../jobs/pick-up-work.job.spec.md#less-reconstruction)"
    assert source.count(outcome) == 1, "update the supports regression fixture"
    (project / REQUIREMENT).write_text(source.replace(outcome, "[Task](../concepts/task.concept.spec.md)"),
                                      encoding="utf-8")
    broken = json.loads(cli("check", "--json", cwd=project, status=1))
    assert any(d["rule"] == "reference.unresolved" for d in broken["diagnostics"])
    # Inspect the faithful representation of an invalid source alongside the clean exports.
    partial = cli("snapshot export", cwd=project, status=1)
    partial_file = tmp / "author.json"
    partial_file.write_text(partial, encoding="utf-8")
    assert json.loads(cli("snapshot validate", partial_file, "--json"))["valid"]
    assert any(d["code"] == "relationship.supports" and d.get("record") for d in json.loads(partial)["diagnostics"])


def quality_convention(cli, tmp):
    project = project_copy(tmp, "quality-convention")
    def source_files():
        return {p: p.read_bytes() for p in project.rglob("*.spec.md")}
    def generated():
        return {p: p.read_bytes() for p in (project / "specification").rglob("*.md")}

    original = source_files(), generated()
    assert "**ID:** recoverability" in cli("docs", "quality-models/iso-25010-2023", cwd=project)
    assert (source_files(), generated()) == original
    adopted = json.loads(cli("new quality-attribute", "recoverability", "--from", "iso-25010-2023", "--json", cwd=project))
    parent = Path(adopted["entries"][0]["path"])
    with parent.open("a", encoding="utf-8") as file:
        file.write("\nPreserve the owner's acknowledged edits.\n")
    tailored = parent.read_bytes()
    added = json.loads(cli("new quality-attribute", "faultlessness", "--from", "iso-25010-2023", "--json", cwd=project))
    assert added["added"] == ["faultlessness"] and parent.read_bytes() == tailored
    cli("build", cwd=project)
    tree = project / "specification"
    sibling = next(tree.rglob("faultlessness.quality-attribute.spec-report.md"))
    assert follow(sibling, "Reliability") == next(tree.rglob("reliability.quality-attribute.spec-report.md"))

    # A catalog term the system has not adopted cannot classify a requirement.
    req = project / REQUIREMENT
    req.write_text(req.read_text().replace("quality_attributes: [durability]", "quality_attributes: [resilience]"))
    checked = json.loads(cli("check", req, "--json", cwd=project))
    assert any(d["rule"] == "requirement.undefined-attribute" and "resilience" in d["message"]
               for d in checked["diagnostics"])

def acceptance(project):
    return run([sys.executable, "-I", project / ACCEPTANCE])


def linked_specification_kinds(cli, tmp):
    project = project_copy(tmp, "linked-kinds")
    native = project / "specs/return-views.csv"
    kinds = (set(TYPES) | {"component", "quality-attribute"}) - {"quality-model"}
    sources = {}
    reports = {}
    for kind in sorted(kinds):
        source = next(project.rglob(f"*.{kind}.spec.md"))
        sources[kind] = source
        front, body = source.read_text(encoding="utf-8").split("\n---\n", 1)
        path = Path(os.path.relpath(native, source.parent)).as_posix()
        entry = f"  - name: Source for {kind}\n    defines: contracts\n    source: {path}"
        if "\nspecifications:\n" in front:
            front = front.replace("\nspecifications:\n", f"\nspecifications:\n{entry}\n", 1)
        else:
            front += f"\nspecifications:\n{entry}"
        source.write_text(f"{front}\n---\n{body}", encoding="utf-8")
    cli("build", cwd=project)
    cli("check", cwd=project)
    for kind in kinds:
        title = f"Source for {kind}"
        matches = []
        for page in (project / "specification").rglob(f"*.{kind}.spec-report.md"):
            text = page.read_text(encoding="utf-8")
            section = re.search(r"^## Contracts\n(.*?)(?:^## |\Z)", text, re.M | re.S)
            if section and "\n### Linked\n" in section[1]:
                rows = section[1].split("\n### Linked\n")[1].strip().splitlines()
                dest = Path(os.path.relpath(native, page.parent)).as_posix()
                if f"- [{title}](<{dest}>)" in rows:
                    matches.append(page)
        assert len(matches) == 1, (kind, matches)
        reports[kind] = matches[0]

    def indexes():
        return {p: p.read_bytes() for p in project.rglob("*.sources.md")}

    unverified_indexes = indexes()
    for kind, source in sources.items():
        path = Path(os.path.relpath(native, source.parent)).as_posix()
        entry = f"  - name: Source for {kind}\n    defines: contracts\n    source: {path}"
        procedure = Path(os.path.relpath(project / ACCEPTANCE, source.parent)).as_posix()
        verification = f"\n    verification:\n      - name: Check {kind}\n        source: {procedure}#verify"
        source.write_text(source.read_text(encoding="utf-8").replace(entry, entry + verification), encoding="utf-8")
    cli("build", cwd=project)
    cli("check", cwd=project)
    assert indexes() == unverified_indexes
    for kind, page in reports.items():
        verification = page.read_text(encoding="utf-8").split("\n## Verification\n", 1)[1]
        assert re.search(rf"^- \[Source for {kind}\].* — \[Check {kind}\]", verification, re.M)
        assert "No matching result" not in verification


def regressions(cli, tmp):
    for name, path, old, new, reason in [
        ("relationship", REQUIREMENT, "## Refines", "## Related specifications", "missing restart refinement"),
        ("test-link", REQUIREMENT, "source: ../../tests/acceptance.py#verify\n",
         "source: ../../tests/acceptance.py#verify_follow_up_calendar\n", "restart requirement must list the acceptance procedure"),
        ("persistence", Path("app/main.go"), 'sql.Open("sqlite3", file)',
         'sql.Open("sqlite3", ":memory:")', "restart lost or changed open tasks"),
    ]:
        copy = project_copy(tmp, name)
        file = copy / path
        source = file.read_text(encoding="utf-8")
        assert source.count(old) == 1, f"update the {name} regression fixture"
        file.write_text(source.replace(old, new), encoding="utf-8")
        try:
            if name == "persistence":
                acceptance(copy)
            else:
                cli("build", cwd=copy)
                check_project(cli, copy, tmp)
        except (AssertionError, RuntimeError) as error:
            if reason not in str(error):
                raise
            print(f"Rejected {name} regression: {reason}")
        else:
            raise AssertionError(f"{name} regression passed the gate")


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--inventory", action="store_true", help="print command and model field coverage")
    args = parser.parse_args()
    with tempfile.TemporaryDirectory() as folder:
        tmp = Path(folder).resolve()
        binary = tmp / ("dotspec.exe" if os.name == "nt" else "dotspec")
        run(["go", "build", "-mod=readonly", "-o", binary, "."])
        cli = CLI(binary)
        check_project(cli, TODO, tmp)
        inspect(cli)
        spec_journey(cli, tmp)
        linked_specification_kinds(cli, tmp)
        start_project(cli, tmp)
        author(cli, tmp)
        quality_convention(cli, tmp)
        run(["go", "vet", "./..."], cwd=TODO / "app")
        run(["go", "mod", "tidy", "-diff"], cwd=TODO / "app")
        print(acceptance(TODO).strip())
        print(run([sys.executable, "-B", TODO / "tests/demo.py", "--check", "--dotspec", binary]).strip())
        regressions(cli, tmp)
        # The project's subprocess tests own shell-specific output assertions.
        events = run(["go", "test", "-json", "-count=1", "./internal/integration", "-run", "^TestCLI$/^help$"])
        assert any(e.get("Test") == "TestCLI/help" and e["Action"] == "pass"
                   for e in map(json.loads, events.splitlines())), "help.txtar did not run"
        tooling = dict.fromkeys(("completion bash", "completion zsh", "completion fish", "completion powershell"), "help.txtar")
        # The upgrade preview runs in TestDeclaredCommandExamples, outside the example project.
        tooling["upgrade"] = "TestDeclaredCommandExamples"
        public = cli.public_commands()
        groups = {"new", "list", "snapshot", "completion"}
        for group in groups | {""}:
            assert " [command]\n" in cli("help", *group.split())
        assert cli.exercised <= public, f"commands missing from help: {sorted(cli.exercised - public)}"
        missing = public - cli.exercised - groups - tooling.keys() - {""}
        assert not missing, f"public commands need coverage: {sorted(missing)}"
        inventory = [sys.executable, "-I", Path(__file__).with_name("inventory.py"), binary, tmp / "author.json"]
        print(run(inventory + (["--details"] if args.inventory else [])).strip())
        if args.inventory:
            for cmd in sorted(public):
                via = tooling.get(cmd, "group help" if cmd in groups or not cmd else "example-check")
                print(f"dotspec {cmd:<28} {via}")
        print(f"{len(public)} public command paths accounted for.")


if __name__ == "__main__":
    main()
