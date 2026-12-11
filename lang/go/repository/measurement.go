package repository

// Source of truth: docs/adr/0004-repository-accessors-per-model.md

import (
	"context"
	"errors"
	"github.com/boundedinfinity/canonical-go/lang/go/resolve"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/id"
	"github.com/boundedinfinity/canonical-go/lang/go/database"
	"github.com/boundedinfinity/go-commoner/functional/optioner"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/measurement/length"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/measurement/mass"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/specification/ieee/ieee-260-1"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/specification/nist/nist-handbook-44"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/specification/ucum"
	uk "github.com/boundedinfinity/canonical-go/lang/go/canonical/specification/uk/uk-weights-and-measures-act-1985"
)

// lengthUnitRepository is the LengthUnit operations reachable through Repository.LengthUnit.
var _ resolve.Resolver[id.ID, length.LengthUnit] = (*lengthUnitRepository)(nil)

type lengthUnitRepository struct {
	store
}

// Save validates the model, assigns an ID when it is Nil, and writes the model
// under its ID, inserting the row when it is missing.
func (this *lengthUnitRepository) Save(ctx context.Context, value length.LengthUnit) (length.LengthUnit, error) {
	if value.Id.IsZero() {
		return this.insert(ctx, value)
	}

	saved, err := this.update(ctx, value)

	if errors.Is(err, ErrNotFound) {
		return this.insert(ctx, value)
	}

	return saved, err
}

func (this *lengthUnitRepository) insert(ctx context.Context, value length.LengthUnit) (length.LengthUnit, error) {
	if value.Id.IsZero() {
		value.Id = id.Random()
	}

	if err := value.Validate(); err != nil {
		return length.LengthUnit{}, err
	}

	err := this.withTx(ctx, func(q database.Querier) error {
		if err := this.requireRefs(ctx, q, value); err != nil {
			return err
		}

		return database.InsertLengthUnit(ctx, q, this.dialect, value)
	})

	if err != nil {
		return length.LengthUnit{}, err
	}

	return value, nil
}

func (this *lengthUnitRepository) update(ctx context.Context, value length.LengthUnit) (length.LengthUnit, error) {
	if value.Id.IsZero() {
		return length.LengthUnit{}, errInvalidIdFn("LengthUnit id is not assigned")
	}

	if err := value.Validate(); err != nil {
		return length.LengthUnit{}, err
	}

	err := this.withTx(ctx, func(q database.Querier) error {
		if err := this.requireRefs(ctx, q, value); err != nil {
			return err
		}

		return database.UpdateLengthUnit(ctx, q, this.dialect, value)
	})

	if errors.Is(err, database.ErrNotFound) {
		return length.LengthUnit{}, errNotFoundFn("LengthUnit %s", value.Id)
	}

	if err != nil {
		return length.LengthUnit{}, err
	}

	return value, nil
}

// Get reads a LengthUnit by ID, resolves its references, and validates the result.
func (this *lengthUnitRepository) Get(ctx context.Context, key id.ID) (length.LengthUnit, error) {
	return readLengthUnit(ctx, this.db, this.dialect, key)
}

// Delete deletes a LengthUnit by ID.
func (this *lengthUnitRepository) Delete(ctx context.Context, key id.ID) error {
	err := this.withTx(ctx, func(q database.Querier) error {
		return database.DeleteLengthUnit(ctx, q, this.dialect, key)
	})

	if errors.Is(err, database.ErrNotFound) {
		return errNotFoundFn("LengthUnit %s", key)
	}

	return err
}

// Resolve implements the length.Resolver interface.
func (this *lengthUnitRepository) Resolve(key id.ID) (length.LengthUnit, error) {
	return this.Get(context.Background(), key)
}

func (this *lengthUnitRepository) requireRefs(ctx context.Context, q database.Querier, value length.LengthUnit) error {
	if value.IEEE.Defined() {
		if _, err := database.GetIEEE2601(ctx, q, this.dialect, value.IEEE.Get().Id); err != nil {
			if errors.Is(err, database.ErrNotFound) {
				return errNotFoundFn("IEEE2601 %s", value.IEEE.Get().Id)
			}

			return err
		}
	}

	if value.NIST.Defined() {
		if _, err := database.GetNISTHandbook44(ctx, q, this.dialect, value.NIST.Get().Id); err != nil {
			if errors.Is(err, database.ErrNotFound) {
				return errNotFoundFn("NISTHandbook44 %s", value.NIST.Get().Id)
			}

			return err
		}
	}

	if value.UKWeightsAndMeasuresAct.Defined() {
		if _, err := database.GetUKWeightsAndMeasuresAct1985(ctx, q, this.dialect, value.UKWeightsAndMeasuresAct.Get().Id); err != nil {
			if errors.Is(err, database.ErrNotFound) {
				return errNotFoundFn("UKWeightsAndMeasuresAct1985 %s", value.UKWeightsAndMeasuresAct.Get().Id)
			}

			return err
		}
	}

	if value.UCUM.Defined() {
		if _, err := database.GetUCUM(ctx, q, this.dialect, value.UCUM.Get().Id); err != nil {
			if errors.Is(err, database.ErrNotFound) {
				return errNotFoundFn("UCUM %s", value.UCUM.Get().Id)
			}

			return err
		}
	}

	return nil
}

// readLengthUnit reads a LengthUnit by ID, resolves its references, and validates it.
func readLengthUnit(ctx context.Context, q database.Querier, d database.Dialect, key id.ID) (length.LengthUnit, error) {
	row, err := database.GetLengthUnit(ctx, q, d, key)

	if errors.Is(err, database.ErrNotFound) {
		return length.LengthUnit{}, errNotFoundFn("LengthUnit %s", key)
	}

	if err != nil {
		return length.LengthUnit{}, err
	}

	actual := length.LengthUnit{
		Id:                      row.Id,
		Name:                    row.Name,
		Description:             row.Description,
		IEEE:                    optioner.None[ieee_260_1.IEEE2601](),
		NIST:                    optioner.None[nist_handbook_44.NISTHandbook44](),
		UKWeightsAndMeasuresAct: optioner.None[uk.UKWeightsAndMeasuresAct1985](),
		UCUM:                    optioner.None[ucum.UCUM](),
	}

	if row.IEEEId.Defined() {
		ieeeValue, err := readIEEE2601(ctx, q, d, row.IEEEId.Get())

		if err != nil {
			return length.LengthUnit{}, err
		}

		actual.IEEE = optioner.Some(ieeeValue)
	}

	if row.NISTId.Defined() {
		nistValue, err := readNISTHandbook44(ctx, q, d, row.NISTId.Get())

		if err != nil {
			return length.LengthUnit{}, err
		}

		actual.NIST = optioner.Some(nistValue)
	}

	if row.UKWeightsAndMeasuresActId.Defined() {
		ukWeightsAndMeasuresActValue, err := readUKWeightsAndMeasuresAct1985(ctx, q, d, row.UKWeightsAndMeasuresActId.Get())

		if err != nil {
			return length.LengthUnit{}, err
		}

		actual.UKWeightsAndMeasuresAct = optioner.Some(ukWeightsAndMeasuresActValue)
	}

	if row.UCUMId.Defined() {
		ucumValue, err := readUCUM(ctx, q, d, row.UCUMId.Get())

		if err != nil {
			return length.LengthUnit{}, err
		}

		actual.UCUM = optioner.Some(ucumValue)
	}

	if err := actual.Validate(); err != nil {
		return length.LengthUnit{}, errInvalidStoredFn("LengthUnit %s: %w", key, err)
	}

	return actual, nil
}

// massUnitRepository is the MassUnit operations reachable through Repository.MassUnit.
var _ resolve.Resolver[id.ID, mass.MassUnit] = (*massUnitRepository)(nil)

type massUnitRepository struct {
	store
}

// Save validates the model, assigns an ID when it is Nil, and writes the model
// under its ID, inserting the row when it is missing.
func (this *massUnitRepository) Save(ctx context.Context, value mass.MassUnit) (mass.MassUnit, error) {
	if value.Id.IsZero() {
		return this.insert(ctx, value)
	}

	saved, err := this.update(ctx, value)

	if errors.Is(err, ErrNotFound) {
		return this.insert(ctx, value)
	}

	return saved, err
}

func (this *massUnitRepository) insert(ctx context.Context, value mass.MassUnit) (mass.MassUnit, error) {
	if value.Id.IsZero() {
		value.Id = id.Random()
	}

	if err := value.Validate(); err != nil {
		return mass.MassUnit{}, err
	}

	err := this.withTx(ctx, func(q database.Querier) error {
		if err := this.requireRefs(ctx, q, value); err != nil {
			return err
		}

		return database.InsertMassUnit(ctx, q, this.dialect, value)
	})

	if err != nil {
		return mass.MassUnit{}, err
	}

	return value, nil
}

func (this *massUnitRepository) update(ctx context.Context, value mass.MassUnit) (mass.MassUnit, error) {
	if value.Id.IsZero() {
		return mass.MassUnit{}, errInvalidIdFn("MassUnit id is not assigned")
	}

	if err := value.Validate(); err != nil {
		return mass.MassUnit{}, err
	}

	err := this.withTx(ctx, func(q database.Querier) error {
		if err := this.requireRefs(ctx, q, value); err != nil {
			return err
		}

		return database.UpdateMassUnit(ctx, q, this.dialect, value)
	})

	if errors.Is(err, database.ErrNotFound) {
		return mass.MassUnit{}, errNotFoundFn("MassUnit %s", value.Id)
	}

	if err != nil {
		return mass.MassUnit{}, err
	}

	return value, nil
}

// Get reads a MassUnit by ID, resolves its references, and validates the result.
func (this *massUnitRepository) Get(ctx context.Context, key id.ID) (mass.MassUnit, error) {
	return readMassUnit(ctx, this.db, this.dialect, key)
}

// Delete deletes a MassUnit by ID.
func (this *massUnitRepository) Delete(ctx context.Context, key id.ID) error {
	err := this.withTx(ctx, func(q database.Querier) error {
		return database.DeleteMassUnit(ctx, q, this.dialect, key)
	})

	if errors.Is(err, database.ErrNotFound) {
		return errNotFoundFn("MassUnit %s", key)
	}

	return err
}

// Resolve implements the mass.Resolver interface.
func (this *massUnitRepository) Resolve(key id.ID) (mass.MassUnit, error) {
	return this.Get(context.Background(), key)
}

func (this *massUnitRepository) requireRefs(ctx context.Context, q database.Querier, value mass.MassUnit) error {
	if value.IEEE.Defined() {
		if _, err := database.GetIEEE2601(ctx, q, this.dialect, value.IEEE.Get().Id); err != nil {
			if errors.Is(err, database.ErrNotFound) {
				return errNotFoundFn("IEEE2601 %s", value.IEEE.Get().Id)
			}

			return err
		}
	}

	if value.NIST.Defined() {
		if _, err := database.GetNISTHandbook44(ctx, q, this.dialect, value.NIST.Get().Id); err != nil {
			if errors.Is(err, database.ErrNotFound) {
				return errNotFoundFn("NISTHandbook44 %s", value.NIST.Get().Id)
			}

			return err
		}
	}

	if value.UKWeightsAndMeasuresAct.Defined() {
		if _, err := database.GetUKWeightsAndMeasuresAct1985(ctx, q, this.dialect, value.UKWeightsAndMeasuresAct.Get().Id); err != nil {
			if errors.Is(err, database.ErrNotFound) {
				return errNotFoundFn("UKWeightsAndMeasuresAct1985 %s", value.UKWeightsAndMeasuresAct.Get().Id)
			}

			return err
		}
	}

	if value.UCUM.Defined() {
		if _, err := database.GetUCUM(ctx, q, this.dialect, value.UCUM.Get().Id); err != nil {
			if errors.Is(err, database.ErrNotFound) {
				return errNotFoundFn("UCUM %s", value.UCUM.Get().Id)
			}

			return err
		}
	}

	return nil
}

// readMassUnit reads a MassUnit by ID, resolves its references, and validates it.
func readMassUnit(ctx context.Context, q database.Querier, d database.Dialect, key id.ID) (mass.MassUnit, error) {
	row, err := database.GetMassUnit(ctx, q, d, key)

	if errors.Is(err, database.ErrNotFound) {
		return mass.MassUnit{}, errNotFoundFn("MassUnit %s", key)
	}

	if err != nil {
		return mass.MassUnit{}, err
	}

	actual := mass.MassUnit{
		Id:                      row.Id,
		Name:                    row.Name,
		Description:             row.Description,
		IEEE:                    optioner.None[ieee_260_1.IEEE2601](),
		NIST:                    optioner.None[nist_handbook_44.NISTHandbook44](),
		UKWeightsAndMeasuresAct: optioner.None[uk.UKWeightsAndMeasuresAct1985](),
		UCUM:                    optioner.None[ucum.UCUM](),
	}

	if row.IEEEId.Defined() {
		ieeeValue, err := readIEEE2601(ctx, q, d, row.IEEEId.Get())

		if err != nil {
			return mass.MassUnit{}, err
		}

		actual.IEEE = optioner.Some(ieeeValue)
	}

	if row.NISTId.Defined() {
		nistValue, err := readNISTHandbook44(ctx, q, d, row.NISTId.Get())

		if err != nil {
			return mass.MassUnit{}, err
		}

		actual.NIST = optioner.Some(nistValue)
	}

	if row.UKWeightsAndMeasuresActId.Defined() {
		ukWeightsAndMeasuresActValue, err := readUKWeightsAndMeasuresAct1985(ctx, q, d, row.UKWeightsAndMeasuresActId.Get())

		if err != nil {
			return mass.MassUnit{}, err
		}

		actual.UKWeightsAndMeasuresAct = optioner.Some(ukWeightsAndMeasuresActValue)
	}

	if row.UCUMId.Defined() {
		ucumValue, err := readUCUM(ctx, q, d, row.UCUMId.Get())

		if err != nil {
			return mass.MassUnit{}, err
		}

		actual.UCUM = optioner.Some(ucumValue)
	}

	if err := actual.Validate(); err != nil {
		return mass.MassUnit{}, errInvalidStoredFn("MassUnit %s: %w", key, err)
	}

	return actual, nil
}
