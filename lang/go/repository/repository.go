// Package repository is the client-facing persistence layer: it validates
// models, assigns IDs, runs transactions, and resolves references, using the
// database package for the dialect-specific SQL. Accessors mirror the canonical
// package hierarchy: Repository.Location().Country(), Person().Name().CategorizedName().
//
// Source of truth: docs/adr/0006-repository-mirrors-package-hierarchy.md
package repository

import (
	"context"
	"database/sql"
	"fmt"
	"sync"

	modeltime "github.com/boundedinfinity/canonical-go/lang/go/canonical/measurement/time"
	"github.com/boundedinfinity/canonical-go/lang/go/database"
	"github.com/boundedinfinity/go-commoner/errorer"
)

var (
	// ErrNotFound is returned when a row does not exist. It wraps
	// database.ErrNotFound.
	ErrNotFound = errorer.New("not found")
	// ErrInvalidStored is returned when a stored row fails model validation.
	ErrInvalidStored = errorer.New("invalid stored model")
	// ErrInvalidId is returned when an operation needs an ID and none is set.
	ErrInvalidId = errorer.New("invalid id")

	errNotFoundFn      = errorer.Func(ErrNotFound, database.ErrNotFound)
	errInvalidStoredFn = errorer.Func(ErrInvalidStored)
	errInvalidIdFn     = errorer.Func(ErrInvalidId)
)

// store holds the connection and dialect shared by the Repository and every
// namespace.
type store struct {
	db      *sql.DB
	dialect database.Dialect
}

// Repository is the client-facing entry point for reading and writing models.
// Each directory of the canonical package tree is a namespace, reachable through
// an accessor named after it: Repository.Location(), Repository.Person().Name().
type Repository struct {
	store

	addressOnce sync.Once
	address     *addressNode

	credentialOnce sync.Once
	credential     *credentialNode

	identityOnce sync.Once
	identity     *identityNode

	labelOnce sync.Once
	label     *labelNode

	languageOnce sync.Once
	language     *languageNode

	locationOnce sync.Once
	location     *locationNode

	measurementOnce sync.Once
	measurement     *measurementNode

	personOnce sync.Once
	person     *personNode

	phoneOnce sync.Once
	phone     *phoneNode

	specificationOnce sync.Once
	specification     *specificationNode
}

// New returns a Repository writing to db with the given dialect.
func New(db *sql.DB, dialect database.Dialect) (*Repository, error) {
	if db == nil {
		return nil, fmt.Errorf("repository: nil database")
	}

	if _, err := dialect.DriverName(); err != nil {
		return nil, err
	}

	return &Repository{store: store{db: db, dialect: dialect}}, nil
}

// Address returns the address package namespace.
func (this *Repository) Address() *addressNode {
	this.addressOnce.Do(func() {
		this.address = &addressNode{store: this.store}
	})

	return this.address
}

// Credential returns the credential package namespace.
func (this *Repository) Credential() *credentialNode {
	this.credentialOnce.Do(func() {
		this.credential = &credentialNode{store: this.store}
	})

	return this.credential
}

// Identity returns the identity package namespace.
func (this *Repository) Identity() *identityNode {
	this.identityOnce.Do(func() {
		this.identity = &identityNode{store: this.store}
	})

	return this.identity
}

// Label returns the label package namespace, which proxies the Label model.
func (this *Repository) Label() *labelNode {
	this.labelOnce.Do(func() {
		this.label = &labelNode{store: this.store}
	})

	return this.label
}

// Language returns the language package namespace, which proxies the Language
// model.
func (this *Repository) Language() *languageNode {
	this.languageOnce.Do(func() {
		this.language = &languageNode{store: this.store}
	})

	return this.language
}

// Location returns the location package namespace.
func (this *Repository) Location() *locationNode {
	this.locationOnce.Do(func() {
		this.location = &locationNode{store: this.store}
	})

	return this.location
}

// Measurement returns the measurement package namespace.
func (this *Repository) Measurement() *measurementNode {
	this.measurementOnce.Do(func() {
		this.measurement = &measurementNode{store: this.store}
	})

	return this.measurement
}

// Person returns the person package namespace, which proxies the Person model.
func (this *Repository) Person() *personNode {
	this.personOnce.Do(func() {
		this.person = &personNode{store: this.store}
	})

	return this.person
}

// Phone returns the phone package namespace.
func (this *Repository) Phone() *phoneNode {
	this.phoneOnce.Do(func() {
		this.phone = &phoneNode{store: this.store}
	})

	return this.phone
}

// Specification returns the specification package namespace.
func (this *Repository) Specification() *specificationNode {
	this.specificationOnce.Do(func() {
		this.specification = &specificationNode{store: this.store}
	})

	return this.specification
}

// Init creates the tables for the models this repository serves, when they are
// missing. It may be called more than once.
func (this *Repository) Init(ctx context.Context) error {
	return this.ensureTables(ctx)
}

func (this *Repository) ensureTables(ctx context.Context) error {
	exists, err := database.TableExists(ctx, this.db, this.dialect, "label")

	if err != nil {
		return err
	}

	if !exists {
		if err := database.CreateLabelTables(ctx, this.db, this.dialect); err != nil {
			return err
		}
	}

	exists, err = database.TableExists(ctx, this.db, this.dialect, "label_group")

	if err != nil {
		return err
	}

	if !exists {
		if err := database.CreateLabelGroupTables(ctx, this.db, this.dialect); err != nil {
			return err
		}
	}

	exists, err = database.TableExists(ctx, this.db, this.dialect, "hl7_administrative_gender")

	if err != nil {
		return err
	}

	if !exists {
		if err := database.CreateHL7AdministrativeGenderTables(ctx, this.db, this.dialect); err != nil {
			return err
		}
	}

	exists, err = database.TableExists(ctx, this.db, this.dialect, "hl7_language")

	if err != nil {
		return err
	}

	if !exists {
		if err := database.CreateHL7LanguageTables(ctx, this.db, this.dialect); err != nil {
			return err
		}
	}

	exists, err = database.TableExists(ctx, this.db, this.dialect, "iso_iec_5218")

	if err != nil {
		return err
	}

	if !exists {
		if err := database.CreateISOIEC5218Tables(ctx, this.db, this.dialect); err != nil {
			return err
		}
	}

	exists, err = database.TableExists(ctx, this.db, this.dialect, "iso_639")

	if err != nil {
		return err
	}

	if !exists {
		if err := database.CreateISO639Tables(ctx, this.db, this.dialect); err != nil {
			return err
		}
	}

	exists, err = database.TableExists(ctx, this.db, this.dialect, "iso_3166")

	if err != nil {
		return err
	}

	if !exists {
		if err := database.CreateISO3166Tables(ctx, this.db, this.dialect); err != nil {
			return err
		}
	}

	exists, err = database.TableExists(ctx, this.db, this.dialect, "omb_spd_15")

	if err != nil {
		return err
	}

	if !exists {
		if err := database.CreateOMBSPD15Tables(ctx, this.db, this.dialect); err != nil {
			return err
		}
	}

	exists, err = database.TableExists(ctx, this.db, this.dialect, "cdc_race_and_ethnicity")

	if err != nil {
		return err
	}

	if !exists {
		if err := database.CreateCDCRaceAndEthnicityTables(ctx, this.db, this.dialect); err != nil {
			return err
		}
	}

	exists, err = database.TableExists(ctx, this.db, this.dialect, "ons_ethnic_group_2021")

	if err != nil {
		return err
	}

	if !exists {
		if err := database.CreateONSEthnicGroup2021Tables(ctx, this.db, this.dialect); err != nil {
			return err
		}
	}

	exists, err = database.TableExists(ctx, this.db, this.dialect, "country_code")

	if err != nil {
		return err
	}

	if !exists {
		if err := database.CreateCountryCodeTables(ctx, this.db, this.dialect); err != nil {
			return err
		}
	}

	exists, err = database.TableExists(ctx, this.db, this.dialect, "nist_handbook_44")

	if err != nil {
		return err
	}

	if !exists {
		if err := database.CreateNISTHandbook44Tables(ctx, this.db, this.dialect); err != nil {
			return err
		}
	}

	exists, err = database.TableExists(ctx, this.db, this.dialect, "ucum")

	if err != nil {
		return err
	}

	if !exists {
		if err := database.CreateUCUMTables(ctx, this.db, this.dialect); err != nil {
			return err
		}
	}

	exists, err = database.TableExists(ctx, this.db, this.dialect, "uk_weights_and_measures_act_1985")

	if err != nil {
		return err
	}

	if !exists {
		if err := database.CreateUKWeightsAndMeasuresAct1985Tables(ctx, this.db, this.dialect); err != nil {
			return err
		}
	}

	exists, err = database.TableExists(ctx, this.db, this.dialect, "ieee_260_1")

	if err != nil {
		return err
	}

	if !exists {
		if err := database.CreateIEEE2601Tables(ctx, this.db, this.dialect); err != nil {
			return err
		}
	}

	exists, err = database.TableExists(ctx, this.db, this.dialect, "iso_3166_2")

	if err != nil {
		return err
	}

	if !exists {
		if err := database.CreateISO31662Tables(ctx, this.db, this.dialect); err != nil {
			return err
		}
	}

	exists, err = database.TableExists(ctx, this.db, this.dialect, "length_unit")

	if err != nil {
		return err
	}

	if !exists {
		if err := database.CreateLengthUnitTables(ctx, this.db, this.dialect); err != nil {
			return err
		}
	}

	exists, err = database.TableExists(ctx, this.db, this.dialect, "mass_unit")

	if err != nil {
		return err
	}

	if !exists {
		if err := database.CreateMassUnitTables(ctx, this.db, this.dialect); err != nil {
			return err
		}
	}

	exists, err = database.TableExists(ctx, this.db, this.dialect, "date_category")

	if err != nil {
		return err
	}

	if !exists {
		if err := database.CreateDateCategoryTables(ctx, this.db, this.dialect); err != nil {
			return err
		}
	}

	exists, err = database.TableExists(ctx, this.db, this.dialect, "categorized_date")

	if err != nil {
		return err
	}

	if !exists {
		if err := database.CreateCategorizedDateTables(ctx, this.db, this.dialect); err != nil {
			return err
		}
	}

	exists, err = database.TableExists(ctx, this.db, this.dialect, "language")

	if err != nil {
		return err
	}

	if !exists {
		if err := database.CreateLanguageTables(ctx, this.db, this.dialect); err != nil {
			return err
		}
	}

	exists, err = database.TableExists(ctx, this.db, this.dialect, "country")

	if err != nil {
		return err
	}

	if !exists {
		if err := database.CreateCountryTables(ctx, this.db, this.dialect); err != nil {
			return err
		}
	}

	exists, err = database.TableExists(ctx, this.db, this.dialect, "country_subdivision")

	if err != nil {
		return err
	}

	if !exists {
		if err := database.CreateCountrySubdivisionTables(ctx, this.db, this.dialect); err != nil {
			return err
		}
	}

	exists, err = database.TableExists(ctx, this.db, this.dialect, "email_address")

	if err != nil {
		return err
	}

	if !exists {
		if err := database.CreateEmailAddressTables(ctx, this.db, this.dialect); err != nil {
			return err
		}
	}

	exists, err = database.TableExists(ctx, this.db, this.dialect, "mailing_address")

	if err != nil {
		return err
	}

	if !exists {
		if err := database.CreateMailingAddressTables(ctx, this.db, this.dialect); err != nil {
			return err
		}
	}

	exists, err = database.TableExists(ctx, this.db, this.dialect, "prefix_category")

	if err != nil {
		return err
	}

	if !exists {
		if err := database.CreatePrefixCategoryTables(ctx, this.db, this.dialect); err != nil {
			return err
		}
	}

	exists, err = database.TableExists(ctx, this.db, this.dialect, "suffix_category")

	if err != nil {
		return err
	}

	if !exists {
		if err := database.CreateSuffixCategoryTables(ctx, this.db, this.dialect); err != nil {
			return err
		}
	}

	exists, err = database.TableExists(ctx, this.db, this.dialect, "prefix")

	if err != nil {
		return err
	}

	if !exists {
		if err := database.CreatePrefixTables(ctx, this.db, this.dialect); err != nil {
			return err
		}
	}

	exists, err = database.TableExists(ctx, this.db, this.dialect, "suffix")

	if err != nil {
		return err
	}

	if !exists {
		if err := database.CreateSuffixTables(ctx, this.db, this.dialect); err != nil {
			return err
		}
	}

	exists, err = database.TableExists(ctx, this.db, this.dialect, "affix_formatter")

	if err != nil {
		return err
	}

	if !exists {
		if err := database.CreateAffixFormatterTables(ctx, this.db, this.dialect); err != nil {
			return err
		}
	}

	exists, err = database.TableExists(ctx, this.db, this.dialect, "name_category")

	if err != nil {
		return err
	}

	if !exists {
		if err := database.CreateNameCategoryTables(ctx, this.db, this.dialect); err != nil {
			return err
		}
	}

	exists, err = database.TableExists(ctx, this.db, this.dialect, "name")

	if err != nil {
		return err
	}

	if !exists {
		if err := database.CreateNameTables(ctx, this.db, this.dialect); err != nil {
			return err
		}
	}

	exists, err = database.TableExists(ctx, this.db, this.dialect, "categorized_name")

	if err != nil {
		return err
	}

	if !exists {
		if err := database.CreateCategorizedNameTables(ctx, this.db, this.dialect); err != nil {
			return err
		}
	}

	exists, err = database.TableExists(ctx, this.db, this.dialect, "name_formatter")

	if err != nil {
		return err
	}

	if !exists {
		if err := database.CreateNameFormatterTables(ctx, this.db, this.dialect); err != nil {
			return err
		}
	}

	exists, err = database.TableExists(ctx, this.db, this.dialect, "sex")

	if err != nil {
		return err
	}

	if !exists {
		if err := database.CreateSexTables(ctx, this.db, this.dialect); err != nil {
			return err
		}
	}

	exists, err = database.TableExists(ctx, this.db, this.dialect, "ethnicity")

	if err != nil {
		return err
	}

	if !exists {
		if err := database.CreateEthnicityTables(ctx, this.db, this.dialect); err != nil {
			return err
		}
	}

	exists, err = database.TableExists(ctx, this.db, this.dialect, "person")

	if err != nil {
		return err
	}

	if !exists {
		if err := database.CreatePersonTables(ctx, this.db, this.dialect); err != nil {
			return err
		}
	}

	exists, err = database.TableExists(ctx, this.db, this.dialect, "faceprint")

	if err != nil {
		return err
	}

	if !exists {
		if err := database.CreateFaceprintTables(ctx, this.db, this.dialect); err != nil {
			return err
		}
	}

	exists, err = database.TableExists(ctx, this.db, this.dialect, "fingerprint")

	if err != nil {
		return err
	}

	if !exists {
		if err := database.CreateFingerprintTables(ctx, this.db, this.dialect); err != nil {
			return err
		}
	}

	exists, err = database.TableExists(ctx, this.db, this.dialect, "identity_provider")

	if err != nil {
		return err
	}

	if !exists {
		if err := database.CreateIdentityProviderTables(ctx, this.db, this.dialect); err != nil {
			return err
		}
	}

	exists, err = database.TableExists(ctx, this.db, this.dialect, "access_token")

	if err != nil {
		return err
	}

	if !exists {
		if err := database.CreateAccessTokenTables(ctx, this.db, this.dialect); err != nil {
			return err
		}
	}

	exists, err = database.TableExists(ctx, this.db, this.dialect, "bearer_token")

	if err != nil {
		return err
	}

	if !exists {
		if err := database.CreateBearerTokenTables(ctx, this.db, this.dialect); err != nil {
			return err
		}
	}

	exists, err = database.TableExists(ctx, this.db, this.dialect, "refresh_token")

	if err != nil {
		return err
	}

	if !exists {
		if err := database.CreateRefreshTokenTables(ctx, this.db, this.dialect); err != nil {
			return err
		}
	}

	exists, err = database.TableExists(ctx, this.db, this.dialect, "challenge_data")

	if err != nil {
		return err
	}

	if !exists {
		if err := database.CreateChallengeDataTables(ctx, this.db, this.dialect); err != nil {
			return err
		}
	}

	exists, err = database.TableExists(ctx, this.db, this.dialect, "driver_license")

	if err != nil {
		return err
	}

	if !exists {
		if err := database.CreateDriverLicenseTables(ctx, this.db, this.dialect); err != nil {
			return err
		}
	}

	exists, err = database.TableExists(ctx, this.db, this.dialect, "passport")

	if err != nil {
		return err
	}

	if !exists {
		if err := database.CreatePassportTables(ctx, this.db, this.dialect); err != nil {
			return err
		}
	}

	exists, err = database.TableExists(ctx, this.db, this.dialect, "username_password")

	if err != nil {
		return err
	}

	if !exists {
		if err := database.CreateUsernamePasswordTables(ctx, this.db, this.dialect); err != nil {
			return err
		}
	}

	exists, err = database.TableExists(ctx, this.db, this.dialect, "phone_number")

	if err != nil {
		return err
	}

	if !exists {
		if err := database.CreatePhoneNumberTables(ctx, this.db, this.dialect); err != nil {
			return err
		}
	}

	exists, err = database.TableExists(ctx, this.db, this.dialect, "pretty_good_privacy_key_algorithm")

	if err != nil {
		return err
	}

	if !exists {
		if err := database.CreatePrettyGoodPrivacyKeyAlgorithmTables(ctx, this.db, this.dialect); err != nil {
			return err
		}
	}

	exists, err = database.TableExists(ctx, this.db, this.dialect, "secure_shell_key_algorithm")

	if err != nil {
		return err
	}

	if !exists {
		if err := database.CreateSecureShellKeyAlgorithmTables(ctx, this.db, this.dialect); err != nil {
			return err
		}
	}

	exists, err = database.TableExists(ctx, this.db, this.dialect, "pretty_good_privacy_key_pair")

	if err != nil {
		return err
	}

	if !exists {
		if err := database.CreatePrettyGoodPrivacyKeyPairTables(ctx, this.db, this.dialect); err != nil {
			return err
		}
	}

	exists, err = database.TableExists(ctx, this.db, this.dialect, "secure_shell_key_pair")

	if err != nil {
		return err
	}

	if !exists {
		if err := database.CreateSecureShellKeyPairTables(ctx, this.db, this.dialect); err != nil {
			return err
		}
	}

	return nil
}

func (this store) withTx(ctx context.Context, fn func(q database.Querier) error) error {
	tx, err := this.db.BeginTx(ctx, nil)

	if err != nil {
		return err
	}

	if err := fn(tx); err != nil {
		tx.Rollback()
		return err
	}

	return tx.Commit()
}

// mustParseDate reads a stored Date, which was written from a validated model.
func mustParseDate(raw string) modeltime.Date {
	value, err := modeltime.ParseDate(raw)

	if err != nil {
		panic(err)
	}

	return value
}
