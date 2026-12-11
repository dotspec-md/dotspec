package model

import (
	"net/url"
	"path"
	"path/filepath"
	"strings"
)

// Declaration identifies a named native source or verification procedure.
// A declaration has its own identity even if several point to the same URI.
type Declaration struct {
	ID, Name, Defines, Target string
}

// VerificationSubject identifies an authored subject or a named native
// definition. Only the latter can supply its own execution as a procedure.
type VerificationSubject struct {
	ID, Address, Native string
	Procedures          []Declaration
}

// Project-relative identities keep observations portable across checkouts.
func procedureURI(document, raw string) (string, error) {
	u, err := url.Parse(raw)
	if err != nil {
		return "", err
	}
	if !u.IsAbs() && u.Host == "" && !strings.HasPrefix(u.Path, "/") {
		if u.Path == "" {
			u.Path = document
		} else {
			u.Path = path.Join(path.Dir(document), u.Path)
		}
		u.RawPath = ""
	}
	return u.String(), nil
}

func (g *Specification) declarations(id, field string) []Declaration {
	index := g.resolver.index
	var out []Declaration
	for _, key := range Strings(index[id][field]) {
		r := index[key]
		out = append(out, Declaration{ID: key, Name: g.subjects[key].Name, Defines: String(r, "defines"), Target: String(index[String(r, "source")], "authored_target")})
	}
	return out
}

// GoverningSources returns named native authorities in authored order. The
// Markdown decision itself remains available through Subject.Source.
func (g *Specification) GoverningSources(id string) []Declaration {
	return g.declarations(id, "specifications")
}

// Procedures retains all named checks, including aliases for the same run.
func (g *Specification) Procedures(id string) []Declaration {
	return g.declarations(id, "verification")
}

// VerificationSubjects translates document-relative sources to the project
// addresses used by evidence producers. It works without Markdown syntax nodes.
func (g *Specification) VerificationSubjects() ([]VerificationSubject, error) {
	root := String(Object(g.snapshot.Scope["project"]), "root")
	if root == "" {
		root = g.Root()
	}
	var out []VerificationSubject
	for _, r := range g.snapshot.Elements {
		sub := g.subjects[String(r, "id")]
		native := sub.Kind == "SpecificationReference"
		if !sub.Selected || (!native && !designKind(sub.Kind, "Specification")) {
			continue
		}
		rel, err := filepath.Rel(root, filepath.FromSlash(sub.Source))
		if err != nil {
			return nil, err
		}
		document := filepath.ToSlash(rel)
		locator := url.URL{Path: document}
		entry := VerificationSubject{ID: sub.ID, Procedures: g.Procedures(sub.ID)}
		if native {
			locator.Fragment = String(r, "anchor")
			entry.Native, err = procedureURI(document, String(g.resolver.index[String(r, "source")], "authored_target"))
			if err != nil {
				return nil, err
			}
		}
		entry.Address = locator.String()
		for i, d := range entry.Procedures {
			entry.Procedures[i].Target, err = procedureURI(document, d.Target)
			if err != nil {
				return nil, err
			}
		}
		out = append(out, entry)
	}
	return out, nil
}
