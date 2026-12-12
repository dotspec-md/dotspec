package project

import (
	"github.com/dotspec-md/dotspec/internal/qualitymodel"
	"github.com/dotspec-md/dotspec/internal/qualitymodel/apply"
	"github.com/dotspec-md/dotspec/internal/system"
)

// AdoptAttributes selects a system and optional model in the same working
// directory. Authoring stages all declarations before publishing any of them.
func AdoptAttributes(dir, from string, options apply.Options) (apply.Result, error) {
	target, err := system.Governing(dir)
	if err != nil {
		return apply.Result{}, err
	}
	if from == "" {
		return apply.Blank(target.Path, options)
	}
	source, err := qualitymodel.Show(dir, from)
	if err != nil {
		return apply.Result{}, err
	}
	return apply.Run(source, target.Path, options)
}
