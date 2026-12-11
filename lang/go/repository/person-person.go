package repository

// Source of truth: docs/adr/0004-repository-accessors-per-model.md

import (
	"context"
	"errors"
	"github.com/boundedinfinity/canonical-go/lang/go/resolve"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/address/email-address"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/address/mailing-address"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/id"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/label"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/language"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/measurement/length"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/measurement/mass"
	modeltime "github.com/boundedinfinity/canonical-go/lang/go/canonical/measurement/time"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/person"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/person/name"
	"github.com/boundedinfinity/canonical-go/lang/go/database"
	"github.com/boundedinfinity/go-commoner/functional/optioner"
)

// personRepository is the Person model's namespace: it saves a person together
// with the parts the person owns, and resolves its references on read.
var _ resolve.Resolver[id.ID, person.Person] = (*personRepository)(nil)

type personRepository struct {
	store
}

// Save validates the model, assigns an ID when it is Nil, saves the parts the
// person owns, and writes the person under its ID, inserting the row when it is
// missing.
func (this *personRepository) Save(ctx context.Context, value person.Person) (person.Person, error) {
	if value.Id.IsZero() {
		value.Id = id.Random()
	}

	if err := value.Validate(); err != nil {
		return person.Person{}, err
	}

	err := this.withTx(ctx, func(q database.Querier) error {
		return this.write(ctx, q, value)
	})

	if err != nil {
		return person.Person{}, err
	}

	return value, nil
}

// write saves the owned parts and the person row. It runs in the caller's
// transaction.
func (this *personRepository) write(ctx context.Context, q database.Querier, value person.Person) error {
	existing, err := database.GetPerson(ctx, q, this.dialect, value.Id)

	if err != nil && !errors.Is(err, database.ErrNotFound) {
		return err
	}

	if err := this.writeOwned(ctx, q, value); err != nil {
		return err
	}

	if err := this.requireReferences(ctx, q, value); err != nil {
		return err
	}

	if err := database.UpsertPerson(ctx, q, this.dialect, value); err != nil {
		return err
	}

	return this.removeOwned(ctx, q, existing, value)
}

func (this *personRepository) writeOwned(ctx context.Context, q database.Querier, value person.Person) error {
	for _, name := range value.Names {
		if name.Id.IsZero() {
			name.Id = id.Random()
		}

		inner := name.Name

		if inner.Id.IsZero() {
			inner.Id = id.Random()
		}

		if err := inner.Validate(); err != nil {
			return err
		}

		if err := database.UpsertName(ctx, q, this.dialect, inner); err != nil {
			return err
		}

		updating := name
		updating.Name = inner

		if err := database.UpsertCategorizedName(ctx, q, this.dialect, updating); err != nil {
			return err
		}
	}

	if value.Dates.Defined() {
		for _, date := range value.Dates.Get() {
			if date.Id.IsZero() {
				date.Id = id.Random()
			}

			if err := database.UpsertCategorizedDate(ctx, q, this.dialect, date); err != nil {
				return err
			}
		}
	}

	if value.EmailAddresses.Defined() {
		for _, address := range value.EmailAddresses.Get() {
			if address.Id.IsZero() {
				address.Id = id.Random()
			}

			if err := database.UpsertEmailAddress(ctx, q, this.dialect, address); err != nil {
				return err
			}
		}
	}

	if value.MailingAddresses.Defined() {
		for _, address := range value.MailingAddresses.Get() {
			if address.Id.IsZero() {
				address.Id = id.Random()
			}

			if err := database.UpsertMailingAddress(ctx, q, this.dialect, address); err != nil {
				return err
			}
		}
	}

	return nil
}

// Get reads a Person by ID, resolves every reference, and validates it.
func (this *personRepository) removeOwned(ctx context.Context, q database.Querier, existing database.PersonRow, value person.Person) error {
	names := map[id.ID]bool{}

	for _, name := range value.Names {
		names[name.Id] = true
	}

	for _, nameId := range existing.Names {
		if names[nameId] {
			continue
		}

		categorized, err := database.GetCategorizedName(ctx, q, this.dialect, nameId)

		if err != nil && !errors.Is(err, database.ErrNotFound) {
			return err
		}

		if err == nil {
			if err := database.DeleteCategorizedName(ctx, q, this.dialect, nameId); err != nil {
				return err
			}

			if err := deleteIfPresent(ctx, q, this.dialect, categorized.NameId, database.DeleteName); err != nil {
				return err
			}
		}
	}

	if existing.Dates.Defined() {
		keep := map[id.ID]bool{}

		if value.Dates.Defined() {
			for _, date := range value.Dates.Get() {
				keep[date.Id] = true
			}
		}

		for _, dateId := range existing.Dates.Get() {
			if keep[dateId] {
				continue
			}

			if err := deleteIfPresent(ctx, q, this.dialect, dateId, database.DeleteCategorizedDate); err != nil {
				return err
			}
		}
	}

	if existing.EmailAddresses.Defined() {
		keep := map[id.ID]bool{}

		if value.EmailAddresses.Defined() {
			for _, address := range value.EmailAddresses.Get() {
				keep[address.Id] = true
			}
		}

		for _, addressId := range existing.EmailAddresses.Get() {
			if keep[addressId] {
				continue
			}

			if err := deleteIfPresent(ctx, q, this.dialect, addressId, database.DeleteEmailAddress); err != nil {
				return err
			}
		}
	}

	if existing.MailingAddresses.Defined() {
		keep := map[id.ID]bool{}

		if value.MailingAddresses.Defined() {
			for _, address := range value.MailingAddresses.Get() {
				keep[address.Id] = true
			}
		}

		for _, addressId := range existing.MailingAddresses.Get() {
			if keep[addressId] {
				continue
			}

			if err := deleteIfPresent(ctx, q, this.dialect, addressId, database.DeleteMailingAddress); err != nil {
				return err
			}
		}
	}

	return nil
}

func (this *personRepository) Get(ctx context.Context, key id.ID) (person.Person, error) {
	return readPerson(ctx, this.db, this.dialect, key)
}

// Delete deletes a Person and the parts it owns: its names and the names
// behind them, its dates, and its email and mailing addresses.
func (this *personRepository) Delete(ctx context.Context, key id.ID) error {
	err := this.withTx(ctx, func(q database.Querier) error {
		row, err := database.GetPerson(ctx, q, this.dialect, key)

		if err != nil {
			return err
		}

		if err := database.DeletePerson(ctx, q, this.dialect, key); err != nil {
			return err
		}

		for _, nameId := range row.Names {
			categorized, err := database.GetCategorizedName(ctx, q, this.dialect, nameId)

			if err != nil && !errors.Is(err, database.ErrNotFound) {
				return err
			}

			if err == nil {
				if err := database.DeleteCategorizedName(ctx, q, this.dialect, nameId); err != nil {
					return err
				}

				if err := deleteIfPresent(ctx, q, this.dialect, categorized.NameId, database.DeleteName); err != nil {
					return err
				}
			}
		}

		if row.Dates.Defined() {
			for _, dateId := range row.Dates.Get() {
				if err := deleteIfPresent(ctx, q, this.dialect, dateId, database.DeleteCategorizedDate); err != nil {
					return err
				}
			}
		}

		if row.EmailAddresses.Defined() {
			for _, addressId := range row.EmailAddresses.Get() {
				if err := deleteIfPresent(ctx, q, this.dialect, addressId, database.DeleteEmailAddress); err != nil {
					return err
				}
			}
		}

		if row.MailingAddresses.Defined() {
			for _, addressId := range row.MailingAddresses.Get() {
				if err := deleteIfPresent(ctx, q, this.dialect, addressId, database.DeleteMailingAddress); err != nil {
					return err
				}
			}
		}

		return nil
	})

	if errors.Is(err, database.ErrNotFound) {
		return errNotFoundFn("person %s", key)
	}

	return err
}

// Resolve implements the person.Resolver interface.
func (this *personRepository) Resolve(key id.ID) (person.Person, error) {
	return this.Get(context.Background(), key)
}

func deleteIfPresent(ctx context.Context, q database.Querier, d database.Dialect, key id.ID, remove func(context.Context, database.Querier, database.Dialect, id.ID) error) error {
	err := remove(ctx, q, d, key)

	if errors.Is(err, database.ErrNotFound) {
		return nil
	}

	return err
}

func (this *personRepository) requireReferences(ctx context.Context, q database.Querier, value person.Person) error {
	if value.Sex.Defined() {
		if _, err := readSex(ctx, q, this.dialect, value.Sex.Get().Id); err != nil {
			return err
		}
	}

	if value.Ethnicity.Defined() {
		if _, err := readEthnicity(ctx, q, this.dialect, value.Ethnicity.Get().Id); err != nil {
			return err
		}
	}

	if value.Languages.Defined() {
		for _, language := range value.Languages.Get() {
			if _, err := readLanguage(ctx, q, this.dialect, language.Id); err != nil {
				return err
			}
		}
	}

	if value.Labels.Defined() {
		for _, label := range value.Labels.Get() {
			if _, err := readLabel(ctx, q, this.dialect, label.Id); err != nil {
				return err
			}
		}
	}

	if value.BodyMeasurement.Defined() {
		if err := requireMeasurementUnits(ctx, q, this.dialect, value.BodyMeasurement.Get()); err != nil {
			return err
		}
	}

	return nil
}

func requireMeasurementUnits(ctx context.Context, q database.Querier, d database.Dialect, body person.BodyMeasurement) error {
	lengths := []optioner.Option[length.Length]{
		body.Height, body.NeckGirth, body.ShoulderWidth, body.ChestGirth,
		body.UnderBustGirth, body.WaistGirth, body.HipGirth, body.ArmLength,
		body.UpperArmGirth, body.WristGirth, body.InsideLegLength,
		body.OutsideLegLength, body.ThighGirth, body.HeadGirth, body.FootLength,
		body.HandGirth,
	}

	for _, value := range lengths {
		if value.Empty() {
			continue
		}

		if _, err := readLengthUnit(ctx, q, d, value.Get().Unit.Id); err != nil {
			return err
		}
	}

	if body.Weight.Defined() {
		if _, err := readMassUnit(ctx, q, d, body.Weight.Get().Unit.Id); err != nil {
			return err
		}
	}

	return nil
}

// readPerson reads a Person by ID, resolves every reference, and validates it.
func readPerson(ctx context.Context, q database.Querier, d database.Dialect, key id.ID) (person.Person, error) {
	row, err := database.GetPerson(ctx, q, d, key)

	if errors.Is(err, database.ErrNotFound) {
		return person.Person{}, errNotFoundFn("person %s", key)
	}

	if err != nil {
		return person.Person{}, err
	}

	actual := person.Person{
		Id:                      row.Id,
		Names:                   nil,
		PreferredName:           row.PreferredName,
		Sex:                     optioner.None[person.Sex](),
		Ethnicity:               optioner.None[person.Ethnicity](),
		Dates:                   optioner.None[[]modeltime.CategorizedDate](),
		BodyMeasurement:         optioner.None[person.BodyMeasurement](),
		Languages:               optioner.None[[]language.Language](),
		PreferredLanguage:       row.PreferredLanguage,
		EmailAddresses:          optioner.None[[]email_address.EmailAddress](),
		PreferredEmailAddress:   row.PreferredEmailAddress,
		MailingAddresses:        optioner.None[[]mailing_address.MailingAddress](),
		PreferredMailingAddress: row.PreferredMailingAddress,
		Description:             row.Description,
		Labels:                  optioner.None[[]label.Label](),
	}

	actual.Names = make([]name.CategorizedName, 0, len(row.Names))

	for _, nameId := range row.Names {
		value, err := readCategorizedName(ctx, q, d, nameId)

		if err != nil {
			return person.Person{}, err
		}

		actual.Names = append(actual.Names, value)
	}

	if row.SexId.Defined() {
		value, err := readSex(ctx, q, d, row.SexId.Get())

		if err != nil {
			return person.Person{}, err
		}

		actual.Sex = optioner.Some(value)
	}

	if row.EthnicityId.Defined() {
		value, err := readEthnicity(ctx, q, d, row.EthnicityId.Get())

		if err != nil {
			return person.Person{}, err
		}

		actual.Ethnicity = optioner.Some(value)
	}

	if row.Dates.Defined() && len(row.Dates.Get()) > 0 {
		values := make([]modeltime.CategorizedDate, 0, len(row.Dates.Get()))

		for _, dateId := range row.Dates.Get() {
			value, err := readCategorizedDate(ctx, q, d, dateId)

			if err != nil {
				return person.Person{}, err
			}

			values = append(values, value)
		}

		actual.Dates = optioner.Some(values)
	}

	if row.BodyMeasurement.Defined() {
		value, err := bodyMeasurementFromRow(ctx, q, d, row.BodyMeasurement.Get())

		if err != nil {
			return person.Person{}, err
		}

		actual.BodyMeasurement = optioner.Some(value)
	}

	if row.Languages.Defined() && len(row.Languages.Get()) > 0 {
		values := make([]language.Language, 0, len(row.Languages.Get()))

		for _, languageId := range row.Languages.Get() {
			value, err := readLanguage(ctx, q, d, languageId)

			if err != nil {
				return person.Person{}, err
			}

			values = append(values, value)
		}

		actual.Languages = optioner.Some(values)
	}

	if row.EmailAddresses.Defined() && len(row.EmailAddresses.Get()) > 0 {
		values := make([]email_address.EmailAddress, 0, len(row.EmailAddresses.Get()))

		for _, addressId := range row.EmailAddresses.Get() {
			value, err := readEmailAddress(ctx, q, d, addressId)

			if err != nil {
				return person.Person{}, err
			}

			values = append(values, value)
		}

		actual.EmailAddresses = optioner.Some(values)
	}

	if row.MailingAddresses.Defined() && len(row.MailingAddresses.Get()) > 0 {
		values := make([]mailing_address.MailingAddress, 0, len(row.MailingAddresses.Get()))

		for _, addressId := range row.MailingAddresses.Get() {
			value, err := readMailingAddress(ctx, q, d, addressId)

			if err != nil {
				return person.Person{}, err
			}

			values = append(values, value)
		}

		actual.MailingAddresses = optioner.Some(values)
	}

	if row.Labels.Defined() && len(row.Labels.Get()) > 0 {
		values := make([]label.Label, 0, len(row.Labels.Get()))

		for _, labelId := range row.Labels.Get() {
			value, err := readLabel(ctx, q, d, labelId)

			if err != nil {
				return person.Person{}, err
			}

			values = append(values, value)
		}

		actual.Labels = optioner.Some(values)
	}

	if err := actual.Validate(); err != nil {
		return person.Person{}, errInvalidStoredFn("person %s: %w", key, err)
	}

	return actual, nil
}

func bodyMeasurementFromRow(ctx context.Context, q database.Querier, d database.Dialect, row database.BodyMeasurementRow) (person.BodyMeasurement, error) {
	actual := person.BodyMeasurement{}
	lengthRows := []struct {
		Name  string
		Value optioner.Option[database.MeasurementRow]
	}{
		{"height", row.Height}, {"neck_girth", row.NeckGirth}, {"shoulder_width", row.ShoulderWidth},
		{"chest_girth", row.ChestGirth}, {"under_bust_girth", row.UnderBustGirth},
		{"waist_girth", row.WaistGirth}, {"hip_girth", row.HipGirth}, {"arm_length", row.ArmLength},
		{"upper_arm_girth", row.UpperArmGirth}, {"wrist_girth", row.WristGirth},
		{"inside_leg_length", row.InsideLegLength}, {"outside_leg_length", row.OutsideLegLength},
		{"thigh_girth", row.ThighGirth}, {"head_girth", row.HeadGirth},
		{"foot_length", row.FootLength}, {"hand_girth", row.HandGirth},
	}

	for _, measurement := range lengthRows {
		if measurement.Value.Empty() {
			continue
		}

		unit, err := readLengthUnit(ctx, q, d, measurement.Value.Get().UnitId)

		if err != nil {
			return person.BodyMeasurement{}, err
		}

		value := optioner.Some(length.Length{Amount: measurement.Value.Get().Amount, Unit: unit})
		setBodyMeasurementLength(&actual, measurement.Name, value)
	}

	if row.Weight.Defined() {
		unit, err := readMassUnit(ctx, q, d, row.Weight.Get().UnitId)

		if err != nil {
			return person.BodyMeasurement{}, err
		}

		actual.Weight = optioner.Some(mass.Mass{Amount: row.Weight.Get().Amount, Unit: unit})
	}

	if err := actual.Validate(); err != nil {
		return person.BodyMeasurement{}, err
	}

	return actual, nil
}

func setBodyMeasurementLength(body *person.BodyMeasurement, name string, value optioner.Option[length.Length]) {
	switch name {
	case "height":
		body.Height = value
	case "neck_girth":
		body.NeckGirth = value
	case "shoulder_width":
		body.ShoulderWidth = value
	case "chest_girth":
		body.ChestGirth = value
	case "under_bust_girth":
		body.UnderBustGirth = value
	case "waist_girth":
		body.WaistGirth = value
	case "hip_girth":
		body.HipGirth = value
	case "arm_length":
		body.ArmLength = value
	case "upper_arm_girth":
		body.UpperArmGirth = value
	case "wrist_girth":
		body.WristGirth = value
	case "inside_leg_length":
		body.InsideLegLength = value
	case "outside_leg_length":
		body.OutsideLegLength = value
	case "thigh_girth":
		body.ThighGirth = value
	case "head_girth":
		body.HeadGirth = value
	case "foot_length":
		body.FootLength = value
	case "hand_girth":
		body.HandGirth = value
	}
}
