package model

// An explicit selection is identified by its authored section, even when the
// section's link is invalid.
func explicitSpecificationSystem(r Record) bool {
	_, explicit := r["specification_system_content"]
	return explicit
}

// Resolve containment before deriving membership. A document can select
// another system explicitly without changing its declaration owner.
func (b *snapshotBuilder) resolveSpecificationSystems(d *designResolver) {
	for _, r := range d.elements {
		if len(d.refs(r, "part_of")) > 0 {
			d.resolve(r, "part_of")
		}
		if explicitSpecificationSystem(r) {
			if len(d.refs(r, "specification_system")) == 0 {
				d.issue(r, "specification_system", "error", "Specification system requires exactly one explicit link to a system.")
			}
			d.resolve(r, "specification_system")
		}
	}
	d.applyRelationships()
	for _, r := range d.elements {
		if explicitSpecificationSystem(r) {
			path, _ := b.documentForSource(String(r, "source_document"))
			b.contextOK[path] = r["specification_system"] != nil
			continue
		}
		owner := d.index[String(r, "specification_owner")]
		if r["kind"] == "Component" {
			owner = r
		}
		// Only acquired, acyclic Part of links can take us from a
		// component to its system, regardless of directory nesting.
		for owner["kind"] == "Component" {
			owner = d.index[String(owner, "part_of")]
		}
		if owner["kind"] == "System" {
			r["specification_system"] = owner["id"]
		}
	}
}

func qualityScope(attribute Record) string {
	if String(attribute, "kind") == "SystemQualityAttribute" {
		return String(attribute, "specification_system")
	}
	return String(attribute, "owner")
}
