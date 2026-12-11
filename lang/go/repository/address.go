package repository

// Source of truth: docs/adr/0004-repository-accessors-per-model.md

import (
	"context"
	"errors"
	"github.com/boundedinfinity/canonical-go/lang/go/resolve"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/id"
	"github.com/boundedinfinity/canonical-go/lang/go/database"
	"github.com/boundedinfinity/go-commoner/functional/optioner"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/address/email-address"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/address/mailing-address"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/label"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/location/country"
)

// emailAddressRepository is the EmailAddress operations reachable through Repository.EmailAddress.
var _ resolve.Resolver[id.ID, email_address.EmailAddress] = (*emailAddressRepository)(nil)

type emailAddressRepository struct {
	store
}

// Save validates the model, assigns an ID when it is Nil, and writes the model
// under its ID, inserting the row when it is missing.
func (this *emailAddressRepository) Save(ctx context.Context, value email_address.EmailAddress) (email_address.EmailAddress, error) {
	if value.Id.IsZero() {
		return this.insert(ctx, value)
	}

	saved, err := this.update(ctx, value)

	if errors.Is(err, ErrNotFound) {
		return this.insert(ctx, value)
	}

	return saved, err
}

func (this *emailAddressRepository) insert(ctx context.Context, value email_address.EmailAddress) (email_address.EmailAddress, error) {
	if value.Id.IsZero() {
		value.Id = id.Random()
	}

	if err := value.Validate(); err != nil {
		return email_address.EmailAddress{}, err
	}

	err := this.withTx(ctx, func(q database.Querier) error {
		if err := this.requireRefs(ctx, q, value); err != nil {
			return err
		}

		return database.InsertEmailAddress(ctx, q, this.dialect, value)
	})

	if err != nil {
		return email_address.EmailAddress{}, err
	}

	return value, nil
}

func (this *emailAddressRepository) update(ctx context.Context, value email_address.EmailAddress) (email_address.EmailAddress, error) {
	if value.Id.IsZero() {
		return email_address.EmailAddress{}, errInvalidIdFn("EmailAddress id is not assigned")
	}

	if err := value.Validate(); err != nil {
		return email_address.EmailAddress{}, err
	}

	err := this.withTx(ctx, func(q database.Querier) error {
		if err := this.requireRefs(ctx, q, value); err != nil {
			return err
		}

		return database.UpdateEmailAddress(ctx, q, this.dialect, value)
	})

	if errors.Is(err, database.ErrNotFound) {
		return email_address.EmailAddress{}, errNotFoundFn("EmailAddress %s", value.Id)
	}

	if err != nil {
		return email_address.EmailAddress{}, err
	}

	return value, nil
}

// Get reads a EmailAddress by ID, resolves its references, and validates the result.
func (this *emailAddressRepository) Get(ctx context.Context, key id.ID) (email_address.EmailAddress, error) {
	return readEmailAddress(ctx, this.db, this.dialect, key)
}

// Delete deletes a EmailAddress by ID.
func (this *emailAddressRepository) Delete(ctx context.Context, key id.ID) error {
	err := this.withTx(ctx, func(q database.Querier) error {
		return database.DeleteEmailAddress(ctx, q, this.dialect, key)
	})

	if errors.Is(err, database.ErrNotFound) {
		return errNotFoundFn("EmailAddress %s", key)
	}

	return err
}

// Resolve implements the email_address.Resolver interface.
func (this *emailAddressRepository) Resolve(key id.ID) (email_address.EmailAddress, error) {
	return this.Get(context.Background(), key)
}

func (this *emailAddressRepository) requireRefs(ctx context.Context, q database.Querier, value email_address.EmailAddress) error {
	if value.Labels.Defined() {
		for _, referenced := range value.Labels.Get() {
			if _, err := database.GetLabel(ctx, q, this.dialect, referenced.Id); err != nil {
				if errors.Is(err, database.ErrNotFound) {
					return errNotFoundFn("Label %s", referenced.Id)
				}

				return err
			}
		}
	}

	return nil
}

// readEmailAddress reads a EmailAddress by ID, resolves its references, and validates it.
func readEmailAddress(ctx context.Context, q database.Querier, d database.Dialect, key id.ID) (email_address.EmailAddress, error) {
	row, err := database.GetEmailAddress(ctx, q, d, key)

	if errors.Is(err, database.ErrNotFound) {
		return email_address.EmailAddress{}, errNotFoundFn("EmailAddress %s", key)
	}

	if err != nil {
		return email_address.EmailAddress{}, err
	}

	actual := email_address.EmailAddress{
		Id:           row.Id,
		Address:      row.Address,
		Name:         row.Name,
		Labels:       optioner.None[[]label.Label](),
		ActivePeriod: row.ActivePeriod,
	}

	if row.LabelsIds.Defined() && len(row.LabelsIds.Get()) > 0 {
	}
	if row.LabelsIds.Defined() && len(row.LabelsIds.Get()) > 0 {
		labelsValues := make([]label.Label, 0, len(row.LabelsIds.Get()))

		for _, referenced := range row.LabelsIds.Get() {
			value, err := readLabel(ctx, q, d, referenced)

			if err != nil {
				return email_address.EmailAddress{}, err
			}

			labelsValues = append(labelsValues, value)
		}

		actual.Labels = optioner.Some(labelsValues)
	}

	if err := actual.Validate(); err != nil {
		return email_address.EmailAddress{}, errInvalidStoredFn("EmailAddress %s: %w", key, err)
	}

	return actual, nil
}

// mailingAddressRepository is the MailingAddress operations reachable through Repository.MailingAddress.
var _ resolve.Resolver[id.ID, mailing_address.MailingAddress] = (*mailingAddressRepository)(nil)

type mailingAddressRepository struct {
	store
}

// Save validates the model, assigns an ID when it is Nil, and writes the model
// under its ID, inserting the row when it is missing.
func (this *mailingAddressRepository) Save(ctx context.Context, value mailing_address.MailingAddress) (mailing_address.MailingAddress, error) {
	if value.Id.IsZero() {
		return this.insert(ctx, value)
	}

	saved, err := this.update(ctx, value)

	if errors.Is(err, ErrNotFound) {
		return this.insert(ctx, value)
	}

	return saved, err
}

func (this *mailingAddressRepository) insert(ctx context.Context, value mailing_address.MailingAddress) (mailing_address.MailingAddress, error) {
	if value.Id.IsZero() {
		value.Id = id.Random()
	}

	if err := value.Validate(); err != nil {
		return mailing_address.MailingAddress{}, err
	}

	err := this.withTx(ctx, func(q database.Querier) error {
		if err := this.requireRefs(ctx, q, value); err != nil {
			return err
		}

		return database.InsertMailingAddress(ctx, q, this.dialect, value)
	})

	if err != nil {
		return mailing_address.MailingAddress{}, err
	}

	return value, nil
}

func (this *mailingAddressRepository) update(ctx context.Context, value mailing_address.MailingAddress) (mailing_address.MailingAddress, error) {
	if value.Id.IsZero() {
		return mailing_address.MailingAddress{}, errInvalidIdFn("MailingAddress id is not assigned")
	}

	if err := value.Validate(); err != nil {
		return mailing_address.MailingAddress{}, err
	}

	err := this.withTx(ctx, func(q database.Querier) error {
		if err := this.requireRefs(ctx, q, value); err != nil {
			return err
		}

		return database.UpdateMailingAddress(ctx, q, this.dialect, value)
	})

	if errors.Is(err, database.ErrNotFound) {
		return mailing_address.MailingAddress{}, errNotFoundFn("MailingAddress %s", value.Id)
	}

	if err != nil {
		return mailing_address.MailingAddress{}, err
	}

	return value, nil
}

// Get reads a MailingAddress by ID, resolves its references, and validates the result.
func (this *mailingAddressRepository) Get(ctx context.Context, key id.ID) (mailing_address.MailingAddress, error) {
	return readMailingAddress(ctx, this.db, this.dialect, key)
}

// Delete deletes a MailingAddress by ID.
func (this *mailingAddressRepository) Delete(ctx context.Context, key id.ID) error {
	err := this.withTx(ctx, func(q database.Querier) error {
		return database.DeleteMailingAddress(ctx, q, this.dialect, key)
	})

	if errors.Is(err, database.ErrNotFound) {
		return errNotFoundFn("MailingAddress %s", key)
	}

	return err
}

// Resolve implements the mailing_address.Resolver interface.
func (this *mailingAddressRepository) Resolve(key id.ID) (mailing_address.MailingAddress, error) {
	return this.Get(context.Background(), key)
}

func (this *mailingAddressRepository) requireRefs(ctx context.Context, q database.Querier, value mailing_address.MailingAddress) error {
	if value.Subdivision.Defined() {
		if _, err := database.GetCountrySubdivision(ctx, q, this.dialect, value.Subdivision.Get().Id); err != nil {
			if errors.Is(err, database.ErrNotFound) {
				return errNotFoundFn("CountrySubdivision %s", value.Subdivision.Get().Id)
			}

			return err
		}
	}

	if _, err := database.GetCountry(ctx, q, this.dialect, value.Country.Id); err != nil {
		if errors.Is(err, database.ErrNotFound) {
			return errNotFoundFn("Country %s", value.Country.Id)
		}

		return err
	}

	if value.Labels.Defined() {
		for _, referenced := range value.Labels.Get() {
			if _, err := database.GetLabel(ctx, q, this.dialect, referenced.Id); err != nil {
				if errors.Is(err, database.ErrNotFound) {
					return errNotFoundFn("Label %s", referenced.Id)
				}

				return err
			}
		}
	}

	return nil
}

// readMailingAddress reads a MailingAddress by ID, resolves its references, and validates it.
func readMailingAddress(ctx context.Context, q database.Querier, d database.Dialect, key id.ID) (mailing_address.MailingAddress, error) {
	row, err := database.GetMailingAddress(ctx, q, d, key)

	if errors.Is(err, database.ErrNotFound) {
		return mailing_address.MailingAddress{}, errNotFoundFn("MailingAddress %s", key)
	}

	if err != nil {
		return mailing_address.MailingAddress{}, err
	}

	actual := mailing_address.MailingAddress{
		Id:                row.Id,
		Name:              row.Name,
		Organization:      row.Organization,
		DependentLocality: row.DependentLocality,
		Locality:          row.Locality,
		PostalCode:        row.PostalCode,
		SortingCode:       row.SortingCode,
		Subdivision:       optioner.None[country.CountrySubdivision](),
		Country:           country.Country{},
		Labels:            optioner.None[[]label.Label](),
		ActivePeriod:      row.ActivePeriod,
	}

	if row.SubdivisionId.Defined() {
		subdivisionValue, err := readCountrySubdivision(ctx, q, d, row.SubdivisionId.Get())

		if err != nil {
			return mailing_address.MailingAddress{}, err
		}

		actual.Subdivision = optioner.Some(subdivisionValue)
	}

	countryValue, err := readCountry(ctx, q, d, row.CountryId)

	if err != nil {
		return mailing_address.MailingAddress{}, err
	}

	actual.Country = countryValue

	if row.LabelsIds.Defined() && len(row.LabelsIds.Get()) > 0 {
	}
	if row.LabelsIds.Defined() && len(row.LabelsIds.Get()) > 0 {
		labelsValues := make([]label.Label, 0, len(row.LabelsIds.Get()))

		for _, referenced := range row.LabelsIds.Get() {
			value, err := readLabel(ctx, q, d, referenced)

			if err != nil {
				return mailing_address.MailingAddress{}, err
			}

			labelsValues = append(labelsValues, value)
		}

		actual.Labels = optioner.Some(labelsValues)
	}

	actual.AddressLines = row.AddressLines

	actual.DeliveryInstructions = row.DeliveryInstructions

	if err := actual.Validate(); err != nil {
		return mailing_address.MailingAddress{}, errInvalidStoredFn("MailingAddress %s: %w", key, err)
	}

	return actual, nil
}
