package repository_test

import (
	"context"
	"errors"
	"testing"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/id"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/label"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/util/description"
	"github.com/boundedinfinity/canonical-go/lang/go/database"
	"github.com/boundedinfinity/canonical-go/lang/go/database/dbtest"
	"github.com/boundedinfinity/canonical-go/lang/go/query"
	"github.com/boundedinfinity/canonical-go/lang/go/repository"
	"github.com/boundedinfinity/go-commoner/functional/optioner"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func sampleLabel(name string) label.Label {
	return label.Label{
		Name:        name,
		Acronyms:    optioner.Some([]string{"TST"}),
		Description: optioner.Some(description.Description("A test label.")),
	}
}

func Test_Label_CRUD(t *testing.T) {
	for _, dialect := range dbtest.Dialects(t) {
		t.Run(string(dialect), func(t *testing.T) {
			ctx := context.Background()
			repo := dbtest.Repository(t, dialect)

			actual, err := repo.Label().Save(ctx, sampleLabel("Customer"))
			require.NoError(t, err)
			assert.False(t, actual.Id.IsZero())

			read, err := repo.Label().Get(ctx, actual.Id)
			require.NoError(t, err)
			assert.Equal(t, actual, read)

			updated := actual
			updated.Name = "Client"
			updated.Acronyms = optioner.Some([]string{"CLI", "CLNT"})

			_, err = repo.Label().Save(ctx, updated)
			require.NoError(t, err)

			read, err = repo.Label().Get(ctx, actual.Id)
			require.NoError(t, err)
			assert.Equal(t, updated, read)

			require.NoError(t, repo.Label().Delete(ctx, actual.Id))

			_, err = repo.Label().Get(ctx, actual.Id)
			assert.ErrorIs(t, err, repository.ErrNotFound)

			err = repo.Label().Delete(ctx, actual.Id)
			assert.ErrorIs(t, err, repository.ErrNotFound)
		})
	}
}

func Test_Label_Validation(t *testing.T) {
	for _, dialect := range dbtest.Dialects(t) {
		t.Run(string(dialect), func(t *testing.T) {
			ctx := context.Background()
			repo := dbtest.Repository(t, dialect)

			_, err := repo.Label().Save(ctx, label.Label{})
			assert.ErrorIs(t, err, label.ErrInvalid)

			missing := sampleLabel("Missing")
			missing.Id = id.Random()

			saved, err := repo.Label().Save(ctx, missing)
			require.NoError(t, err)
			assert.Equal(t, missing, saved)

			read, err := repo.Label().Get(ctx, missing.Id)
			require.NoError(t, err)
			assert.Equal(t, missing, read)

			duplicate := sampleLabel("Duplicate")
			duplicate.Acronyms = optioner.Some([]string{"DUP", "DUP"})

			_, err = repo.Label().Save(ctx, duplicate)
			assert.ErrorIs(t, err, label.ErrInvalid)
		})
	}
}

func Test_Label_Save_Find(t *testing.T) {
	for _, dialect := range dbtest.Dialects(t) {
		t.Run(string(dialect), func(t *testing.T) {
			ctx := context.Background()
			repo := dbtest.Repository(t, dialect)

			first, err := repo.Label().Save(ctx, sampleLabel("Vendor"))
			require.NoError(t, err)

			first.Description = optioner.Some(description.Description("A supplier."))

			again, err := repo.Label().Save(ctx, first)
			require.NoError(t, err)
			assert.Equal(t, first, again)

			read, err := repo.Label().Get(ctx, first.Id)
			require.NoError(t, err)
			assert.Equal(t, first, read)

			nameQuery := query.String[string]()
			nameQuery.Build().Equals.Set("Vendor")

			found, err := repo.Label().Find(ctx, repository.LabelQuery{Name: nameQuery})
			require.NoError(t, err)
			require.Len(t, found, 1)
			assert.Equal(t, first, found[0])

			acronymQuery := query.String[string]()
			acronymQuery.Build().Equals.Set("TST")

			found, err = repo.Label().Find(ctx, repository.LabelQuery{Acronym: acronymQuery})
			require.NoError(t, err)
			assert.Len(t, found, 1)

			descriptionQuery := query.String[string]()
			descriptionQuery.Build().Contains.Set("supplier")

			found, err = repo.Label().Find(ctx, repository.LabelQuery{Description: descriptionQuery})
			require.NoError(t, err)
			assert.Len(t, found, 1)

			all, err := repo.Label().Find(ctx, repository.LabelQuery{})
			require.NoError(t, err)
			assert.Len(t, all, 1)
		})
	}
}

func Test_LoadLabels(t *testing.T) {
	for _, dialect := range dbtest.Dialects(t) {
		t.Run(string(dialect), func(t *testing.T) {
			ctx := context.Background()
			repo := dbtest.Repository(t, dialect)

			require.NoError(t, repo.Label().Load(ctx))

			all, err := repo.Label().Find(ctx, repository.LabelQuery{})
			require.NoError(t, err)
			assert.Len(t, all, len(label.LabelsData))

			require.NoError(t, repo.Label().Load(ctx))

			again, err := repo.Label().Find(ctx, repository.LabelQuery{})
			require.NoError(t, err)
			assert.Len(t, again, len(label.LabelsData))
		})
	}
}

func Test_Init_Idempotent(t *testing.T) {
	for _, dialect := range dbtest.Dialects(t) {
		t.Run(string(dialect), func(t *testing.T) {
			ctx := context.Background()
			repo := dbtest.Repository(t, dialect)

			assert.NoError(t, repo.Init(ctx))
			assert.NoError(t, repo.Init(ctx))
		})
	}
}

func Test_LabelGroup_Resolve(t *testing.T) {
	for _, dialect := range dbtest.Dialects(t) {
		t.Run(string(dialect), func(t *testing.T) {
			ctx := context.Background()
			repo := dbtest.Repository(t, dialect)

			customer, err := repo.Label().Save(ctx, sampleLabel("Customer"))
			require.NoError(t, err)

			vendor, err := repo.Label().Save(ctx, sampleLabel("Vendor"))
			require.NoError(t, err)

			group := label.LabelGroup{
				Name:     "Parties",
				Acronyms: optioner.Some([]string{"PARTY"}),
				Labels:   optioner.Some([]label.Label{customer, vendor}),
			}

			actual, err := repo.Label().LabelGroup().Save(ctx, group)
			require.NoError(t, err)

			read, err := repo.Label().LabelGroup().Get(ctx, actual.Id)
			require.NoError(t, err)
			assert.Equal(t, actual, read)

			updated := actual
			updated.Labels = optioner.Some([]label.Label{customer})

			_, err = repo.Label().LabelGroup().Save(ctx, updated)
			require.NoError(t, err)

			read, err = repo.Label().LabelGroup().Get(ctx, actual.Id)
			require.NoError(t, err)
			assert.Equal(t, updated, read)
		})
	}
}

func Test_LabelGroup_Validation(t *testing.T) {
	for _, dialect := range dbtest.Dialects(t) {
		t.Run(string(dialect), func(t *testing.T) {
			ctx := context.Background()
			repo := dbtest.Repository(t, dialect)

			customer, err := repo.Label().Save(ctx, sampleLabel("Customer"))
			require.NoError(t, err)

			missing := label.Label{Id: id.Random(), Name: "Missing"}
			group := label.LabelGroup{
				Name:   "Ghosts",
				Labels: optioner.Some([]label.Label{missing}),
			}

			_, err = repo.Label().LabelGroup().Save(ctx, group)
			assert.ErrorIs(t, err, repository.ErrNotFound)

			good := label.LabelGroup{
				Name:   "Parties",
				Labels: optioner.Some([]label.Label{customer, customer}),
			}

			_, err = repo.Label().LabelGroup().Save(ctx, good)
			assert.ErrorIs(t, err, label.ErrInvalidLabelGroup)
		})
	}
}

func Test_LabelGroup_Find(t *testing.T) {
	for _, dialect := range dbtest.Dialects(t) {
		t.Run(string(dialect), func(t *testing.T) {
			ctx := context.Background()
			repo := dbtest.Repository(t, dialect)

			customer, err := repo.Label().Save(ctx, sampleLabel("Customer"))
			require.NoError(t, err)

			first, err := repo.Label().LabelGroup().Save(ctx, label.LabelGroup{
				Name:   "Parties",
				Labels: optioner.Some([]label.Label{customer}),
			})
			require.NoError(t, err)

			second, err := repo.Label().LabelGroup().Save(ctx, label.LabelGroup{Name: "Places"})
			require.NoError(t, err)

			nameQuery := query.String[string]()
			nameQuery.Build().Equals.Set("Parties")

			found, err := repo.Label().LabelGroup().Find(ctx, repository.LabelGroupQuery{Name: nameQuery})
			require.NoError(t, err)
			require.Len(t, found, 1)
			assert.Equal(t, first, found[0])

			found, err = repo.Label().LabelGroup().Find(ctx, repository.LabelGroupQuery{
				Labels: optioner.Some([]id.ID{customer.Id}),
			})
			require.NoError(t, err)
			require.Len(t, found, 1)
			assert.Equal(t, first, found[0])

			all, err := repo.Label().LabelGroup().Find(ctx, repository.LabelGroupQuery{})
			require.NoError(t, err)
			assert.Len(t, all, 2)
			assert.Equal(t, []label.LabelGroup{first, second}, all)
		})
	}
}

func Test_LabelGroup_Delete_Cascades(t *testing.T) {
	for _, dialect := range dbtest.Dialects(t) {
		t.Run(string(dialect), func(t *testing.T) {
			ctx := context.Background()
			repo := dbtest.Repository(t, dialect)

			customer, err := repo.Label().Save(ctx, sampleLabel("Customer"))
			require.NoError(t, err)

			group, err := repo.Label().LabelGroup().Save(ctx, label.LabelGroup{
				Name:     "Parties",
				Acronyms: optioner.Some([]string{"PARTY"}),
				Labels:   optioner.Some([]label.Label{customer}),
			})
			require.NoError(t, err)

			require.NoError(t, repo.Label().LabelGroup().Delete(ctx, group.Id))

			_, err = repo.Label().LabelGroup().Get(ctx, group.Id)
			assert.ErrorIs(t, err, repository.ErrNotFound)

			err = repo.Label().LabelGroup().Delete(ctx, group.Id)
			assert.ErrorIs(t, err, repository.ErrNotFound)

			// The label is referenced by no group now, so it can go.
			require.NoError(t, repo.Label().Delete(ctx, customer.Id))
		})
	}
}

func Test_Repository_New(t *testing.T) {
	_, err := repository.New(nil, database.SQLite)
	assert.Error(t, err)

	db := dbtest.Open(t, database.SQLite)
	_, err = repository.New(db, database.Dialect("nope"))
	assert.Error(t, err)

	_, err = repository.New(db, database.SQLite)
	assert.NoError(t, err)
}

var _ = errors.Is
