package repository

// Source of truth: docs/adr/0004-repository-accessors-per-model.md
import (
	"context"
	"errors"
	"github.com/boundedinfinity/canonical-go/lang/go/resolve"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/id"
	cdc_race_and_ethnicity "github.com/boundedinfinity/canonical-go/lang/go/canonical/specification/cdc/cdc-race-and-ethnicity"
	country_code "github.com/boundedinfinity/canonical-go/lang/go/canonical/specification/commonwealth-sport/country-code"
	hl7_administrative_gender "github.com/boundedinfinity/canonical-go/lang/go/canonical/specification/hl7/hl7-administrative-gender"
	hl7_language "github.com/boundedinfinity/canonical-go/lang/go/canonical/specification/hl7/hl7-language"
	ieee_260_1 "github.com/boundedinfinity/canonical-go/lang/go/canonical/specification/ieee/ieee-260-1"
	iso_3166 "github.com/boundedinfinity/canonical-go/lang/go/canonical/specification/iso/iso-3166"
	iso_639 "github.com/boundedinfinity/canonical-go/lang/go/canonical/specification/iso/iso-639"
	iso_iec_5218 "github.com/boundedinfinity/canonical-go/lang/go/canonical/specification/iso/iso-iec-5218"
	nist_handbook_44 "github.com/boundedinfinity/canonical-go/lang/go/canonical/specification/nist/nist-handbook-44"
	omb_spd_15 "github.com/boundedinfinity/canonical-go/lang/go/canonical/specification/omb/omb-spd-15"
	ucum "github.com/boundedinfinity/canonical-go/lang/go/canonical/specification/ucum"
	ons_ethnic_group_2021 "github.com/boundedinfinity/canonical-go/lang/go/canonical/specification/uk/ons-ethnic-group-2021"
	uk "github.com/boundedinfinity/canonical-go/lang/go/canonical/specification/uk/uk-weights-and-measures-act-1985"
	"github.com/boundedinfinity/canonical-go/lang/go/database"
)

// hl7AdministrativeGenderRepository is the HL7AdministrativeGender operations reachable through Repository.HL7AdministrativeGender.
var _ resolve.Resolver[id.ID, hl7_administrative_gender.HL7AdministrativeGender] = (*hl7AdministrativeGenderRepository)(nil)

type hl7AdministrativeGenderRepository struct {
	store
}

// Save validates the model, assigns an ID when it is Nil, and writes the model
// under its ID, inserting the row when it is missing.
func (this *hl7AdministrativeGenderRepository) Save(ctx context.Context, value hl7_administrative_gender.HL7AdministrativeGender) (hl7_administrative_gender.HL7AdministrativeGender, error) {
	if value.Id.IsZero() {
		return this.insert(ctx, value)
	}

	saved, err := this.update(ctx, value)

	if errors.Is(err, ErrNotFound) {
		return this.insert(ctx, value)
	}

	return saved, err
}

func (this *hl7AdministrativeGenderRepository) insert(ctx context.Context, value hl7_administrative_gender.HL7AdministrativeGender) (hl7_administrative_gender.HL7AdministrativeGender, error) {
	if value.Id.IsZero() {
		value.Id = id.Random()
	}

	if err := value.Validate(); err != nil {
		return hl7_administrative_gender.HL7AdministrativeGender{}, err
	}

	err := this.withTx(ctx, func(q database.Querier) error {
		return database.InsertHL7AdministrativeGender(ctx, q, this.dialect, value)
	})

	if err != nil {
		return hl7_administrative_gender.HL7AdministrativeGender{}, err
	}

	return value, nil
}

func (this *hl7AdministrativeGenderRepository) update(ctx context.Context, value hl7_administrative_gender.HL7AdministrativeGender) (hl7_administrative_gender.HL7AdministrativeGender, error) {
	if value.Id.IsZero() {
		return hl7_administrative_gender.HL7AdministrativeGender{}, errInvalidIdFn("HL7AdministrativeGender id is not assigned")
	}

	if err := value.Validate(); err != nil {
		return hl7_administrative_gender.HL7AdministrativeGender{}, err
	}

	err := this.withTx(ctx, func(q database.Querier) error {
		return database.UpdateHL7AdministrativeGender(ctx, q, this.dialect, value)
	})

	if errors.Is(err, database.ErrNotFound) {
		return hl7_administrative_gender.HL7AdministrativeGender{}, errNotFoundFn("HL7AdministrativeGender %s", value.Id)
	}

	if err != nil {
		return hl7_administrative_gender.HL7AdministrativeGender{}, err
	}

	return value, nil
}

// Get reads a HL7AdministrativeGender by ID and validates it.
func (this *hl7AdministrativeGenderRepository) Get(ctx context.Context, key id.ID) (hl7_administrative_gender.HL7AdministrativeGender, error) {
	return readHL7AdministrativeGender(ctx, this.db, this.dialect, key)
}

// Delete deletes a HL7AdministrativeGender by ID.
func (this *hl7AdministrativeGenderRepository) Delete(ctx context.Context, key id.ID) error {
	err := this.withTx(ctx, func(q database.Querier) error {
		return database.DeleteHL7AdministrativeGender(ctx, q, this.dialect, key)
	})

	if errors.Is(err, database.ErrNotFound) {
		return errNotFoundFn("HL7AdministrativeGender %s", key)
	}

	return err
}

// Resolve implements the hl7_administrative_gender.Resolver interface.
func (this *hl7AdministrativeGenderRepository) Resolve(key id.ID) (hl7_administrative_gender.HL7AdministrativeGender, error) {
	return this.Get(context.Background(), key)
}

// readHL7AdministrativeGender reads a HL7AdministrativeGender by ID and validates it. It is the lookup every namespace
// uses to resolve a HL7AdministrativeGender reference.
func readHL7AdministrativeGender(ctx context.Context, q database.Querier, d database.Dialect, key id.ID) (hl7_administrative_gender.HL7AdministrativeGender, error) {
	value, err := database.GetHL7AdministrativeGender(ctx, q, d, key)

	if errors.Is(err, database.ErrNotFound) {
		return hl7_administrative_gender.HL7AdministrativeGender{}, errNotFoundFn("HL7AdministrativeGender %s", key)
	}

	if err != nil {
		return hl7_administrative_gender.HL7AdministrativeGender{}, err
	}

	if err := value.Validate(); err != nil {
		return hl7_administrative_gender.HL7AdministrativeGender{}, errInvalidStoredFn("HL7AdministrativeGender %s: %w", key, err)
	}

	return value, nil
}

// hl7LanguageRepository is the HL7Language operations reachable through Repository.HL7Language.
var _ resolve.Resolver[id.ID, hl7_language.HL7Language] = (*hl7LanguageRepository)(nil)

type hl7LanguageRepository struct {
	store
}

// Save validates the model, assigns an ID when it is Nil, and writes the model
// under its ID, inserting the row when it is missing.
func (this *hl7LanguageRepository) Save(ctx context.Context, value hl7_language.HL7Language) (hl7_language.HL7Language, error) {
	if value.Id.IsZero() {
		return this.insert(ctx, value)
	}

	saved, err := this.update(ctx, value)

	if errors.Is(err, ErrNotFound) {
		return this.insert(ctx, value)
	}

	return saved, err
}

func (this *hl7LanguageRepository) insert(ctx context.Context, value hl7_language.HL7Language) (hl7_language.HL7Language, error) {
	if value.Id.IsZero() {
		value.Id = id.Random()
	}

	if err := value.Validate(); err != nil {
		return hl7_language.HL7Language{}, err
	}

	err := this.withTx(ctx, func(q database.Querier) error {
		return database.InsertHL7Language(ctx, q, this.dialect, value)
	})

	if err != nil {
		return hl7_language.HL7Language{}, err
	}

	return value, nil
}

func (this *hl7LanguageRepository) update(ctx context.Context, value hl7_language.HL7Language) (hl7_language.HL7Language, error) {
	if value.Id.IsZero() {
		return hl7_language.HL7Language{}, errInvalidIdFn("HL7Language id is not assigned")
	}

	if err := value.Validate(); err != nil {
		return hl7_language.HL7Language{}, err
	}

	err := this.withTx(ctx, func(q database.Querier) error {
		return database.UpdateHL7Language(ctx, q, this.dialect, value)
	})

	if errors.Is(err, database.ErrNotFound) {
		return hl7_language.HL7Language{}, errNotFoundFn("HL7Language %s", value.Id)
	}

	if err != nil {
		return hl7_language.HL7Language{}, err
	}

	return value, nil
}

// Get reads a HL7Language by ID and validates it.
func (this *hl7LanguageRepository) Get(ctx context.Context, key id.ID) (hl7_language.HL7Language, error) {
	return readHL7Language(ctx, this.db, this.dialect, key)
}

// Delete deletes a HL7Language by ID.
func (this *hl7LanguageRepository) Delete(ctx context.Context, key id.ID) error {
	err := this.withTx(ctx, func(q database.Querier) error {
		return database.DeleteHL7Language(ctx, q, this.dialect, key)
	})

	if errors.Is(err, database.ErrNotFound) {
		return errNotFoundFn("HL7Language %s", key)
	}

	return err
}

// Resolve implements the hl7_language.Resolver interface.
func (this *hl7LanguageRepository) Resolve(key id.ID) (hl7_language.HL7Language, error) {
	return this.Get(context.Background(), key)
}

// readHL7Language reads a HL7Language by ID and validates it. It is the lookup every namespace
// uses to resolve a HL7Language reference.
func readHL7Language(ctx context.Context, q database.Querier, d database.Dialect, key id.ID) (hl7_language.HL7Language, error) {
	value, err := database.GetHL7Language(ctx, q, d, key)

	if errors.Is(err, database.ErrNotFound) {
		return hl7_language.HL7Language{}, errNotFoundFn("HL7Language %s", key)
	}

	if err != nil {
		return hl7_language.HL7Language{}, err
	}

	if err := value.Validate(); err != nil {
		return hl7_language.HL7Language{}, errInvalidStoredFn("HL7Language %s: %w", key, err)
	}

	return value, nil
}

// isoIEC5218Repository is the ISOIEC5218 operations reachable through Repository.ISOIEC5218.
var _ resolve.Resolver[id.ID, iso_iec_5218.ISOIEC5218] = (*isoIEC5218Repository)(nil)

type isoIEC5218Repository struct {
	store
}

// Save validates the model, assigns an ID when it is Nil, and writes the model
// under its ID, inserting the row when it is missing.
func (this *isoIEC5218Repository) Save(ctx context.Context, value iso_iec_5218.ISOIEC5218) (iso_iec_5218.ISOIEC5218, error) {
	if value.Id.IsZero() {
		return this.insert(ctx, value)
	}

	saved, err := this.update(ctx, value)

	if errors.Is(err, ErrNotFound) {
		return this.insert(ctx, value)
	}

	return saved, err
}

func (this *isoIEC5218Repository) insert(ctx context.Context, value iso_iec_5218.ISOIEC5218) (iso_iec_5218.ISOIEC5218, error) {
	if value.Id.IsZero() {
		value.Id = id.Random()
	}

	if err := value.Validate(); err != nil {
		return iso_iec_5218.ISOIEC5218{}, err
	}

	err := this.withTx(ctx, func(q database.Querier) error {
		return database.InsertISOIEC5218(ctx, q, this.dialect, value)
	})

	if err != nil {
		return iso_iec_5218.ISOIEC5218{}, err
	}

	return value, nil
}

func (this *isoIEC5218Repository) update(ctx context.Context, value iso_iec_5218.ISOIEC5218) (iso_iec_5218.ISOIEC5218, error) {
	if value.Id.IsZero() {
		return iso_iec_5218.ISOIEC5218{}, errInvalidIdFn("ISOIEC5218 id is not assigned")
	}

	if err := value.Validate(); err != nil {
		return iso_iec_5218.ISOIEC5218{}, err
	}

	err := this.withTx(ctx, func(q database.Querier) error {
		return database.UpdateISOIEC5218(ctx, q, this.dialect, value)
	})

	if errors.Is(err, database.ErrNotFound) {
		return iso_iec_5218.ISOIEC5218{}, errNotFoundFn("ISOIEC5218 %s", value.Id)
	}

	if err != nil {
		return iso_iec_5218.ISOIEC5218{}, err
	}

	return value, nil
}

// Get reads a ISOIEC5218 by ID and validates it.
func (this *isoIEC5218Repository) Get(ctx context.Context, key id.ID) (iso_iec_5218.ISOIEC5218, error) {
	return readISOIEC5218(ctx, this.db, this.dialect, key)
}

// Delete deletes a ISOIEC5218 by ID.
func (this *isoIEC5218Repository) Delete(ctx context.Context, key id.ID) error {
	err := this.withTx(ctx, func(q database.Querier) error {
		return database.DeleteISOIEC5218(ctx, q, this.dialect, key)
	})

	if errors.Is(err, database.ErrNotFound) {
		return errNotFoundFn("ISOIEC5218 %s", key)
	}

	return err
}

// Resolve implements the iso_iec_5218.Resolver interface.
func (this *isoIEC5218Repository) Resolve(key id.ID) (iso_iec_5218.ISOIEC5218, error) {
	return this.Get(context.Background(), key)
}

// readISOIEC5218 reads a ISOIEC5218 by ID and validates it. It is the lookup every namespace
// uses to resolve a ISOIEC5218 reference.
func readISOIEC5218(ctx context.Context, q database.Querier, d database.Dialect, key id.ID) (iso_iec_5218.ISOIEC5218, error) {
	value, err := database.GetISOIEC5218(ctx, q, d, key)

	if errors.Is(err, database.ErrNotFound) {
		return iso_iec_5218.ISOIEC5218{}, errNotFoundFn("ISOIEC5218 %s", key)
	}

	if err != nil {
		return iso_iec_5218.ISOIEC5218{}, err
	}

	if err := value.Validate(); err != nil {
		return iso_iec_5218.ISOIEC5218{}, errInvalidStoredFn("ISOIEC5218 %s: %w", key, err)
	}

	return value, nil
}

// iso639Repository is the ISO639 operations reachable through Repository.ISO639.
var _ resolve.Resolver[id.ID, iso_639.ISO639] = (*iso639Repository)(nil)

type iso639Repository struct {
	store
}

// Save validates the model, assigns an ID when it is Nil, and writes the model
// under its ID, inserting the row when it is missing.
func (this *iso639Repository) Save(ctx context.Context, value iso_639.ISO639) (iso_639.ISO639, error) {
	if value.Id.IsZero() {
		return this.insert(ctx, value)
	}

	saved, err := this.update(ctx, value)

	if errors.Is(err, ErrNotFound) {
		return this.insert(ctx, value)
	}

	return saved, err
}

func (this *iso639Repository) insert(ctx context.Context, value iso_639.ISO639) (iso_639.ISO639, error) {
	if value.Id.IsZero() {
		value.Id = id.Random()
	}

	if err := value.Validate(); err != nil {
		return iso_639.ISO639{}, err
	}

	err := this.withTx(ctx, func(q database.Querier) error {
		return database.InsertISO639(ctx, q, this.dialect, value)
	})

	if err != nil {
		return iso_639.ISO639{}, err
	}

	return value, nil
}

func (this *iso639Repository) update(ctx context.Context, value iso_639.ISO639) (iso_639.ISO639, error) {
	if value.Id.IsZero() {
		return iso_639.ISO639{}, errInvalidIdFn("ISO639 id is not assigned")
	}

	if err := value.Validate(); err != nil {
		return iso_639.ISO639{}, err
	}

	err := this.withTx(ctx, func(q database.Querier) error {
		return database.UpdateISO639(ctx, q, this.dialect, value)
	})

	if errors.Is(err, database.ErrNotFound) {
		return iso_639.ISO639{}, errNotFoundFn("ISO639 %s", value.Id)
	}

	if err != nil {
		return iso_639.ISO639{}, err
	}

	return value, nil
}

// Get reads a ISO639 by ID and validates it.
func (this *iso639Repository) Get(ctx context.Context, key id.ID) (iso_639.ISO639, error) {
	return readISO639(ctx, this.db, this.dialect, key)
}

// Delete deletes a ISO639 by ID.
func (this *iso639Repository) Delete(ctx context.Context, key id.ID) error {
	err := this.withTx(ctx, func(q database.Querier) error {
		return database.DeleteISO639(ctx, q, this.dialect, key)
	})

	if errors.Is(err, database.ErrNotFound) {
		return errNotFoundFn("ISO639 %s", key)
	}

	return err
}

// Resolve implements the iso_639.Resolver interface.
func (this *iso639Repository) Resolve(key id.ID) (iso_639.ISO639, error) {
	return this.Get(context.Background(), key)
}

// readISO639 reads a ISO639 by ID and validates it. It is the lookup every namespace
// uses to resolve a ISO639 reference.
func readISO639(ctx context.Context, q database.Querier, d database.Dialect, key id.ID) (iso_639.ISO639, error) {
	value, err := database.GetISO639(ctx, q, d, key)

	if errors.Is(err, database.ErrNotFound) {
		return iso_639.ISO639{}, errNotFoundFn("ISO639 %s", key)
	}

	if err != nil {
		return iso_639.ISO639{}, err
	}

	if err := value.Validate(); err != nil {
		return iso_639.ISO639{}, errInvalidStoredFn("ISO639 %s: %w", key, err)
	}

	return value, nil
}

// iso3166Repository is the ISO3166 operations reachable through Repository.ISO3166.
var _ resolve.Resolver[id.ID, iso_3166.ISO3166] = (*iso3166Repository)(nil)

type iso3166Repository struct {
	store
}

// Save validates the model, assigns an ID when it is Nil, and writes the model
// under its ID, inserting the row when it is missing.
func (this *iso3166Repository) Save(ctx context.Context, value iso_3166.ISO3166) (iso_3166.ISO3166, error) {
	if value.Id.IsZero() {
		return this.insert(ctx, value)
	}

	saved, err := this.update(ctx, value)

	if errors.Is(err, ErrNotFound) {
		return this.insert(ctx, value)
	}

	return saved, err
}

func (this *iso3166Repository) insert(ctx context.Context, value iso_3166.ISO3166) (iso_3166.ISO3166, error) {
	if value.Id.IsZero() {
		value.Id = id.Random()
	}

	if err := value.Validate(); err != nil {
		return iso_3166.ISO3166{}, err
	}

	err := this.withTx(ctx, func(q database.Querier) error {
		return database.InsertISO3166(ctx, q, this.dialect, value)
	})

	if err != nil {
		return iso_3166.ISO3166{}, err
	}

	return value, nil
}

func (this *iso3166Repository) update(ctx context.Context, value iso_3166.ISO3166) (iso_3166.ISO3166, error) {
	if value.Id.IsZero() {
		return iso_3166.ISO3166{}, errInvalidIdFn("ISO3166 id is not assigned")
	}

	if err := value.Validate(); err != nil {
		return iso_3166.ISO3166{}, err
	}

	err := this.withTx(ctx, func(q database.Querier) error {
		return database.UpdateISO3166(ctx, q, this.dialect, value)
	})

	if errors.Is(err, database.ErrNotFound) {
		return iso_3166.ISO3166{}, errNotFoundFn("ISO3166 %s", value.Id)
	}

	if err != nil {
		return iso_3166.ISO3166{}, err
	}

	return value, nil
}

// Get reads a ISO3166 by ID and validates it.
func (this *iso3166Repository) Get(ctx context.Context, key id.ID) (iso_3166.ISO3166, error) {
	return readISO3166(ctx, this.db, this.dialect, key)
}

// Delete deletes a ISO3166 by ID.
func (this *iso3166Repository) Delete(ctx context.Context, key id.ID) error {
	err := this.withTx(ctx, func(q database.Querier) error {
		return database.DeleteISO3166(ctx, q, this.dialect, key)
	})

	if errors.Is(err, database.ErrNotFound) {
		return errNotFoundFn("ISO3166 %s", key)
	}

	return err
}

// Resolve implements the iso_3166.Resolver interface.
func (this *iso3166Repository) Resolve(key id.ID) (iso_3166.ISO3166, error) {
	return this.Get(context.Background(), key)
}

// readISO3166 reads a ISO3166 by ID and validates it. It is the lookup every namespace
// uses to resolve a ISO3166 reference.
func readISO3166(ctx context.Context, q database.Querier, d database.Dialect, key id.ID) (iso_3166.ISO3166, error) {
	value, err := database.GetISO3166(ctx, q, d, key)

	if errors.Is(err, database.ErrNotFound) {
		return iso_3166.ISO3166{}, errNotFoundFn("ISO3166 %s", key)
	}

	if err != nil {
		return iso_3166.ISO3166{}, err
	}

	if err := value.Validate(); err != nil {
		return iso_3166.ISO3166{}, errInvalidStoredFn("ISO3166 %s: %w", key, err)
	}

	return value, nil
}

// ombSPD15Repository is the OMBSPD15 operations reachable through Repository.OMBSPD15.
var _ resolve.Resolver[id.ID, omb_spd_15.OMBSPD15] = (*ombSPD15Repository)(nil)

type ombSPD15Repository struct {
	store
}

// Save validates the model, assigns an ID when it is Nil, and writes the model
// under its ID, inserting the row when it is missing.
func (this *ombSPD15Repository) Save(ctx context.Context, value omb_spd_15.OMBSPD15) (omb_spd_15.OMBSPD15, error) {
	if value.Id.IsZero() {
		return this.insert(ctx, value)
	}

	saved, err := this.update(ctx, value)

	if errors.Is(err, ErrNotFound) {
		return this.insert(ctx, value)
	}

	return saved, err
}

func (this *ombSPD15Repository) insert(ctx context.Context, value omb_spd_15.OMBSPD15) (omb_spd_15.OMBSPD15, error) {
	if value.Id.IsZero() {
		value.Id = id.Random()
	}

	if err := value.Validate(); err != nil {
		return omb_spd_15.OMBSPD15{}, err
	}

	err := this.withTx(ctx, func(q database.Querier) error {
		return database.InsertOMBSPD15(ctx, q, this.dialect, value)
	})

	if err != nil {
		return omb_spd_15.OMBSPD15{}, err
	}

	return value, nil
}

func (this *ombSPD15Repository) update(ctx context.Context, value omb_spd_15.OMBSPD15) (omb_spd_15.OMBSPD15, error) {
	if value.Id.IsZero() {
		return omb_spd_15.OMBSPD15{}, errInvalidIdFn("OMBSPD15 id is not assigned")
	}

	if err := value.Validate(); err != nil {
		return omb_spd_15.OMBSPD15{}, err
	}

	err := this.withTx(ctx, func(q database.Querier) error {
		return database.UpdateOMBSPD15(ctx, q, this.dialect, value)
	})

	if errors.Is(err, database.ErrNotFound) {
		return omb_spd_15.OMBSPD15{}, errNotFoundFn("OMBSPD15 %s", value.Id)
	}

	if err != nil {
		return omb_spd_15.OMBSPD15{}, err
	}

	return value, nil
}

// Get reads a OMBSPD15 by ID and validates it.
func (this *ombSPD15Repository) Get(ctx context.Context, key id.ID) (omb_spd_15.OMBSPD15, error) {
	return readOMBSPD15(ctx, this.db, this.dialect, key)
}

// Delete deletes a OMBSPD15 by ID.
func (this *ombSPD15Repository) Delete(ctx context.Context, key id.ID) error {
	err := this.withTx(ctx, func(q database.Querier) error {
		return database.DeleteOMBSPD15(ctx, q, this.dialect, key)
	})

	if errors.Is(err, database.ErrNotFound) {
		return errNotFoundFn("OMBSPD15 %s", key)
	}

	return err
}

// Resolve implements the omb_spd_15.Resolver interface.
func (this *ombSPD15Repository) Resolve(key id.ID) (omb_spd_15.OMBSPD15, error) {
	return this.Get(context.Background(), key)
}

// readOMBSPD15 reads a OMBSPD15 by ID and validates it. It is the lookup every namespace
// uses to resolve a OMBSPD15 reference.
func readOMBSPD15(ctx context.Context, q database.Querier, d database.Dialect, key id.ID) (omb_spd_15.OMBSPD15, error) {
	value, err := database.GetOMBSPD15(ctx, q, d, key)

	if errors.Is(err, database.ErrNotFound) {
		return omb_spd_15.OMBSPD15{}, errNotFoundFn("OMBSPD15 %s", key)
	}

	if err != nil {
		return omb_spd_15.OMBSPD15{}, err
	}

	if err := value.Validate(); err != nil {
		return omb_spd_15.OMBSPD15{}, errInvalidStoredFn("OMBSPD15 %s: %w", key, err)
	}

	return value, nil
}

// cdcRaceAndEthnicityRepository is the CDCRaceAndEthnicity operations reachable through Repository.CDCRaceAndEthnicity.
var _ resolve.Resolver[id.ID, cdc_race_and_ethnicity.CDCRaceAndEthnicity] = (*cdcRaceAndEthnicityRepository)(nil)

type cdcRaceAndEthnicityRepository struct {
	store
}

// Save validates the model, assigns an ID when it is Nil, and writes the model
// under its ID, inserting the row when it is missing.
func (this *cdcRaceAndEthnicityRepository) Save(ctx context.Context, value cdc_race_and_ethnicity.CDCRaceAndEthnicity) (cdc_race_and_ethnicity.CDCRaceAndEthnicity, error) {
	if value.Id.IsZero() {
		return this.insert(ctx, value)
	}

	saved, err := this.update(ctx, value)

	if errors.Is(err, ErrNotFound) {
		return this.insert(ctx, value)
	}

	return saved, err
}

func (this *cdcRaceAndEthnicityRepository) insert(ctx context.Context, value cdc_race_and_ethnicity.CDCRaceAndEthnicity) (cdc_race_and_ethnicity.CDCRaceAndEthnicity, error) {
	if value.Id.IsZero() {
		value.Id = id.Random()
	}

	if err := value.Validate(); err != nil {
		return cdc_race_and_ethnicity.CDCRaceAndEthnicity{}, err
	}

	err := this.withTx(ctx, func(q database.Querier) error {
		return database.InsertCDCRaceAndEthnicity(ctx, q, this.dialect, value)
	})

	if err != nil {
		return cdc_race_and_ethnicity.CDCRaceAndEthnicity{}, err
	}

	return value, nil
}

func (this *cdcRaceAndEthnicityRepository) update(ctx context.Context, value cdc_race_and_ethnicity.CDCRaceAndEthnicity) (cdc_race_and_ethnicity.CDCRaceAndEthnicity, error) {
	if value.Id.IsZero() {
		return cdc_race_and_ethnicity.CDCRaceAndEthnicity{}, errInvalidIdFn("CDCRaceAndEthnicity id is not assigned")
	}

	if err := value.Validate(); err != nil {
		return cdc_race_and_ethnicity.CDCRaceAndEthnicity{}, err
	}

	err := this.withTx(ctx, func(q database.Querier) error {
		return database.UpdateCDCRaceAndEthnicity(ctx, q, this.dialect, value)
	})

	if errors.Is(err, database.ErrNotFound) {
		return cdc_race_and_ethnicity.CDCRaceAndEthnicity{}, errNotFoundFn("CDCRaceAndEthnicity %s", value.Id)
	}

	if err != nil {
		return cdc_race_and_ethnicity.CDCRaceAndEthnicity{}, err
	}

	return value, nil
}

// Get reads a CDCRaceAndEthnicity by ID and validates it.
func (this *cdcRaceAndEthnicityRepository) Get(ctx context.Context, key id.ID) (cdc_race_and_ethnicity.CDCRaceAndEthnicity, error) {
	return readCDCRaceAndEthnicity(ctx, this.db, this.dialect, key)
}

// Delete deletes a CDCRaceAndEthnicity by ID.
func (this *cdcRaceAndEthnicityRepository) Delete(ctx context.Context, key id.ID) error {
	err := this.withTx(ctx, func(q database.Querier) error {
		return database.DeleteCDCRaceAndEthnicity(ctx, q, this.dialect, key)
	})

	if errors.Is(err, database.ErrNotFound) {
		return errNotFoundFn("CDCRaceAndEthnicity %s", key)
	}

	return err
}

// Resolve implements the cdc_race_and_ethnicity.Resolver interface.
func (this *cdcRaceAndEthnicityRepository) Resolve(key id.ID) (cdc_race_and_ethnicity.CDCRaceAndEthnicity, error) {
	return this.Get(context.Background(), key)
}

// readCDCRaceAndEthnicity reads a CDCRaceAndEthnicity by ID and validates it. It is the lookup every namespace
// uses to resolve a CDCRaceAndEthnicity reference.
func readCDCRaceAndEthnicity(ctx context.Context, q database.Querier, d database.Dialect, key id.ID) (cdc_race_and_ethnicity.CDCRaceAndEthnicity, error) {
	value, err := database.GetCDCRaceAndEthnicity(ctx, q, d, key)

	if errors.Is(err, database.ErrNotFound) {
		return cdc_race_and_ethnicity.CDCRaceAndEthnicity{}, errNotFoundFn("CDCRaceAndEthnicity %s", key)
	}

	if err != nil {
		return cdc_race_and_ethnicity.CDCRaceAndEthnicity{}, err
	}

	if err := value.Validate(); err != nil {
		return cdc_race_and_ethnicity.CDCRaceAndEthnicity{}, errInvalidStoredFn("CDCRaceAndEthnicity %s: %w", key, err)
	}

	return value, nil
}

// onsEthnicGroup2021Repository is the ONSEthnicGroup2021 operations reachable through Repository.ONSEthnicGroup2021.
var _ resolve.Resolver[id.ID, ons_ethnic_group_2021.ONSEthnicGroup2021] = (*onsEthnicGroup2021Repository)(nil)

type onsEthnicGroup2021Repository struct {
	store
}

// Save validates the model, assigns an ID when it is Nil, and writes the model
// under its ID, inserting the row when it is missing.
func (this *onsEthnicGroup2021Repository) Save(ctx context.Context, value ons_ethnic_group_2021.ONSEthnicGroup2021) (ons_ethnic_group_2021.ONSEthnicGroup2021, error) {
	if value.Id.IsZero() {
		return this.insert(ctx, value)
	}

	saved, err := this.update(ctx, value)

	if errors.Is(err, ErrNotFound) {
		return this.insert(ctx, value)
	}

	return saved, err
}

func (this *onsEthnicGroup2021Repository) insert(ctx context.Context, value ons_ethnic_group_2021.ONSEthnicGroup2021) (ons_ethnic_group_2021.ONSEthnicGroup2021, error) {
	if value.Id.IsZero() {
		value.Id = id.Random()
	}

	if err := value.Validate(); err != nil {
		return ons_ethnic_group_2021.ONSEthnicGroup2021{}, err
	}

	err := this.withTx(ctx, func(q database.Querier) error {
		return database.InsertONSEthnicGroup2021(ctx, q, this.dialect, value)
	})

	if err != nil {
		return ons_ethnic_group_2021.ONSEthnicGroup2021{}, err
	}

	return value, nil
}

func (this *onsEthnicGroup2021Repository) update(ctx context.Context, value ons_ethnic_group_2021.ONSEthnicGroup2021) (ons_ethnic_group_2021.ONSEthnicGroup2021, error) {
	if value.Id.IsZero() {
		return ons_ethnic_group_2021.ONSEthnicGroup2021{}, errInvalidIdFn("ONSEthnicGroup2021 id is not assigned")
	}

	if err := value.Validate(); err != nil {
		return ons_ethnic_group_2021.ONSEthnicGroup2021{}, err
	}

	err := this.withTx(ctx, func(q database.Querier) error {
		return database.UpdateONSEthnicGroup2021(ctx, q, this.dialect, value)
	})

	if errors.Is(err, database.ErrNotFound) {
		return ons_ethnic_group_2021.ONSEthnicGroup2021{}, errNotFoundFn("ONSEthnicGroup2021 %s", value.Id)
	}

	if err != nil {
		return ons_ethnic_group_2021.ONSEthnicGroup2021{}, err
	}

	return value, nil
}

// Get reads a ONSEthnicGroup2021 by ID and validates it.
func (this *onsEthnicGroup2021Repository) Get(ctx context.Context, key id.ID) (ons_ethnic_group_2021.ONSEthnicGroup2021, error) {
	return readONSEthnicGroup2021(ctx, this.db, this.dialect, key)
}

// Delete deletes a ONSEthnicGroup2021 by ID.
func (this *onsEthnicGroup2021Repository) Delete(ctx context.Context, key id.ID) error {
	err := this.withTx(ctx, func(q database.Querier) error {
		return database.DeleteONSEthnicGroup2021(ctx, q, this.dialect, key)
	})

	if errors.Is(err, database.ErrNotFound) {
		return errNotFoundFn("ONSEthnicGroup2021 %s", key)
	}

	return err
}

// Resolve implements the ons_ethnic_group_2021.Resolver interface.
func (this *onsEthnicGroup2021Repository) Resolve(key id.ID) (ons_ethnic_group_2021.ONSEthnicGroup2021, error) {
	return this.Get(context.Background(), key)
}

// readONSEthnicGroup2021 reads a ONSEthnicGroup2021 by ID and validates it. It is the lookup every namespace
// uses to resolve a ONSEthnicGroup2021 reference.
func readONSEthnicGroup2021(ctx context.Context, q database.Querier, d database.Dialect, key id.ID) (ons_ethnic_group_2021.ONSEthnicGroup2021, error) {
	value, err := database.GetONSEthnicGroup2021(ctx, q, d, key)

	if errors.Is(err, database.ErrNotFound) {
		return ons_ethnic_group_2021.ONSEthnicGroup2021{}, errNotFoundFn("ONSEthnicGroup2021 %s", key)
	}

	if err != nil {
		return ons_ethnic_group_2021.ONSEthnicGroup2021{}, err
	}

	if err := value.Validate(); err != nil {
		return ons_ethnic_group_2021.ONSEthnicGroup2021{}, errInvalidStoredFn("ONSEthnicGroup2021 %s: %w", key, err)
	}

	return value, nil
}

// countryCodeRepository is the CountryCode operations reachable through Repository.CountryCode.
var _ resolve.Resolver[id.ID, country_code.CountryCode] = (*countryCodeRepository)(nil)

type countryCodeRepository struct {
	store
}

// Save validates the model, assigns an ID when it is Nil, and writes the model
// under its ID, inserting the row when it is missing.
func (this *countryCodeRepository) Save(ctx context.Context, value country_code.CountryCode) (country_code.CountryCode, error) {
	if value.Id.IsZero() {
		return this.insert(ctx, value)
	}

	saved, err := this.update(ctx, value)

	if errors.Is(err, ErrNotFound) {
		return this.insert(ctx, value)
	}

	return saved, err
}

func (this *countryCodeRepository) insert(ctx context.Context, value country_code.CountryCode) (country_code.CountryCode, error) {
	if value.Id.IsZero() {
		value.Id = id.Random()
	}

	if err := value.Validate(); err != nil {
		return country_code.CountryCode{}, err
	}

	err := this.withTx(ctx, func(q database.Querier) error {
		return database.InsertCountryCode(ctx, q, this.dialect, value)
	})

	if err != nil {
		return country_code.CountryCode{}, err
	}

	return value, nil
}

func (this *countryCodeRepository) update(ctx context.Context, value country_code.CountryCode) (country_code.CountryCode, error) {
	if value.Id.IsZero() {
		return country_code.CountryCode{}, errInvalidIdFn("CountryCode id is not assigned")
	}

	if err := value.Validate(); err != nil {
		return country_code.CountryCode{}, err
	}

	err := this.withTx(ctx, func(q database.Querier) error {
		return database.UpdateCountryCode(ctx, q, this.dialect, value)
	})

	if errors.Is(err, database.ErrNotFound) {
		return country_code.CountryCode{}, errNotFoundFn("CountryCode %s", value.Id)
	}

	if err != nil {
		return country_code.CountryCode{}, err
	}

	return value, nil
}

// Get reads a CountryCode by ID and validates it.
func (this *countryCodeRepository) Get(ctx context.Context, key id.ID) (country_code.CountryCode, error) {
	return readCountryCode(ctx, this.db, this.dialect, key)
}

// Delete deletes a CountryCode by ID.
func (this *countryCodeRepository) Delete(ctx context.Context, key id.ID) error {
	err := this.withTx(ctx, func(q database.Querier) error {
		return database.DeleteCountryCode(ctx, q, this.dialect, key)
	})

	if errors.Is(err, database.ErrNotFound) {
		return errNotFoundFn("CountryCode %s", key)
	}

	return err
}

// Resolve implements the country_code.Resolver interface.
func (this *countryCodeRepository) Resolve(key id.ID) (country_code.CountryCode, error) {
	return this.Get(context.Background(), key)
}

// readCountryCode reads a CountryCode by ID and validates it. It is the lookup every namespace
// uses to resolve a CountryCode reference.
func readCountryCode(ctx context.Context, q database.Querier, d database.Dialect, key id.ID) (country_code.CountryCode, error) {
	value, err := database.GetCountryCode(ctx, q, d, key)

	if errors.Is(err, database.ErrNotFound) {
		return country_code.CountryCode{}, errNotFoundFn("CountryCode %s", key)
	}

	if err != nil {
		return country_code.CountryCode{}, err
	}

	if err := value.Validate(); err != nil {
		return country_code.CountryCode{}, errInvalidStoredFn("CountryCode %s: %w", key, err)
	}

	return value, nil
}

// nistHandbook44Repository is the NISTHandbook44 operations reachable through Repository.NISTHandbook44.
var _ resolve.Resolver[id.ID, nist_handbook_44.NISTHandbook44] = (*nistHandbook44Repository)(nil)

type nistHandbook44Repository struct {
	store
}

// Save validates the model, assigns an ID when it is Nil, and writes the model
// under its ID, inserting the row when it is missing.
func (this *nistHandbook44Repository) Save(ctx context.Context, value nist_handbook_44.NISTHandbook44) (nist_handbook_44.NISTHandbook44, error) {
	if value.Id.IsZero() {
		return this.insert(ctx, value)
	}

	saved, err := this.update(ctx, value)

	if errors.Is(err, ErrNotFound) {
		return this.insert(ctx, value)
	}

	return saved, err
}

func (this *nistHandbook44Repository) insert(ctx context.Context, value nist_handbook_44.NISTHandbook44) (nist_handbook_44.NISTHandbook44, error) {
	if value.Id.IsZero() {
		value.Id = id.Random()
	}

	if err := value.Validate(); err != nil {
		return nist_handbook_44.NISTHandbook44{}, err
	}

	err := this.withTx(ctx, func(q database.Querier) error {
		return database.InsertNISTHandbook44(ctx, q, this.dialect, value)
	})

	if err != nil {
		return nist_handbook_44.NISTHandbook44{}, err
	}

	return value, nil
}

func (this *nistHandbook44Repository) update(ctx context.Context, value nist_handbook_44.NISTHandbook44) (nist_handbook_44.NISTHandbook44, error) {
	if value.Id.IsZero() {
		return nist_handbook_44.NISTHandbook44{}, errInvalidIdFn("NISTHandbook44 id is not assigned")
	}

	if err := value.Validate(); err != nil {
		return nist_handbook_44.NISTHandbook44{}, err
	}

	err := this.withTx(ctx, func(q database.Querier) error {
		return database.UpdateNISTHandbook44(ctx, q, this.dialect, value)
	})

	if errors.Is(err, database.ErrNotFound) {
		return nist_handbook_44.NISTHandbook44{}, errNotFoundFn("NISTHandbook44 %s", value.Id)
	}

	if err != nil {
		return nist_handbook_44.NISTHandbook44{}, err
	}

	return value, nil
}

// Get reads a NISTHandbook44 by ID and validates it.
func (this *nistHandbook44Repository) Get(ctx context.Context, key id.ID) (nist_handbook_44.NISTHandbook44, error) {
	return readNISTHandbook44(ctx, this.db, this.dialect, key)
}

// Delete deletes a NISTHandbook44 by ID.
func (this *nistHandbook44Repository) Delete(ctx context.Context, key id.ID) error {
	err := this.withTx(ctx, func(q database.Querier) error {
		return database.DeleteNISTHandbook44(ctx, q, this.dialect, key)
	})

	if errors.Is(err, database.ErrNotFound) {
		return errNotFoundFn("NISTHandbook44 %s", key)
	}

	return err
}

// Resolve implements the nist_handbook_44.Resolver interface.
func (this *nistHandbook44Repository) Resolve(key id.ID) (nist_handbook_44.NISTHandbook44, error) {
	return this.Get(context.Background(), key)
}

// readNISTHandbook44 reads a NISTHandbook44 by ID and validates it. It is the lookup every namespace
// uses to resolve a NISTHandbook44 reference.
func readNISTHandbook44(ctx context.Context, q database.Querier, d database.Dialect, key id.ID) (nist_handbook_44.NISTHandbook44, error) {
	value, err := database.GetNISTHandbook44(ctx, q, d, key)

	if errors.Is(err, database.ErrNotFound) {
		return nist_handbook_44.NISTHandbook44{}, errNotFoundFn("NISTHandbook44 %s", key)
	}

	if err != nil {
		return nist_handbook_44.NISTHandbook44{}, err
	}

	if err := value.Validate(); err != nil {
		return nist_handbook_44.NISTHandbook44{}, errInvalidStoredFn("NISTHandbook44 %s: %w", key, err)
	}

	return value, nil
}

// ucumRepository is the UCUM operations reachable through Repository.UCUM.
var _ resolve.Resolver[id.ID, ucum.UCUM] = (*ucumRepository)(nil)

type ucumRepository struct {
	store
}

// Save validates the model, assigns an ID when it is Nil, and writes the model
// under its ID, inserting the row when it is missing.
func (this *ucumRepository) Save(ctx context.Context, value ucum.UCUM) (ucum.UCUM, error) {
	if value.Id.IsZero() {
		return this.insert(ctx, value)
	}

	saved, err := this.update(ctx, value)

	if errors.Is(err, ErrNotFound) {
		return this.insert(ctx, value)
	}

	return saved, err
}

func (this *ucumRepository) insert(ctx context.Context, value ucum.UCUM) (ucum.UCUM, error) {
	if value.Id.IsZero() {
		value.Id = id.Random()
	}

	if err := value.Validate(); err != nil {
		return ucum.UCUM{}, err
	}

	err := this.withTx(ctx, func(q database.Querier) error {
		return database.InsertUCUM(ctx, q, this.dialect, value)
	})

	if err != nil {
		return ucum.UCUM{}, err
	}

	return value, nil
}

func (this *ucumRepository) update(ctx context.Context, value ucum.UCUM) (ucum.UCUM, error) {
	if value.Id.IsZero() {
		return ucum.UCUM{}, errInvalidIdFn("UCUM id is not assigned")
	}

	if err := value.Validate(); err != nil {
		return ucum.UCUM{}, err
	}

	err := this.withTx(ctx, func(q database.Querier) error {
		return database.UpdateUCUM(ctx, q, this.dialect, value)
	})

	if errors.Is(err, database.ErrNotFound) {
		return ucum.UCUM{}, errNotFoundFn("UCUM %s", value.Id)
	}

	if err != nil {
		return ucum.UCUM{}, err
	}

	return value, nil
}

// Get reads a UCUM by ID and validates it.
func (this *ucumRepository) Get(ctx context.Context, key id.ID) (ucum.UCUM, error) {
	return readUCUM(ctx, this.db, this.dialect, key)
}

// Delete deletes a UCUM by ID.
func (this *ucumRepository) Delete(ctx context.Context, key id.ID) error {
	err := this.withTx(ctx, func(q database.Querier) error {
		return database.DeleteUCUM(ctx, q, this.dialect, key)
	})

	if errors.Is(err, database.ErrNotFound) {
		return errNotFoundFn("UCUM %s", key)
	}

	return err
}

// Resolve implements the ucum.Resolver interface.
func (this *ucumRepository) Resolve(key id.ID) (ucum.UCUM, error) {
	return this.Get(context.Background(), key)
}

// readUCUM reads a UCUM by ID and validates it. It is the lookup every namespace
// uses to resolve a UCUM reference.
func readUCUM(ctx context.Context, q database.Querier, d database.Dialect, key id.ID) (ucum.UCUM, error) {
	value, err := database.GetUCUM(ctx, q, d, key)

	if errors.Is(err, database.ErrNotFound) {
		return ucum.UCUM{}, errNotFoundFn("UCUM %s", key)
	}

	if err != nil {
		return ucum.UCUM{}, err
	}

	if err := value.Validate(); err != nil {
		return ucum.UCUM{}, errInvalidStoredFn("UCUM %s: %w", key, err)
	}

	return value, nil
}

// ukWeightsAndMeasuresAct1985Repository is the UKWeightsAndMeasuresAct1985 operations reachable through Repository.UKWeightsAndMeasuresAct1985.
var _ resolve.Resolver[id.ID, uk.UKWeightsAndMeasuresAct1985] = (*ukWeightsAndMeasuresAct1985Repository)(nil)

type ukWeightsAndMeasuresAct1985Repository struct {
	store
}

// Save validates the model, assigns an ID when it is Nil, and writes the model
// under its ID, inserting the row when it is missing.
func (this *ukWeightsAndMeasuresAct1985Repository) Save(ctx context.Context, value uk.UKWeightsAndMeasuresAct1985) (uk.UKWeightsAndMeasuresAct1985, error) {
	if value.Id.IsZero() {
		return this.insert(ctx, value)
	}

	saved, err := this.update(ctx, value)

	if errors.Is(err, ErrNotFound) {
		return this.insert(ctx, value)
	}

	return saved, err
}

func (this *ukWeightsAndMeasuresAct1985Repository) insert(ctx context.Context, value uk.UKWeightsAndMeasuresAct1985) (uk.UKWeightsAndMeasuresAct1985, error) {
	if value.Id.IsZero() {
		value.Id = id.Random()
	}

	if err := value.Validate(); err != nil {
		return uk.UKWeightsAndMeasuresAct1985{}, err
	}

	err := this.withTx(ctx, func(q database.Querier) error {
		return database.InsertUKWeightsAndMeasuresAct1985(ctx, q, this.dialect, value)
	})

	if err != nil {
		return uk.UKWeightsAndMeasuresAct1985{}, err
	}

	return value, nil
}

func (this *ukWeightsAndMeasuresAct1985Repository) update(ctx context.Context, value uk.UKWeightsAndMeasuresAct1985) (uk.UKWeightsAndMeasuresAct1985, error) {
	if value.Id.IsZero() {
		return uk.UKWeightsAndMeasuresAct1985{}, errInvalidIdFn("UKWeightsAndMeasuresAct1985 id is not assigned")
	}

	if err := value.Validate(); err != nil {
		return uk.UKWeightsAndMeasuresAct1985{}, err
	}

	err := this.withTx(ctx, func(q database.Querier) error {
		return database.UpdateUKWeightsAndMeasuresAct1985(ctx, q, this.dialect, value)
	})

	if errors.Is(err, database.ErrNotFound) {
		return uk.UKWeightsAndMeasuresAct1985{}, errNotFoundFn("UKWeightsAndMeasuresAct1985 %s", value.Id)
	}

	if err != nil {
		return uk.UKWeightsAndMeasuresAct1985{}, err
	}

	return value, nil
}

// Get reads a UKWeightsAndMeasuresAct1985 by ID and validates it.
func (this *ukWeightsAndMeasuresAct1985Repository) Get(ctx context.Context, key id.ID) (uk.UKWeightsAndMeasuresAct1985, error) {
	return readUKWeightsAndMeasuresAct1985(ctx, this.db, this.dialect, key)
}

// Delete deletes a UKWeightsAndMeasuresAct1985 by ID.
func (this *ukWeightsAndMeasuresAct1985Repository) Delete(ctx context.Context, key id.ID) error {
	err := this.withTx(ctx, func(q database.Querier) error {
		return database.DeleteUKWeightsAndMeasuresAct1985(ctx, q, this.dialect, key)
	})

	if errors.Is(err, database.ErrNotFound) {
		return errNotFoundFn("UKWeightsAndMeasuresAct1985 %s", key)
	}

	return err
}

// Resolve implements the uk.Resolver interface.
func (this *ukWeightsAndMeasuresAct1985Repository) Resolve(key id.ID) (uk.UKWeightsAndMeasuresAct1985, error) {
	return this.Get(context.Background(), key)
}

// readUKWeightsAndMeasuresAct1985 reads a UKWeightsAndMeasuresAct1985 by ID and validates it. It is the lookup every namespace
// uses to resolve a UKWeightsAndMeasuresAct1985 reference.
func readUKWeightsAndMeasuresAct1985(ctx context.Context, q database.Querier, d database.Dialect, key id.ID) (uk.UKWeightsAndMeasuresAct1985, error) {
	value, err := database.GetUKWeightsAndMeasuresAct1985(ctx, q, d, key)

	if errors.Is(err, database.ErrNotFound) {
		return uk.UKWeightsAndMeasuresAct1985{}, errNotFoundFn("UKWeightsAndMeasuresAct1985 %s", key)
	}

	if err != nil {
		return uk.UKWeightsAndMeasuresAct1985{}, err
	}

	if err := value.Validate(); err != nil {
		return uk.UKWeightsAndMeasuresAct1985{}, errInvalidStoredFn("UKWeightsAndMeasuresAct1985 %s: %w", key, err)
	}

	return value, nil
}

// ieee2601Repository is the IEEE2601 operations reachable through Repository.IEEE2601.
var _ resolve.Resolver[id.ID, ieee_260_1.IEEE2601] = (*ieee2601Repository)(nil)

type ieee2601Repository struct {
	store
}

// Save validates the model, assigns an ID when it is Nil, and writes the model
// under its ID, inserting the row when it is missing.
func (this *ieee2601Repository) Save(ctx context.Context, value ieee_260_1.IEEE2601) (ieee_260_1.IEEE2601, error) {
	if value.Id.IsZero() {
		return this.insert(ctx, value)
	}

	saved, err := this.update(ctx, value)

	if errors.Is(err, ErrNotFound) {
		return this.insert(ctx, value)
	}

	return saved, err
}

func (this *ieee2601Repository) insert(ctx context.Context, value ieee_260_1.IEEE2601) (ieee_260_1.IEEE2601, error) {
	if value.Id.IsZero() {
		value.Id = id.Random()
	}

	if err := value.Validate(); err != nil {
		return ieee_260_1.IEEE2601{}, err
	}

	err := this.withTx(ctx, func(q database.Querier) error {
		return database.InsertIEEE2601(ctx, q, this.dialect, value)
	})

	if err != nil {
		return ieee_260_1.IEEE2601{}, err
	}

	return value, nil
}

func (this *ieee2601Repository) update(ctx context.Context, value ieee_260_1.IEEE2601) (ieee_260_1.IEEE2601, error) {
	if value.Id.IsZero() {
		return ieee_260_1.IEEE2601{}, errInvalidIdFn("IEEE2601 id is not assigned")
	}

	if err := value.Validate(); err != nil {
		return ieee_260_1.IEEE2601{}, err
	}

	err := this.withTx(ctx, func(q database.Querier) error {
		return database.UpdateIEEE2601(ctx, q, this.dialect, value)
	})

	if errors.Is(err, database.ErrNotFound) {
		return ieee_260_1.IEEE2601{}, errNotFoundFn("IEEE2601 %s", value.Id)
	}

	if err != nil {
		return ieee_260_1.IEEE2601{}, err
	}

	return value, nil
}

// Get reads a IEEE2601 by ID and validates it.
func (this *ieee2601Repository) Get(ctx context.Context, key id.ID) (ieee_260_1.IEEE2601, error) {
	return readIEEE2601(ctx, this.db, this.dialect, key)
}

// Delete deletes a IEEE2601 by ID.
func (this *ieee2601Repository) Delete(ctx context.Context, key id.ID) error {
	err := this.withTx(ctx, func(q database.Querier) error {
		return database.DeleteIEEE2601(ctx, q, this.dialect, key)
	})

	if errors.Is(err, database.ErrNotFound) {
		return errNotFoundFn("IEEE2601 %s", key)
	}

	return err
}

// Resolve implements the ieee_260_1.Resolver interface.
func (this *ieee2601Repository) Resolve(key id.ID) (ieee_260_1.IEEE2601, error) {
	return this.Get(context.Background(), key)
}

// readIEEE2601 reads a IEEE2601 by ID and validates it. It is the lookup every namespace
// uses to resolve a IEEE2601 reference.
func readIEEE2601(ctx context.Context, q database.Querier, d database.Dialect, key id.ID) (ieee_260_1.IEEE2601, error) {
	value, err := database.GetIEEE2601(ctx, q, d, key)

	if errors.Is(err, database.ErrNotFound) {
		return ieee_260_1.IEEE2601{}, errNotFoundFn("IEEE2601 %s", key)
	}

	if err != nil {
		return ieee_260_1.IEEE2601{}, err
	}

	if err := value.Validate(); err != nil {
		return ieee_260_1.IEEE2601{}, errInvalidStoredFn("IEEE2601 %s: %w", key, err)
	}

	return value, nil
}
