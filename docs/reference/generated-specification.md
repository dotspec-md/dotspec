# Generate a requirements specification

Use a generated spec when readers need one entry point for requirements authored across a project. Open the report named by `dotspec build` to read the system’s purpose and scope, choose a feature, and trace its requirements to the source and supporting evidence. The To-do example includes a [complete generated spec](../../examples/todo/specification/personal-task-list.system.spec-report.md).

For a review, start with one stakeholder goal and follow the links to the requirements and components that support it. [Review a set of requirements](../cli-handbook/guides/review-a-set-of-requirements.md).

## Set up a project

Work in the directory that owns your project's `dotspec.yaml`. To start a project, run `dotspec init "<system name>"` in its directory. It writes the manifest and the root system specification, and refuses to replace either file. The To-do example uses the following manifest. The generated specification is enabled by default.

```yaml
name: todo
```

For a source-only project, add this section to the manifest. The project check still validates authored files.

```yaml
build:
  enabled: false
```

For one root system, the entry point is its system report. For several independent systems, the landing page links to a systems index. Use **Part of** when a system really is a subsystem. A project can also publish a shared domain or quality-model catalog independently. [Describe a system](../cli-handbook/specifications/systems.md#describe-a-system) · [Separate specification projects](workspaces.md).

Explicit specification-system selections and directory defaults place subjects in their system. Standalone quality models are reusable reference material. Each `*.quality-model.md` source has a `*.quality-model-report.md` reference page. Links into other projects retain their original targets. A locally authored specification that selects another project’s system is reachable from the project landing page through the index for its type, such as **Requirements for other systems**.

From the project root, build the generated specification and check it against the authored specifications.

```sh
dotspec build
dotspec check
```

Commit the authored changes, the updated agent instructions, and the generated Markdown in `specification/` together. Open the report named in the build output. If the project has requirements, follow one to its statement and conditions. If the wording needs to change, select **View source**, edit that file, rebuild, and check again. Build refreshes generator-owned files and removes obsolete generated pages. While a source has error findings, build writes nothing: its output starts with `Specification not written: 1 source error.` and then lists the findings as `dotspec check` does. If it reports that an authored file occupies a planned destination, move the authored file to a permanent location, update any links to it, then rerun the build.

## Link agent instructions to the specification

By default, build adds a specification link to the project's existing `AGENTS.md`, `CLAUDE.md`, and `.claude/CLAUDE.md`. If none exist, it creates `AGENTS.md`. In-project symlink aliases share one block. A Claude file that directly imports the selected `AGENTS.md` also shares its block. Check the advisory if a Codex override shadows your instructions.

Set `build.agent_instruction_files` to a list of project-relative Markdown paths to choose the destinations. Build creates a missing selected file. A null value, an absolute path, or a path that escapes the project produces an error. For example:

```yaml
build:
  agent_instruction_files:
    - AGENTS.md
    - .github/copilot-instructions.md
```

Set `agent_instruction_files: []` under `build` to opt out. The next build removes previously managed blocks and continues generating the report. Each block runs from `<!-- dotspec:specification -->` through `<!-- /dotspec:specification -->`. Build refreshes the block in place and restores it if deleted while its file is selected. Keep project-specific instructions outside it. Run `dotspec check` to inspect pending changes.

## Read the generated files

| Destination | Contents |
| --- | --- |
| `specification/README.md` | Project index for multiple systems, external-system specifications, or a reference catalog |
| `specification/<name>.system.spec-report.md` | Root system report and links into its specification |
| `specification/glossary.md` | Alphabetical definitions linked to their sources, a topic index when terms declare topics, context names for distinct meanings, and links back to authored relationships |
| `specification/quality/<attribute>/<attribute>.quality-attribute.spec-report.md` | One system attribute, its definition, parent and child attributes, and classified requirements |
| `specification/systems/<child>/<child>.system.spec-report.md` | Child system report with its own local directories |
| `specification/specifications.md` | Named native specifications and authored subjects in the system, with links to their declarations. |
| `specification/open-questions.md` | Questions recorded across the project, each with its subject and a link to the passage. The index appears when at least one authored question exists. |

### Navigate a system or component report

System and component reports open with the subject name and authored description. Expand **On this page** to jump to a section in reading order. The headings in the map follow the [same four groups as the handbook](../cli-handbook/guides/choose-a-specification-type.md).

- **Context** introduces the purpose, people and goals. On a system, the next row covers its boundaries, domains, operating conditions and rules. A component describes its responsibilities and scope.
- **Functionality** leads to features and use cases.
- **Requirements** brings together individual requirements and the quality attributes that classify them.
- **Design** covers concepts, synchronizations, architecture and contracts. Open Architecture to find subsystems, components and interfaces.

Only populated groups appear. Other sections, such as Implementation and Verification, have direct links. **Browse specifications** lists separate indexes alphabetically. To edit the report’s authored content, follow **View source** at the foot of the report.

The system report presents the following sections when they have content.

| Section | What you can find |
| --- | --- |
| Purpose | The system’s authored purpose |
| Overview | The authors’ explanation of what the system is and how its parts fit together |
| Goals | Authored goals. Select a named goal to read its full statement and see which specifications support it. |
| Stakeholders | Named stakeholder roles in source order, each with its description and a heading that jobs and use cases can link to |
| Jobs | Linked jobs with their authored job statements |
| Scope | The work, people and situations the system serves, followed by agreed exclusions under **Out of scope** |
| Domains | The system’s assessments in source order. Each linked domain heading gives the strategic role. The business activity, rationale and the assessing system’s own responsibilities appear together. |
| Domain responsibilities | Authored work in domains. On systems, passages about locally assessed domains appear alongside the assessment. On components this section follows Responsibilities. |
| Environment | Conditions in the surrounding world that help explain the requirements |
| Assumptions | Named premises in declaration order. Follow a premise to its full statement, basis, applicability and the requirements that rely on it. |
| Constraints | Externally imposed limits on the solutions available for this system |
| Rules | Linked local and applicable rules with statement excerpts |
| Features | Product features and their authored descriptions |
| Use cases | Linked interactions with their authored goals |
| Requirements | Requirements in scope with excerpts from their statements |
| Quality Attributes | Every attribute declared for this system, with a short definition excerpt. Follow an attribute to see its parent and child attributes and the requirements it classifies. |
| Concepts | Local definitions and definitions referenced by scoped uses, with their authored purpose. Each named use appears beneath its definition, after *Uses:*. Open a use for its configuration and the specifications that apply to it. |
| Synchronizations | Authored coordination between concept uses. |
| Architecture | The system boundary and its immediate subsystems and components, the interfaces it offers or uses, and its declared interactions |
| Contracts | Agreements and links to their governing definitions |
| Implementation | The author’s notes on the current implementation |
| Open questions | Decisions that remain open in the system specification |
| Glossary | Terms defined for this system and links to their definitions |
| Project references | Authored explanations and links to delivery plans, responsibilities, risks and decisions, when supplied |

**On this page** lists **Scope** once when the system describes its scope or records exclusions. If only exclusions are supplied, **Scope** opens directly with the **Out of scope** subsection. Links to exclusions go directly to that subsection. **Environment**, **Assumptions** and **Constraints** each appear as a peer of **Scope** when populated. Local Markdown subheadings stay with their passage.

Each specification directory lists titles alphabetically within one type. Select a title to open its detail report. A short excerpt from the authored text helps you choose where to go. An ellipsis marks shortened wording. A specification without a preview appears by title alone.

The system directory includes specifications declared in the system and its nested components. A component directory covers that component and its descendants. A separately specified subsystem has its own directories. Explicit applicability can bring a specification into scope. A specification reached several ways appears once. Two specifications with the same title keep their own entries and destinations.

The **Architecture** diagram shows immediate parts inside the boundary and declared external interaction partners outside it. When both are present, separate structure and context diagrams show decomposition and interactions. Lines between visible parts show declared interactions. A contract line joins a part to an interface it cites under **Contracts**. Select a component to read its responsibilities or an interface to see which subject provides or requires it. Under **Components** and **Subsystems**, a part with a declared contribution has a **Domains** line beneath its description. The role comes from the reporting system. Follow the domain link for the definition and its vocabulary. Open a subsystem’s report to see what its own parts contribute. On a component report, an authored **Architecture** passage leads the view.

On the component report, under **Concepts**, select a definition for its state and actions, or a use nested beneath it for how this component applies it. A use awaiting a definition appears in the list by its own title, marked *(no definition)*. A use can also link to a definition in another project.

For example, the To-do system’s **Requirements** section includes **Acknowledge after commit**, declared on Task application. Following that title from either the system or the component’s requirements opens the same report. Open **Preserve tasks across restart** to read its full statement, conditions and criterion. Its **Refines** section leads to **Resume a partly finished list**. [To-do system report](../../examples/todo/specification/personal-task-list.system.spec-report.md#requirements)

When the project has authored questions, **Open questions** opens their index from the root system’s section map. Run `dotspec check` for advisory findings.
A child system has its own report showing the next level of detail.

### Browse subject reports

System and component reports keep the source basename and change `.spec.md`
to `.spec-report.md`. For example, the Task application report lives at
`components/task-application/task-application.component.spec-report.md`. Its directory also
holds its local requirements, interfaces, and child components. The optional source
`id` provides an anchor. The subject name determines the report filename.

System reports introduce named goals and assumptions with their title and first authored paragraph. Follow a title to read its qualifications and supporting references in `goals.md` or `assumptions.md`. For example, follow **The owner returns to the same saved list** to see which requirement relies on that assumption.
The requirement links back to the same entry. A **Referenced by** link returns
to an authored passage that cites the entry in prose. [Task-list assumptions](../../examples/todo/specification/assumptions.md)

Use **On this page → Quality Attributes** to browse every system quality attribute. The **Quality attributes** breadcrumb on an attribute report returns to this directory. Follow **Quality models** beside **View source** to browse reusable models. This link is available when the system has a model catalog, even if it has yet to declare an attribute. Select an attribute to see its definition and relationships. Attribute reports nest beneath their first declared parent in the system’s `quality/` directory. Requirement reports live under their owner’s `requirements/` folder. Each attribute page links to requirements that name it. On a requirement page, read the statement, applicability and criterion together. Links beside the requirement lead back to the precise attribute or use-case passage.

For example, [Task completion](../../examples/todo/specification/features/task-completion.feature.spec-report.md) opens with its authored description of the behavior it offers. Follow the interaction to see how the person resumes work, or follow the restart requirement to find what must survive and how the acceptance test checks it.

A job report presents its steps in authored order. Each step shows the outcomes it declares and, under **Applies here**, the shared outcomes that apply to it. A job without steps says “No steps recorded.” [To-do job steps](../../examples/todo/specification/jobs/pick-up-where-i-left-off.job.spec-report.md#steps)

A system, component, feature, or concept use can supply a short
Description. System and component reports use the description as their lead. Other subject reports open with the Description section. A feature report follows it with Purpose and then Overview when they are authored. The index entry reuses
an excerpt from the first paragraph. An entry with no description shows
the subject name alone. Interfaces use their introductory description and quality
models use their Description section. For requirements and rules, a
short Statement introduces the requirement or rule. Use cases use their Goal and
jobs use their Job statement. Concept definitions use their Purpose.

On a system report, choose a feature under **Features** or a component under **Architecture → Components**. When a system or component report contains the directory, each member’s collection breadcrumb returns to that section. **Browse specifications** links to collections with a separate index. The same alphabetical listing applies in both locations.

Above the title, breadcrumbs lead to the owning system or component and the subject’s collection. Under **Extensions**, **Actions**, and a quality model’s **Quality attributes**, select a named entry to jump to its section when several are present. Longer lists can be expanded.

On subject reports, collections that only provide navigation appear with the page’s index links. Sections with authored descriptions keep that text in the body. A component’s `requirements.md` includes requirements declared in its component hierarchy and those that explicitly apply there. Each entry links directly to its requirement.

### Find a governing source

Open a category such as **Use cases** or **Contracts**. Its **Linked** list contains the named specifications declared for that category. On the declaring report, a title opens the governing file or definition directly. From an enclosing report or the system’s **Specifications** index, the title opens the named entry in the owner’s declaration index. Follow its links to the native definition or the owning category. **Verification** appears on the owner report when there are procedures or observations. Recorded results sit beside the procedure they assess. [Restart verification](../../examples/todo/specification/requirements/preserve-tasks-across-restart.requirement.spec-report.md#verification)

## Check a workspace

Run `dotspec build` from within a project, or `dotspec -C <dir> build` with the project's directory, to refresh it. Run `dotspec check --all` on a clean checkout in CI, with a pinned dotspec version. Whole-project checks include the generated files for each project unless its manifest sets `build.enabled` to `false`. A missing, obsolete or stale file is a finding. The check also inspects the visible content and navigation. A subtree or individual-subject check covers only its selected source scope.

For early feedback, add `dotspec check --all` to a pre-push hook. Use CI to verify the committed tree. A pre-commit hook that enforces synchronization must check staged contents when contributors stage only part of a change.

## Record verification results

List each test or manual protocol under the subject’s `verification`. Keep any account of what the procedure exercises under **Evidence**. After a run, an evidence producer can supply `verification-results.json` in the project root. Running `dotspec build` reads this file and publishes observations in the requirement’s **Verification** section. Running `dotspec check` checks the resulting report. The requirement file changes only when the authored decision changes.

This illustrative file requests the results of a restart assessment for revision `build-42`. Replace the revision, conditions, and observation address with the ones from your run.

```json
{
  "selection": {
    "product_revision": "build-42",
    "conditions": "local database, acknowledged writes"
  },
  "results": [
    {
      "subject": "specs/requirements/restart.requirement.spec.md",
      "procedure": "tests/acceptance.py#verify",
      "product_revision": "build-42",
      "conditions": "local database, acknowledged writes",
      "outcome": "fail",
      "observation": "evidence/restart-42.log"
    }
  ]
}
```

Identify the subject by its declaring Markdown URI, appending the specification anchor for a native subject. Identify the procedure by the procedure’s source resolved against the project root, including any fragment. The restart requirement lists `../../tests/acceptance.py#verify`, so its results name `tests/acceptance.py#verify`. Relative observation URIs also start at the project root. Use `pass`, `fail`, or `inconclusive` for the outcome. A run matches when its procedure is declared for the subject or is the native subject itself and its product revision and conditions equal the selection. Either record can also carry `specification_revision`. Supplying it in the selection requires an exact match. An unknown product revision or unknown conditions leave an observation outside the matching set. Use an empty results array for a selection with no observations yet. A report preserves competing results and their individual observation links.
