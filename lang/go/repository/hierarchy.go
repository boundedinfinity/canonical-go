package repository

// Source of truth: docs/adr/0006-repository-mirrors-package-hierarchy.md

import (
	"context"
	"github.com/boundedinfinity/canonical-go/lang/go/resolve"
	"sync"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/id"
	label "github.com/boundedinfinity/canonical-go/lang/go/canonical/label"
	language "github.com/boundedinfinity/canonical-go/lang/go/canonical/language"
	country "github.com/boundedinfinity/canonical-go/lang/go/canonical/location/country"
	person "github.com/boundedinfinity/canonical-go/lang/go/canonical/person"
	name "github.com/boundedinfinity/canonical-go/lang/go/canonical/person/name"
	phone_number "github.com/boundedinfinity/canonical-go/lang/go/canonical/phone/phone-number"
	iso_3166 "github.com/boundedinfinity/canonical-go/lang/go/canonical/specification/iso/iso-3166"
	iso_3166_2 "github.com/boundedinfinity/canonical-go/lang/go/canonical/specification/iso/iso-3166-2"
	iso_639 "github.com/boundedinfinity/canonical-go/lang/go/canonical/specification/iso/iso-639"
	iso_iec_5218 "github.com/boundedinfinity/canonical-go/lang/go/canonical/specification/iso/iso-iec-5218"
	ucum "github.com/boundedinfinity/canonical-go/lang/go/canonical/specification/ucum"
)

// addressNode mirrors one directory of the canonical package tree.
type addressNode struct {
	store

	emailAddressOnce sync.Once
	emailAddress     *emailAddressRepository

	mailingAddressOnce sync.Once
	mailingAddress     *mailingAddressRepository
}

// EmailAddress returns the EmailAddress operations.
func (this *addressNode) EmailAddress() *emailAddressRepository {
	this.emailAddressOnce.Do(func() {
		this.emailAddress = &emailAddressRepository{store: this.store}
	})

	return this.emailAddress
}

// MailingAddress returns the MailingAddress operations.
func (this *addressNode) MailingAddress() *mailingAddressRepository {
	this.mailingAddressOnce.Do(func() {
		this.mailingAddress = &mailingAddressRepository{store: this.store}
	})

	return this.mailingAddress
}

// biometricNode mirrors one directory of the canonical package tree.
type biometricNode struct {
	store

	faceprintOnce sync.Once
	faceprint     *faceprintRepository

	fingerprintOnce sync.Once
	fingerprint     *fingerprintRepository
}

// Faceprint returns the Faceprint operations.
func (this *biometricNode) Faceprint() *faceprintRepository {
	this.faceprintOnce.Do(func() {
		this.faceprint = &faceprintRepository{store: this.store}
	})

	return this.faceprint
}

// Fingerprint returns the Fingerprint operations.
func (this *biometricNode) Fingerprint() *fingerprintRepository {
	this.fingerprintOnce.Do(func() {
		this.fingerprint = &fingerprintRepository{store: this.store}
	})

	return this.fingerprint
}

// credentialNode mirrors one directory of the canonical package tree.
type credentialNode struct {
	store

	biometricOnce sync.Once
	biometric     *biometricNode

	digitalOnce sync.Once
	digital     *digitalNode

	physicalOnce sync.Once
	physical     *physicalNode
}

// Biometric returns the biometric namespace.
func (this *credentialNode) Biometric() *biometricNode {
	this.biometricOnce.Do(func() {
		this.biometric = &biometricNode{store: this.store}
	})

	return this.biometric
}

// Digital returns the digital namespace.
func (this *credentialNode) Digital() *digitalNode {
	this.digitalOnce.Do(func() {
		this.digital = &digitalNode{store: this.store}
	})

	return this.digital
}

// Physical returns the physical document namespace.
func (this *credentialNode) Physical() *physicalNode {
	this.physicalOnce.Do(func() {
		this.physical = &physicalNode{store: this.store}
	})

	return this.physical
}

// physicalNode mirrors one directory of the canonical package tree.
type physicalNode struct {
	store

	driverLicenseOnce sync.Once
	driverLicense     *driverLicenseRepository

	passportOnce sync.Once
	passport     *passportRepository
}

// DriverLicense returns the DriverLicense operations.
func (this *physicalNode) DriverLicense() *driverLicenseRepository {
	this.driverLicenseOnce.Do(func() {
		this.driverLicense = &driverLicenseRepository{store: this.store}
	})

	return this.driverLicense
}

// Passport returns the Passport operations.
func (this *physicalNode) Passport() *passportRepository {
	this.passportOnce.Do(func() {
		this.passport = &passportRepository{store: this.store}
	})

	return this.passport
}

// digitalNode mirrors one directory of the canonical package tree.
type digitalNode struct {
	store

	accessTokenOnce sync.Once
	accessToken     *accessTokenRepository

	bearerTokenOnce sync.Once
	bearerToken     *bearerTokenRepository

	refreshTokenOnce sync.Once
	refreshToken     *refreshTokenRepository

	challengeDataOnce sync.Once
	challengeData     *challengeDataRepository

	usernamePasswordOnce sync.Once
	usernamePassword     *usernamePasswordRepository

	prettyGoodPrivacyKeyAlgorithmOnce sync.Once
	prettyGoodPrivacyKeyAlgorithm     *prettyGoodPrivacyKeyAlgorithmRepository

	secureShellKeyAlgorithmOnce sync.Once
	secureShellKeyAlgorithm     *secureShellKeyAlgorithmRepository

	prettyGoodPrivacyKeyPairOnce sync.Once
	prettyGoodPrivacyKeyPair     *prettyGoodPrivacyKeyPairRepository

	secureShellKeyPairOnce sync.Once
	secureShellKeyPair     *secureShellKeyPairRepository
}

// ChallengeData returns the ChallengeData operations.
func (this *digitalNode) ChallengeData() *challengeDataRepository {
	this.challengeDataOnce.Do(func() {
		this.challengeData = &challengeDataRepository{store: this.store}
	})

	return this.challengeData
}

// UsernamePassword returns the UsernamePassword operations.
func (this *digitalNode) UsernamePassword() *usernamePasswordRepository {
	this.usernamePasswordOnce.Do(func() {
		this.usernamePassword = &usernamePasswordRepository{store: this.store}
	})

	return this.usernamePassword
}

// AccessToken returns the AccessToken operations.
func (this *digitalNode) AccessToken() *accessTokenRepository {
	this.accessTokenOnce.Do(func() {
		this.accessToken = &accessTokenRepository{store: this.store}
	})

	return this.accessToken
}

// BearerToken returns the BearerToken operations.
func (this *digitalNode) BearerToken() *bearerTokenRepository {
	this.bearerTokenOnce.Do(func() {
		this.bearerToken = &bearerTokenRepository{store: this.store}
	})

	return this.bearerToken
}

// RefreshToken returns the RefreshToken operations.
func (this *digitalNode) RefreshToken() *refreshTokenRepository {
	this.refreshTokenOnce.Do(func() {
		this.refreshToken = &refreshTokenRepository{store: this.store}
	})

	return this.refreshToken
}

// PrettyGoodPrivacyKeyAlgorithm returns the PrettyGoodPrivacyKeyAlgorithm
// operations.
func (this *digitalNode) PrettyGoodPrivacyKeyAlgorithm() *prettyGoodPrivacyKeyAlgorithmRepository {
	this.prettyGoodPrivacyKeyAlgorithmOnce.Do(func() {
		this.prettyGoodPrivacyKeyAlgorithm = &prettyGoodPrivacyKeyAlgorithmRepository{store: this.store}
	})

	return this.prettyGoodPrivacyKeyAlgorithm
}

// SecureShellKeyAlgorithm returns the SecureShellKeyAlgorithm operations.
func (this *digitalNode) SecureShellKeyAlgorithm() *secureShellKeyAlgorithmRepository {
	this.secureShellKeyAlgorithmOnce.Do(func() {
		this.secureShellKeyAlgorithm = &secureShellKeyAlgorithmRepository{store: this.store}
	})

	return this.secureShellKeyAlgorithm
}

// PrettyGoodPrivacyKeyPair returns the PrettyGoodPrivacyKeyPair operations.
func (this *digitalNode) PrettyGoodPrivacyKeyPair() *prettyGoodPrivacyKeyPairRepository {
	this.prettyGoodPrivacyKeyPairOnce.Do(func() {
		this.prettyGoodPrivacyKeyPair = &prettyGoodPrivacyKeyPairRepository{store: this.store}
	})

	return this.prettyGoodPrivacyKeyPair
}

// SecureShellKeyPair returns the SecureShellKeyPair operations.
func (this *digitalNode) SecureShellKeyPair() *secureShellKeyPairRepository {
	this.secureShellKeyPairOnce.Do(func() {
		this.secureShellKeyPair = &secureShellKeyPairRepository{store: this.store}
	})

	return this.secureShellKeyPair
}

// identityNode mirrors one directory of the canonical package tree.
type identityNode struct {
	store

	identityProviderOnce sync.Once
	identityProvider     *identityProviderRepository
}

// IdentityProvider returns the IdentityProvider operations.
func (this *identityNode) IdentityProvider() *identityProviderRepository {
	this.identityProviderOnce.Do(func() {
		this.identityProvider = &identityProviderRepository{store: this.store}
	})

	return this.identityProvider
}

// labelNode mirrors one directory of the canonical package tree.
var _ resolve.Resolver[id.ID, label.Label] = (*labelNode)(nil)

type labelNode struct {
	store

	labelGroupOnce sync.Once
	labelGroup     *labelGroupRepository

	labelOnce sync.Once
	label     *labelRepository
}

// LabelGroup returns the LabelGroup operations.
func (this *labelNode) LabelGroup() *labelGroupRepository {
	this.labelGroupOnce.Do(func() {
		this.labelGroup = &labelGroupRepository{store: this.store}
	})

	return this.labelGroup
}

// Label returns the Label operations.
func (this *labelNode) Label() *labelRepository {
	this.labelOnce.Do(func() {
		this.label = &labelRepository{store: this.store}
	})

	return this.label
}

// Save proxies the Label namespace.
func (this *labelNode) Save(ctx context.Context, value label.Label) (label.Label, error) {
	return this.Label().Save(ctx, value)
}

// Get proxies the Label namespace.
func (this *labelNode) Get(ctx context.Context, key id.ID) (label.Label, error) {
	return this.Label().Get(ctx, key)
}

// Delete proxies the Label namespace.
func (this *labelNode) Delete(ctx context.Context, key id.ID) error {
	return this.Label().Delete(ctx, key)
}

// Resolve proxies the Label namespace.
func (this *labelNode) Resolve(key id.ID) (label.Label, error) {
	return this.Label().Resolve(key)
}

// Find proxies the Label namespace's query.
func (this *labelNode) Find(ctx context.Context, filter LabelQuery) ([]label.Label, error) {
	return this.Label().Find(ctx, filter)
}

// Load proxies the Label namespace's data-set loader.
func (this *labelNode) Load(ctx context.Context) error {
	return this.Label().Load(ctx)
}

// languageNode mirrors one directory of the canonical package tree.
var _ resolve.Resolver[id.ID, language.Language] = (*languageNode)(nil)

type languageNode struct {
	store

	languageOnce sync.Once
	language     *languageRepository
}

// Language returns the Language operations.
func (this *languageNode) Language() *languageRepository {
	this.languageOnce.Do(func() {
		this.language = &languageRepository{store: this.store}
	})

	return this.language
}

// Save proxies the Language namespace.
func (this *languageNode) Save(ctx context.Context, value language.Language) (language.Language, error) {
	return this.Language().Save(ctx, value)
}

// Get proxies the Language namespace.
func (this *languageNode) Get(ctx context.Context, key id.ID) (language.Language, error) {
	return this.Language().Get(ctx, key)
}

// Delete proxies the Language namespace.
func (this *languageNode) Delete(ctx context.Context, key id.ID) error {
	return this.Language().Delete(ctx, key)
}

// Resolve proxies the Language namespace.
func (this *languageNode) Resolve(key id.ID) (language.Language, error) {
	return this.Language().Resolve(key)
}

// locationNode mirrors one directory of the canonical package tree.
type locationNode struct {
	store

	countryOnce sync.Once
	country     *countryNode
}

// Country returns the Country operations.
func (this *locationNode) Country() *countryNode {
	this.countryOnce.Do(func() {
		this.country = &countryNode{store: this.store}
	})

	return this.country
}

// countryNode mirrors one directory of the canonical package tree.
var _ resolve.Resolver[id.ID, country.Country] = (*countryNode)(nil)

type countryNode struct {
	store

	countryOnce sync.Once
	country     *countryRepository

	countrySubdivisionOnce sync.Once
	countrySubdivision     *countrySubdivisionRepository
}

// Country returns the Country operations.
func (this *countryNode) Country() *countryRepository {
	this.countryOnce.Do(func() {
		this.country = &countryRepository{store: this.store}
	})

	return this.country
}

// CountrySubdivision returns the CountrySubdivision operations.
func (this *countryNode) CountrySubdivision() *countrySubdivisionRepository {
	this.countrySubdivisionOnce.Do(func() {
		this.countrySubdivision = &countrySubdivisionRepository{store: this.store}
	})

	return this.countrySubdivision
}

// Save proxies the Country namespace.
func (this *countryNode) Save(ctx context.Context, value country.Country) (country.Country, error) {
	return this.Country().Save(ctx, value)
}

// Get proxies the Country namespace.
func (this *countryNode) Get(ctx context.Context, key id.ID) (country.Country, error) {
	return this.Country().Get(ctx, key)
}

// Delete proxies the Country namespace.
func (this *countryNode) Delete(ctx context.Context, key id.ID) error {
	return this.Country().Delete(ctx, key)
}

// Resolve proxies the Country namespace.
func (this *countryNode) Resolve(key id.ID) (country.Country, error) {
	return this.Country().Resolve(key)
}

// measurementNode mirrors one directory of the canonical package tree.
type measurementNode struct {
	store

	lengthOnce sync.Once
	length     *lengthNode

	massOnce sync.Once
	mass     *massNode

	timeOnce sync.Once
	time     *timeNode
}

// Length returns the Length operations.
func (this *measurementNode) Length() *lengthNode {
	this.lengthOnce.Do(func() {
		this.length = &lengthNode{store: this.store}
	})

	return this.length
}

// Mass returns the Mass operations.
func (this *measurementNode) Mass() *massNode {
	this.massOnce.Do(func() {
		this.mass = &massNode{store: this.store}
	})

	return this.mass
}

// Time returns the Time operations.
func (this *measurementNode) Time() *timeNode {
	this.timeOnce.Do(func() {
		this.time = &timeNode{store: this.store}
	})

	return this.time
}

// lengthNode mirrors one directory of the canonical package tree.
type lengthNode struct {
	store

	lengthUnitOnce sync.Once
	lengthUnit     *lengthUnitRepository
}

// LengthUnit returns the LengthUnit operations.
func (this *lengthNode) LengthUnit() *lengthUnitRepository {
	this.lengthUnitOnce.Do(func() {
		this.lengthUnit = &lengthUnitRepository{store: this.store}
	})

	return this.lengthUnit
}

// massNode mirrors one directory of the canonical package tree.
type massNode struct {
	store

	massUnitOnce sync.Once
	massUnit     *massUnitRepository
}

// MassUnit returns the MassUnit operations.
func (this *massNode) MassUnit() *massUnitRepository {
	this.massUnitOnce.Do(func() {
		this.massUnit = &massUnitRepository{store: this.store}
	})

	return this.massUnit
}

// timeNode mirrors one directory of the canonical package tree.
type timeNode struct {
	store

	dateCategoryOnce sync.Once
	dateCategory     *dateCategoryRepository

	categorizedDateOnce sync.Once
	categorizedDate     *categorizedDateRepository
}

// DateCategory returns the DateCategory operations.
func (this *timeNode) DateCategory() *dateCategoryRepository {
	this.dateCategoryOnce.Do(func() {
		this.dateCategory = &dateCategoryRepository{store: this.store}
	})

	return this.dateCategory
}

// CategorizedDate returns the CategorizedDate operations.
func (this *timeNode) CategorizedDate() *categorizedDateRepository {
	this.categorizedDateOnce.Do(func() {
		this.categorizedDate = &categorizedDateRepository{store: this.store}
	})

	return this.categorizedDate
}

// personNode mirrors one directory of the canonical package tree.
var _ resolve.Resolver[id.ID, person.Person] = (*personNode)(nil)

type personNode struct {
	store

	personOnce sync.Once
	person     *personRepository

	sexOnce sync.Once
	sex     *sexRepository

	ethnicityOnce sync.Once
	ethnicity     *ethnicityRepository

	affixOnce sync.Once
	affix     *affixNode

	nameOnce sync.Once
	name     *nameNode
}

// Person returns the Person operations.
func (this *personNode) Person() *personRepository {
	this.personOnce.Do(func() {
		this.person = &personRepository{store: this.store}
	})

	return this.person
}

// Sex returns the Sex operations.
func (this *personNode) Sex() *sexRepository {
	this.sexOnce.Do(func() {
		this.sex = &sexRepository{store: this.store}
	})

	return this.sex
}

// Ethnicity returns the Ethnicity operations.
func (this *personNode) Ethnicity() *ethnicityRepository {
	this.ethnicityOnce.Do(func() {
		this.ethnicity = &ethnicityRepository{store: this.store}
	})

	return this.ethnicity
}

// Affix returns the Affix operations.
func (this *personNode) Affix() *affixNode {
	this.affixOnce.Do(func() {
		this.affix = &affixNode{store: this.store}
	})

	return this.affix
}

// Name returns the Name operations.
func (this *personNode) Name() *nameNode {
	this.nameOnce.Do(func() {
		this.name = &nameNode{store: this.store}
	})

	return this.name
}

// Save proxies the Person namespace.
func (this *personNode) Save(ctx context.Context, value person.Person) (person.Person, error) {
	return this.Person().Save(ctx, value)
}

// Get proxies the Person namespace.
func (this *personNode) Get(ctx context.Context, key id.ID) (person.Person, error) {
	return this.Person().Get(ctx, key)
}

// Delete proxies the Person namespace.
func (this *personNode) Delete(ctx context.Context, key id.ID) error {
	return this.Person().Delete(ctx, key)
}

// Resolve proxies the Person namespace.
func (this *personNode) Resolve(key id.ID) (person.Person, error) {
	return this.Person().Resolve(key)
}

// affixNode mirrors one directory of the canonical package tree.
type affixNode struct {
	store

	prefixOnce sync.Once
	prefix     *prefixRepository

	suffixOnce sync.Once
	suffix     *suffixRepository

	prefixCategoryOnce sync.Once
	prefixCategory     *prefixCategoryRepository

	suffixCategoryOnce sync.Once
	suffixCategory     *suffixCategoryRepository

	affixFormatterOnce sync.Once
	affixFormatter     *affixFormatterRepository
}

// Prefix returns the Prefix operations.
func (this *affixNode) Prefix() *prefixRepository {
	this.prefixOnce.Do(func() {
		this.prefix = &prefixRepository{store: this.store}
	})

	return this.prefix
}

// Suffix returns the Suffix operations.
func (this *affixNode) Suffix() *suffixRepository {
	this.suffixOnce.Do(func() {
		this.suffix = &suffixRepository{store: this.store}
	})

	return this.suffix
}

// PrefixCategory returns the PrefixCategory operations.
func (this *affixNode) PrefixCategory() *prefixCategoryRepository {
	this.prefixCategoryOnce.Do(func() {
		this.prefixCategory = &prefixCategoryRepository{store: this.store}
	})

	return this.prefixCategory
}

// SuffixCategory returns the SuffixCategory operations.
func (this *affixNode) SuffixCategory() *suffixCategoryRepository {
	this.suffixCategoryOnce.Do(func() {
		this.suffixCategory = &suffixCategoryRepository{store: this.store}
	})

	return this.suffixCategory
}

// AffixFormatter returns the AffixFormatter operations.
func (this *affixNode) AffixFormatter() *affixFormatterRepository {
	this.affixFormatterOnce.Do(func() {
		this.affixFormatter = &affixFormatterRepository{store: this.store}
	})

	return this.affixFormatter
}

// nameNode mirrors one directory of the canonical package tree.
var _ resolve.Resolver[id.ID, name.Name] = (*nameNode)(nil)

type nameNode struct {
	store

	nameOnce sync.Once
	name     *nameRepository

	nameCategoryOnce sync.Once
	nameCategory     *nameCategoryRepository

	categorizedNameOnce sync.Once
	categorizedName     *categorizedNameRepository

	nameFormatterOnce sync.Once
	nameFormatter     *nameFormatterRepository
}

// Name returns the Name operations.
func (this *nameNode) Name() *nameRepository {
	this.nameOnce.Do(func() {
		this.name = &nameRepository{store: this.store}
	})

	return this.name
}

// NameCategory returns the NameCategory operations.
func (this *nameNode) NameCategory() *nameCategoryRepository {
	this.nameCategoryOnce.Do(func() {
		this.nameCategory = &nameCategoryRepository{store: this.store}
	})

	return this.nameCategory
}

// CategorizedName returns the CategorizedName operations.
func (this *nameNode) CategorizedName() *categorizedNameRepository {
	this.categorizedNameOnce.Do(func() {
		this.categorizedName = &categorizedNameRepository{store: this.store}
	})

	return this.categorizedName
}

// NameFormatter returns the NameFormatter operations.
func (this *nameNode) NameFormatter() *nameFormatterRepository {
	this.nameFormatterOnce.Do(func() {
		this.nameFormatter = &nameFormatterRepository{store: this.store}
	})

	return this.nameFormatter
}

// Save proxies the Name namespace.
func (this *nameNode) Save(ctx context.Context, value name.Name) (name.Name, error) {
	return this.Name().Save(ctx, value)
}

// Get proxies the Name namespace.
func (this *nameNode) Get(ctx context.Context, key id.ID) (name.Name, error) {
	return this.Name().Get(ctx, key)
}

// Delete proxies the Name namespace.
func (this *nameNode) Delete(ctx context.Context, key id.ID) error {
	return this.Name().Delete(ctx, key)
}

// Resolve proxies the Name namespace.
func (this *nameNode) Resolve(key id.ID) (name.Name, error) {
	return this.Name().Resolve(key)
}

// phoneNode mirrors one directory of the canonical package tree.
type phoneNode struct {
	store

	phoneNumberOnce sync.Once
	phoneNumber     *phoneNumberNode
}

// PhoneNumber returns the PhoneNumber operations.
func (this *phoneNode) PhoneNumber() *phoneNumberNode {
	this.phoneNumberOnce.Do(func() {
		this.phoneNumber = &phoneNumberNode{store: this.store}
	})

	return this.phoneNumber
}

// phoneNumberNode mirrors one directory of the canonical package tree.
var _ resolve.Resolver[id.ID, phone_number.PhoneNumber] = (*phoneNumberNode)(nil)

type phoneNumberNode struct {
	store

	phoneNumberOnce sync.Once
	phoneNumber     *phoneNumberRepository
}

// PhoneNumber returns the PhoneNumber operations.
func (this *phoneNumberNode) PhoneNumber() *phoneNumberRepository {
	this.phoneNumberOnce.Do(func() {
		this.phoneNumber = &phoneNumberRepository{store: this.store}
	})

	return this.phoneNumber
}

// Save proxies the PhoneNumber namespace.
func (this *phoneNumberNode) Save(ctx context.Context, value phone_number.PhoneNumber) (phone_number.PhoneNumber, error) {
	return this.PhoneNumber().Save(ctx, value)
}

// Get proxies the PhoneNumber namespace.
func (this *phoneNumberNode) Get(ctx context.Context, key id.ID) (phone_number.PhoneNumber, error) {
	return this.PhoneNumber().Get(ctx, key)
}

// Delete proxies the PhoneNumber namespace.
func (this *phoneNumberNode) Delete(ctx context.Context, key id.ID) error {
	return this.PhoneNumber().Delete(ctx, key)
}

// Resolve proxies the PhoneNumber namespace.
func (this *phoneNumberNode) Resolve(key id.ID) (phone_number.PhoneNumber, error) {
	return this.PhoneNumber().Resolve(key)
}

// specificationNode mirrors one directory of the canonical package tree.
type specificationNode struct {
	store

	cDCOnce sync.Once
	cDC     *cdcNode

	commonwealthSportOnce sync.Once
	commonwealthSport     *commonwealthSportNode

	hL7Once sync.Once
	hL7     *hl7Node

	iEEEOnce sync.Once
	iEEE     *ieeeNode

	iSOOnce sync.Once
	iSO     *isoNode

	nISTOnce sync.Once
	nIST     *nistNode

	oMBOnce sync.Once
	oMB     *ombNode

	uCUMOnce sync.Once
	uCUM     *ucumNode

	uKOnce sync.Once
	uK     *ukNode
}

// CDC returns the CDC operations.
func (this *specificationNode) CDC() *cdcNode {
	this.cDCOnce.Do(func() {
		this.cDC = &cdcNode{store: this.store}
	})

	return this.cDC
}

// CommonwealthSport returns the CommonwealthSport operations.
func (this *specificationNode) CommonwealthSport() *commonwealthSportNode {
	this.commonwealthSportOnce.Do(func() {
		this.commonwealthSport = &commonwealthSportNode{store: this.store}
	})

	return this.commonwealthSport
}

// HL7 returns the HL7 operations.
func (this *specificationNode) HL7() *hl7Node {
	this.hL7Once.Do(func() {
		this.hL7 = &hl7Node{store: this.store}
	})

	return this.hL7
}

// IEEE returns the IEEE operations.
func (this *specificationNode) IEEE() *ieeeNode {
	this.iEEEOnce.Do(func() {
		this.iEEE = &ieeeNode{store: this.store}
	})

	return this.iEEE
}

// ISO returns the ISO operations.
func (this *specificationNode) ISO() *isoNode {
	this.iSOOnce.Do(func() {
		this.iSO = &isoNode{store: this.store}
	})

	return this.iSO
}

// NIST returns the NIST operations.
func (this *specificationNode) NIST() *nistNode {
	this.nISTOnce.Do(func() {
		this.nIST = &nistNode{store: this.store}
	})

	return this.nIST
}

// OMB returns the OMB operations.
func (this *specificationNode) OMB() *ombNode {
	this.oMBOnce.Do(func() {
		this.oMB = &ombNode{store: this.store}
	})

	return this.oMB
}

// UCUM returns the UCUM operations.
func (this *specificationNode) UCUM() *ucumNode {
	this.uCUMOnce.Do(func() {
		this.uCUM = &ucumNode{store: this.store}
	})

	return this.uCUM
}

// UK returns the UK operations.
func (this *specificationNode) UK() *ukNode {
	this.uKOnce.Do(func() {
		this.uK = &ukNode{store: this.store}
	})

	return this.uK
}

// cdcNode mirrors one directory of the canonical package tree.
type cdcNode struct {
	store

	cDCRaceAndEthnicityOnce sync.Once
	cDCRaceAndEthnicity     *cdcRaceAndEthnicityRepository
}

// CDCRaceAndEthnicity returns the CDCRaceAndEthnicity operations.
func (this *cdcNode) CDCRaceAndEthnicity() *cdcRaceAndEthnicityRepository {
	this.cDCRaceAndEthnicityOnce.Do(func() {
		this.cDCRaceAndEthnicity = &cdcRaceAndEthnicityRepository{store: this.store}
	})

	return this.cDCRaceAndEthnicity
}

// commonwealthSportNode mirrors one directory of the canonical package tree.
type commonwealthSportNode struct {
	store

	countryCodeOnce sync.Once
	countryCode     *countryCodeRepository
}

// CountryCode returns the CountryCode operations.
func (this *commonwealthSportNode) CountryCode() *countryCodeRepository {
	this.countryCodeOnce.Do(func() {
		this.countryCode = &countryCodeRepository{store: this.store}
	})

	return this.countryCode
}

// hl7Node mirrors one directory of the canonical package tree.
type hl7Node struct {
	store

	hL7AdministrativeGenderOnce sync.Once
	hL7AdministrativeGender     *hl7AdministrativeGenderRepository

	hL7LanguageOnce sync.Once
	hL7Language     *hl7LanguageRepository
}

// HL7AdministrativeGender returns the HL7AdministrativeGender operations.
func (this *hl7Node) HL7AdministrativeGender() *hl7AdministrativeGenderRepository {
	this.hL7AdministrativeGenderOnce.Do(func() {
		this.hL7AdministrativeGender = &hl7AdministrativeGenderRepository{store: this.store}
	})

	return this.hL7AdministrativeGender
}

// HL7Language returns the HL7Language operations.
func (this *hl7Node) HL7Language() *hl7LanguageRepository {
	this.hL7LanguageOnce.Do(func() {
		this.hL7Language = &hl7LanguageRepository{store: this.store}
	})

	return this.hL7Language
}

// ieeeNode mirrors one directory of the canonical package tree.
type ieeeNode struct {
	store

	iEEE2601Once sync.Once
	iEEE2601     *ieee2601Repository
}

// IEEE2601 returns the IEEE2601 operations.
func (this *ieeeNode) IEEE2601() *ieee2601Repository {
	this.iEEE2601Once.Do(func() {
		this.iEEE2601 = &ieee2601Repository{store: this.store}
	})

	return this.iEEE2601
}

// isoNode mirrors one directory of the canonical package tree.
type isoNode struct {
	store

	iSO3166Once sync.Once
	iSO3166     *iso3166Node

	iSO31662Once sync.Once
	iSO31662     *iso31662Node

	iSO639Once sync.Once
	iSO639     *iso639Node

	iSOIEC5218Once sync.Once
	iSOIEC5218     *isoIEC5218Node
}

// ISO3166 returns the ISO3166 operations.
func (this *isoNode) ISO3166() *iso3166Node {
	this.iSO3166Once.Do(func() {
		this.iSO3166 = &iso3166Node{store: this.store}
	})

	return this.iSO3166
}

// ISO31662 returns the ISO31662 operations.
func (this *isoNode) ISO31662() *iso31662Node {
	this.iSO31662Once.Do(func() {
		this.iSO31662 = &iso31662Node{store: this.store}
	})

	return this.iSO31662
}

// ISO639 returns the ISO639 operations.
func (this *isoNode) ISO639() *iso639Node {
	this.iSO639Once.Do(func() {
		this.iSO639 = &iso639Node{store: this.store}
	})

	return this.iSO639
}

// ISOIEC5218 returns the ISOIEC5218 operations.
func (this *isoNode) ISOIEC5218() *isoIEC5218Node {
	this.iSOIEC5218Once.Do(func() {
		this.iSOIEC5218 = &isoIEC5218Node{store: this.store}
	})

	return this.iSOIEC5218
}

// iso3166Node mirrors one directory of the canonical package tree.
var _ resolve.Resolver[id.ID, iso_3166.ISO3166] = (*iso3166Node)(nil)

type iso3166Node struct {
	store

	iSO3166Once sync.Once
	iSO3166     *iso3166Repository
}

// ISO3166 returns the ISO3166 operations.
func (this *iso3166Node) ISO3166() *iso3166Repository {
	this.iSO3166Once.Do(func() {
		this.iSO3166 = &iso3166Repository{store: this.store}
	})

	return this.iSO3166
}

// Save proxies the ISO3166 namespace.
func (this *iso3166Node) Save(ctx context.Context, value iso_3166.ISO3166) (iso_3166.ISO3166, error) {
	return this.ISO3166().Save(ctx, value)
}

// Get proxies the ISO3166 namespace.
func (this *iso3166Node) Get(ctx context.Context, key id.ID) (iso_3166.ISO3166, error) {
	return this.ISO3166().Get(ctx, key)
}

// Delete proxies the ISO3166 namespace.
func (this *iso3166Node) Delete(ctx context.Context, key id.ID) error {
	return this.ISO3166().Delete(ctx, key)
}

// Resolve proxies the ISO3166 namespace.
func (this *iso3166Node) Resolve(key id.ID) (iso_3166.ISO3166, error) {
	return this.ISO3166().Resolve(key)
}

// iso31662Node mirrors one directory of the canonical package tree.
var _ resolve.Resolver[id.ID, iso_3166_2.ISO31662] = (*iso31662Node)(nil)

type iso31662Node struct {
	store

	iSO31662Once sync.Once
	iSO31662     *iso31662Repository
}

// ISO31662 returns the ISO31662 operations.
func (this *iso31662Node) ISO31662() *iso31662Repository {
	this.iSO31662Once.Do(func() {
		this.iSO31662 = &iso31662Repository{store: this.store}
	})

	return this.iSO31662
}

// Save proxies the ISO31662 namespace.
func (this *iso31662Node) Save(ctx context.Context, value iso_3166_2.ISO31662) (iso_3166_2.ISO31662, error) {
	return this.ISO31662().Save(ctx, value)
}

// Get proxies the ISO31662 namespace.
func (this *iso31662Node) Get(ctx context.Context, key id.ID) (iso_3166_2.ISO31662, error) {
	return this.ISO31662().Get(ctx, key)
}

// Delete proxies the ISO31662 namespace.
func (this *iso31662Node) Delete(ctx context.Context, key id.ID) error {
	return this.ISO31662().Delete(ctx, key)
}

// Resolve proxies the ISO31662 namespace.
func (this *iso31662Node) Resolve(key id.ID) (iso_3166_2.ISO31662, error) {
	return this.ISO31662().Resolve(key)
}

// iso639Node mirrors one directory of the canonical package tree.
var _ resolve.Resolver[id.ID, iso_639.ISO639] = (*iso639Node)(nil)

type iso639Node struct {
	store

	iSO639Once sync.Once
	iSO639     *iso639Repository
}

// ISO639 returns the ISO639 operations.
func (this *iso639Node) ISO639() *iso639Repository {
	this.iSO639Once.Do(func() {
		this.iSO639 = &iso639Repository{store: this.store}
	})

	return this.iSO639
}

// Save proxies the ISO639 namespace.
func (this *iso639Node) Save(ctx context.Context, value iso_639.ISO639) (iso_639.ISO639, error) {
	return this.ISO639().Save(ctx, value)
}

// Get proxies the ISO639 namespace.
func (this *iso639Node) Get(ctx context.Context, key id.ID) (iso_639.ISO639, error) {
	return this.ISO639().Get(ctx, key)
}

// Delete proxies the ISO639 namespace.
func (this *iso639Node) Delete(ctx context.Context, key id.ID) error {
	return this.ISO639().Delete(ctx, key)
}

// Resolve proxies the ISO639 namespace.
func (this *iso639Node) Resolve(key id.ID) (iso_639.ISO639, error) {
	return this.ISO639().Resolve(key)
}

// isoIEC5218Node mirrors one directory of the canonical package tree.
var _ resolve.Resolver[id.ID, iso_iec_5218.ISOIEC5218] = (*isoIEC5218Node)(nil)

type isoIEC5218Node struct {
	store

	iSOIEC5218Once sync.Once
	iSOIEC5218     *isoIEC5218Repository
}

// ISOIEC5218 returns the ISOIEC5218 operations.
func (this *isoIEC5218Node) ISOIEC5218() *isoIEC5218Repository {
	this.iSOIEC5218Once.Do(func() {
		this.iSOIEC5218 = &isoIEC5218Repository{store: this.store}
	})

	return this.iSOIEC5218
}

// Save proxies the ISOIEC5218 namespace.
func (this *isoIEC5218Node) Save(ctx context.Context, value iso_iec_5218.ISOIEC5218) (iso_iec_5218.ISOIEC5218, error) {
	return this.ISOIEC5218().Save(ctx, value)
}

// Get proxies the ISOIEC5218 namespace.
func (this *isoIEC5218Node) Get(ctx context.Context, key id.ID) (iso_iec_5218.ISOIEC5218, error) {
	return this.ISOIEC5218().Get(ctx, key)
}

// Delete proxies the ISOIEC5218 namespace.
func (this *isoIEC5218Node) Delete(ctx context.Context, key id.ID) error {
	return this.ISOIEC5218().Delete(ctx, key)
}

// Resolve proxies the ISOIEC5218 namespace.
func (this *isoIEC5218Node) Resolve(key id.ID) (iso_iec_5218.ISOIEC5218, error) {
	return this.ISOIEC5218().Resolve(key)
}

// nistNode mirrors one directory of the canonical package tree.
type nistNode struct {
	store

	nISTHandbook44Once sync.Once
	nISTHandbook44     *nistHandbook44Repository
}

// NISTHandbook44 returns the NISTHandbook44 operations.
func (this *nistNode) NISTHandbook44() *nistHandbook44Repository {
	this.nISTHandbook44Once.Do(func() {
		this.nISTHandbook44 = &nistHandbook44Repository{store: this.store}
	})

	return this.nISTHandbook44
}

// ombNode mirrors one directory of the canonical package tree.
type ombNode struct {
	store

	oMBSPD15Once sync.Once
	oMBSPD15     *ombSPD15Repository
}

// OMBSPD15 returns the OMBSPD15 operations.
func (this *ombNode) OMBSPD15() *ombSPD15Repository {
	this.oMBSPD15Once.Do(func() {
		this.oMBSPD15 = &ombSPD15Repository{store: this.store}
	})

	return this.oMBSPD15
}

// ucumNode mirrors one directory of the canonical package tree.
var _ resolve.Resolver[id.ID, ucum.UCUM] = (*ucumNode)(nil)

type ucumNode struct {
	store

	uCUMOnce sync.Once
	uCUM     *ucumRepository
}

// UCUM returns the UCUM operations.
func (this *ucumNode) UCUM() *ucumRepository {
	this.uCUMOnce.Do(func() {
		this.uCUM = &ucumRepository{store: this.store}
	})

	return this.uCUM
}

// Save proxies the UCUM namespace.
func (this *ucumNode) Save(ctx context.Context, value ucum.UCUM) (ucum.UCUM, error) {
	return this.UCUM().Save(ctx, value)
}

// Get proxies the UCUM namespace.
func (this *ucumNode) Get(ctx context.Context, key id.ID) (ucum.UCUM, error) {
	return this.UCUM().Get(ctx, key)
}

// Delete proxies the UCUM namespace.
func (this *ucumNode) Delete(ctx context.Context, key id.ID) error {
	return this.UCUM().Delete(ctx, key)
}

// Resolve proxies the UCUM namespace.
func (this *ucumNode) Resolve(key id.ID) (ucum.UCUM, error) {
	return this.UCUM().Resolve(key)
}

// ukNode mirrors one directory of the canonical package tree.
type ukNode struct {
	store

	oNSEthnicGroup2021Once sync.Once
	oNSEthnicGroup2021     *onsEthnicGroup2021Repository

	uKWeightsAndMeasuresAct1985Once sync.Once
	uKWeightsAndMeasuresAct1985     *ukWeightsAndMeasuresAct1985Repository
}

// ONSEthnicGroup2021 returns the ONSEthnicGroup2021 operations.
func (this *ukNode) ONSEthnicGroup2021() *onsEthnicGroup2021Repository {
	this.oNSEthnicGroup2021Once.Do(func() {
		this.oNSEthnicGroup2021 = &onsEthnicGroup2021Repository{store: this.store}
	})

	return this.oNSEthnicGroup2021
}

// UKWeightsAndMeasuresAct1985 returns the UKWeightsAndMeasuresAct1985 operations.
func (this *ukNode) UKWeightsAndMeasuresAct1985() *ukWeightsAndMeasuresAct1985Repository {
	this.uKWeightsAndMeasuresAct1985Once.Do(func() {
		this.uKWeightsAndMeasuresAct1985 = &ukWeightsAndMeasuresAct1985Repository{store: this.store}
	})

	return this.uKWeightsAndMeasuresAct1985
}
