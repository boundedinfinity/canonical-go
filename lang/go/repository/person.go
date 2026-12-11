package repository

// Source of truth: docs/adr/0004-repository-accessors-per-model.md

import (
	"context"
	"errors"
	"github.com/boundedinfinity/canonical-go/lang/go/resolve"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/id"
	"github.com/boundedinfinity/canonical-go/lang/go/database"
	"github.com/boundedinfinity/go-commoner/functional/optioner"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/person"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/specification/cdc/cdc-race-and-ethnicity"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/specification/hl7/hl7-administrative-gender"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/specification/iso/iso-iec-5218"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/specification/omb/omb-spd-15"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/specification/uk/ons-ethnic-group-2021"
)

// sexRepository is the Sex operations reachable through Repository.Sex.
var _ resolve.Resolver[id.ID, person.Sex] = (*sexRepository)(nil)

type sexRepository struct {
	store
}

// Save validates the model, assigns an ID when it is Nil, and writes the model
// under its ID, inserting the row when it is missing.
func (this *sexRepository) Save(ctx context.Context, value person.Sex) (person.Sex, error) {
	if value.Id.IsZero() {
		return this.insert(ctx, value)
	}

	saved, err := this.update(ctx, value)

	if errors.Is(err, ErrNotFound) {
		return this.insert(ctx, value)
	}

	return saved, err
}

func (this *sexRepository) insert(ctx context.Context, value person.Sex) (person.Sex, error) {
	if value.Id.IsZero() {
		value.Id = id.Random()
	}

	if err := value.Validate(); err != nil {
		return person.Sex{}, err
	}

	err := this.withTx(ctx, func(q database.Querier) error {
		if err := this.requireRefs(ctx, q, value); err != nil {
			return err
		}

		return database.InsertSex(ctx, q, this.dialect, value)
	})

	if err != nil {
		return person.Sex{}, err
	}

	return value, nil
}

func (this *sexRepository) update(ctx context.Context, value person.Sex) (person.Sex, error) {
	if value.Id.IsZero() {
		return person.Sex{}, errInvalidIdFn("Sex id is not assigned")
	}

	if err := value.Validate(); err != nil {
		return person.Sex{}, err
	}

	err := this.withTx(ctx, func(q database.Querier) error {
		if err := this.requireRefs(ctx, q, value); err != nil {
			return err
		}

		return database.UpdateSex(ctx, q, this.dialect, value)
	})

	if errors.Is(err, database.ErrNotFound) {
		return person.Sex{}, errNotFoundFn("Sex %s", value.Id)
	}

	if err != nil {
		return person.Sex{}, err
	}

	return value, nil
}

// Get reads a Sex by ID, resolves its references, and validates the result.
func (this *sexRepository) Get(ctx context.Context, key id.ID) (person.Sex, error) {
	return readSex(ctx, this.db, this.dialect, key)
}

// Delete deletes a Sex by ID.
func (this *sexRepository) Delete(ctx context.Context, key id.ID) error {
	err := this.withTx(ctx, func(q database.Querier) error {
		return database.DeleteSex(ctx, q, this.dialect, key)
	})

	if errors.Is(err, database.ErrNotFound) {
		return errNotFoundFn("Sex %s", key)
	}

	return err
}

// Resolve implements the person.Resolver interface.
func (this *sexRepository) Resolve(key id.ID) (person.Sex, error) {
	return this.Get(context.Background(), key)
}

func (this *sexRepository) requireRefs(ctx context.Context, q database.Querier, value person.Sex) error {
	if value.ISOIEC5218.Defined() {
		if _, err := database.GetISOIEC5218(ctx, q, this.dialect, value.ISOIEC5218.Get().Id); err != nil {
			if errors.Is(err, database.ErrNotFound) {
				return errNotFoundFn("ISOIEC5218 %s", value.ISOIEC5218.Get().Id)
			}

			return err
		}
	}

	if value.HL7AdministrativeGender.Defined() {
		if _, err := database.GetHL7AdministrativeGender(ctx, q, this.dialect, value.HL7AdministrativeGender.Get().Id); err != nil {
			if errors.Is(err, database.ErrNotFound) {
				return errNotFoundFn("HL7AdministrativeGender %s", value.HL7AdministrativeGender.Get().Id)
			}

			return err
		}
	}

	return nil
}

// readSex reads a Sex by ID, resolves its references, and validates it.
func readSex(ctx context.Context, q database.Querier, d database.Dialect, key id.ID) (person.Sex, error) {
	row, err := database.GetSex(ctx, q, d, key)

	if errors.Is(err, database.ErrNotFound) {
		return person.Sex{}, errNotFoundFn("Sex %s", key)
	}

	if err != nil {
		return person.Sex{}, err
	}

	actual := person.Sex{
		Id:                      row.Id,
		Name:                    row.Name,
		Description:             row.Description,
		ISOIEC5218:              optioner.None[iso_iec_5218.ISOIEC5218](),
		HL7AdministrativeGender: optioner.None[hl7_administrative_gender.HL7AdministrativeGender](),
	}

	if row.ISOIEC5218Id.Defined() {
		isoIEC5218Value, err := readISOIEC5218(ctx, q, d, row.ISOIEC5218Id.Get())

		if err != nil {
			return person.Sex{}, err
		}

		actual.ISOIEC5218 = optioner.Some(isoIEC5218Value)
	}

	if row.HL7AdministrativeGenderId.Defined() {
		hl7AdministrativeGenderValue, err := readHL7AdministrativeGender(ctx, q, d, row.HL7AdministrativeGenderId.Get())

		if err != nil {
			return person.Sex{}, err
		}

		actual.HL7AdministrativeGender = optioner.Some(hl7AdministrativeGenderValue)
	}

	if err := actual.Validate(); err != nil {
		return person.Sex{}, errInvalidStoredFn("Sex %s: %w", key, err)
	}

	return actual, nil
}

// ethnicityRepository is the Ethnicity operations reachable through Repository.Ethnicity.
var _ resolve.Resolver[id.ID, person.Ethnicity] = (*ethnicityRepository)(nil)

type ethnicityRepository struct {
	store
}

// Save validates the model, assigns an ID when it is Nil, and writes the model
// under its ID, inserting the row when it is missing.
func (this *ethnicityRepository) Save(ctx context.Context, value person.Ethnicity) (person.Ethnicity, error) {
	if value.Id.IsZero() {
		return this.insert(ctx, value)
	}

	saved, err := this.update(ctx, value)

	if errors.Is(err, ErrNotFound) {
		return this.insert(ctx, value)
	}

	return saved, err
}

func (this *ethnicityRepository) insert(ctx context.Context, value person.Ethnicity) (person.Ethnicity, error) {
	if value.Id.IsZero() {
		value.Id = id.Random()
	}

	if err := value.Validate(); err != nil {
		return person.Ethnicity{}, err
	}

	err := this.withTx(ctx, func(q database.Querier) error {
		if err := this.requireRefs(ctx, q, value); err != nil {
			return err
		}

		return database.InsertEthnicity(ctx, q, this.dialect, value)
	})

	if err != nil {
		return person.Ethnicity{}, err
	}

	return value, nil
}

func (this *ethnicityRepository) update(ctx context.Context, value person.Ethnicity) (person.Ethnicity, error) {
	if value.Id.IsZero() {
		return person.Ethnicity{}, errInvalidIdFn("Ethnicity id is not assigned")
	}

	if err := value.Validate(); err != nil {
		return person.Ethnicity{}, err
	}

	err := this.withTx(ctx, func(q database.Querier) error {
		if err := this.requireRefs(ctx, q, value); err != nil {
			return err
		}

		return database.UpdateEthnicity(ctx, q, this.dialect, value)
	})

	if errors.Is(err, database.ErrNotFound) {
		return person.Ethnicity{}, errNotFoundFn("Ethnicity %s", value.Id)
	}

	if err != nil {
		return person.Ethnicity{}, err
	}

	return value, nil
}

// Get reads a Ethnicity by ID, resolves its references, and validates the result.
func (this *ethnicityRepository) Get(ctx context.Context, key id.ID) (person.Ethnicity, error) {
	return readEthnicity(ctx, this.db, this.dialect, key)
}

// Delete deletes a Ethnicity by ID.
func (this *ethnicityRepository) Delete(ctx context.Context, key id.ID) error {
	err := this.withTx(ctx, func(q database.Querier) error {
		return database.DeleteEthnicity(ctx, q, this.dialect, key)
	})

	if errors.Is(err, database.ErrNotFound) {
		return errNotFoundFn("Ethnicity %s", key)
	}

	return err
}

// Resolve implements the person.Resolver interface.
func (this *ethnicityRepository) Resolve(key id.ID) (person.Ethnicity, error) {
	return this.Get(context.Background(), key)
}

func (this *ethnicityRepository) requireRefs(ctx context.Context, q database.Querier, value person.Ethnicity) error {
	if value.OMBSPD15.Defined() {
		if _, err := database.GetOMBSPD15(ctx, q, this.dialect, value.OMBSPD15.Get().Id); err != nil {
			if errors.Is(err, database.ErrNotFound) {
				return errNotFoundFn("OMBSPD15 %s", value.OMBSPD15.Get().Id)
			}

			return err
		}
	}

	if value.CDCRaceAndEthnicity.Defined() {
		if _, err := database.GetCDCRaceAndEthnicity(ctx, q, this.dialect, value.CDCRaceAndEthnicity.Get().Id); err != nil {
			if errors.Is(err, database.ErrNotFound) {
				return errNotFoundFn("CDCRaceAndEthnicity %s", value.CDCRaceAndEthnicity.Get().Id)
			}

			return err
		}
	}

	if value.ONSEthnicGroup2021.Defined() {
		if _, err := database.GetONSEthnicGroup2021(ctx, q, this.dialect, value.ONSEthnicGroup2021.Get().Id); err != nil {
			if errors.Is(err, database.ErrNotFound) {
				return errNotFoundFn("ONSEthnicGroup2021 %s", value.ONSEthnicGroup2021.Get().Id)
			}

			return err
		}
	}

	return nil
}

// readEthnicity reads a Ethnicity by ID, resolves its references, and validates it.
func readEthnicity(ctx context.Context, q database.Querier, d database.Dialect, key id.ID) (person.Ethnicity, error) {
	row, err := database.GetEthnicity(ctx, q, d, key)

	if errors.Is(err, database.ErrNotFound) {
		return person.Ethnicity{}, errNotFoundFn("Ethnicity %s", key)
	}

	if err != nil {
		return person.Ethnicity{}, err
	}

	actual := person.Ethnicity{
		Id:                  row.Id,
		Name:                row.Name,
		Description:         row.Description,
		OMBSPD15:            optioner.None[omb_spd_15.OMBSPD15](),
		CDCRaceAndEthnicity: optioner.None[cdc_race_and_ethnicity.CDCRaceAndEthnicity](),
		ONSEthnicGroup2021:  optioner.None[ons_ethnic_group_2021.ONSEthnicGroup2021](),
	}

	if row.OMBSPD15Id.Defined() {
		ombSPD15Value, err := readOMBSPD15(ctx, q, d, row.OMBSPD15Id.Get())

		if err != nil {
			return person.Ethnicity{}, err
		}

		actual.OMBSPD15 = optioner.Some(ombSPD15Value)
	}

	if row.CDCRaceAndEthnicityId.Defined() {
		cdcRaceAndEthnicityValue, err := readCDCRaceAndEthnicity(ctx, q, d, row.CDCRaceAndEthnicityId.Get())

		if err != nil {
			return person.Ethnicity{}, err
		}

		actual.CDCRaceAndEthnicity = optioner.Some(cdcRaceAndEthnicityValue)
	}

	if row.ONSEthnicGroup2021Id.Defined() {
		onsEthnicGroup2021Value, err := readONSEthnicGroup2021(ctx, q, d, row.ONSEthnicGroup2021Id.Get())

		if err != nil {
			return person.Ethnicity{}, err
		}

		actual.ONSEthnicGroup2021 = optioner.Some(onsEthnicGroup2021Value)
	}

	if err := actual.Validate(); err != nil {
		return person.Ethnicity{}, errInvalidStoredFn("Ethnicity %s: %w", key, err)
	}

	return actual, nil
}
