"""Check the reading routes through the published dotspec and Booking desk reports."""

import re
from pathlib import Path

ROOT = Path(__file__).resolve().parents[2]


def follow(page, label):
    links = re.findall(r"\[" + re.escape(label) + r"\]\(<([^>]+)>\)", page.read_text(encoding="utf-8"))
    if len(links) != 1:
        raise ValueError(f"{page}: expected one link for {label!r}, found {links}")
    path, _, fragment = links[0].partition("#")
    destination = (page.parent / path).resolve(strict=True)
    return destination, fragment


def review():
    """Follow the text links without consulting a diagram or searching the repository."""
    desk = ROOT / "examples/booking-desk"
    requirement, _ = follow(desk / "specification/booking-desk.system.spec-report.md", "Prevent a second reservation")
    contents = requirement.read_text(encoding="utf-8")
    for phrase in ("confirmation before the second request", "receives a decline", "contains exactly the original reservation"):
        if phrase not in contents:
            raise ValueError(f"Missing qualification or outcome: {phrase}")
    source, heading = follow(requirement, "View source")
    if source != desk / "specs/requirements/avoid-double-booking.requirement.spec.md" or heading != "prevent-a-second-reservation":
        raise ValueError("The reader cannot reach the editable reservation rule.")
    system = ROOT / "specification/dotspec.system.spec-report.md"
    feature, _ = follow(system, "Verification results")
    job, outcome = follow(feature, "Fewer unsupported conclusions")
    if job != follow(system, "Judge whether a change meets its requirements")[0] or outcome != "fewer-unsupported-conclusions":
        raise ValueError("Verification results lost the reviewer's desired outcome.")

    # A reviewer, an implementer and the publisher's maintainer should find one decision.
    title = "Identify missing results for the selected assessment"
    missing, _ = follow(feature, title)
    scenario, _ = follow(feature, "Determine whether verification results apply to a revision")
    concept, _ = follow(scenario, "verification assessment")
    component, _ = follow(missing, "Report publisher")
    directory, _ = follow(component, "Requirements")
    for page, label in ((system, title), (scenario, "identifies the gap"), (concept, "missing results"), (directory, title)):
        if follow(page, label)[0] != missing:
            raise ValueError(f"{page} leads to a different decision about missing results.")
    if follow(missing, "Verification results")[0] != feature:
        raise ValueError("The rule lost its route back to the feature.")
    procedure, line = follow(missing, "Assess repeated checks of a booking")
    if procedure != ROOT / "internal/cli/booking_review_test.go" or not re.fullmatch(r"L[1-9][0-9]*", line):
        raise ValueError("The report does not point at the booking review procedure.")
    if not procedure.read_text(encoding="utf-8").splitlines()[int(line[1:]) - 1].startswith("func TestBookingReview("):
        raise ValueError("The report points at the wrong procedure.")


if __name__ == "__main__":
    review()
