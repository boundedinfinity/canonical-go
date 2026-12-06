package label

import (
	"github.com/boundedinfinity/canonical-go/lang/go/query"
)

var _ query.Querier[Label, LabelQuery] = &LabelQuery{}

type LabelQuery struct {
	Name        query.StringQuery[string]
	Acronyms    query.StringQuery[string]
	Description query.StringQuery[string]
}

func (l *LabelQuery) Query(LabelQuery) ([]Label, error) {
	return nil, nil
}
