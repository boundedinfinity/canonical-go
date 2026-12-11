package meeting_test

import (
	"encoding/json"
	"github.com/boundedinfinity/canonical-go/lang/go/resolve"
	"strings"
	"testing"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/address/email-address"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/address/mailing-address"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/id"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/label"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/language"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/location/url"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/measurement/time"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/meeting"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/person"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/person/name"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/util/description"
	"github.com/boundedinfinity/go-commoner/functional/optioner"
	"github.com/stretchr/testify/assert"
)

func organizer() person.Person {
	category := name.MustNewNameCategory("Legal", "")
	categorized := name.MustNewCategorizedName(name.MustNew(nil, "Mary", nil, "Smith", nil, nil), category, optioner.None[time.DateTimeRange]())

	return person.MustNew(
		[]name.CategorizedName{categorized},
		optioner.None[int](), optioner.None[person.Sex](), optioner.None[person.Ethnicity](),
		optioner.None[[]time.CategorizedDate](), optioner.None[person.BodyMeasurement](),
		optioner.None[[]language.Language](), optioner.None[int](),
		optioner.None[[]email_address.EmailAddress](), optioner.None[int](),
		optioner.None[[]mailing_address.MailingAddress](), optioner.None[int](),
		optioner.None[description.Description](), optioner.None[[]label.Label](),
	)
}

func when() time.DateTimeRange {
	return time.MustNewDateTimeRange(
		time.MustParseDateTime("2026-12-02T14:30:00Z"),
		time.MustParseDateTime("2026-12-02T15:30:00Z"),
	)
}

func Test_Meeting_Validate(t *testing.T) {
	p := organizer()

	valid := meeting.MustNew(when(), []person.Person{p}, nil, nil, optioner.None[string](), optioner.None[url.URL](), optioner.None[description.Description]())
	assert.NoError(t, valid.Validate())

	bad := meeting.Meeting{Id: id.Random(), Time: when()}
	assert.ErrorIs(t, bad.Validate(), meeting.ErrOrganizers)

	dup := valid
	dup.Organizers = []person.Person{p, p}
	assert.ErrorIs(t, dup.Validate(), meeting.ErrOrganizers)

	badLocation := valid
	badLocation.Location = optioner.Some(strings.Repeat("a", 101))
	assert.ErrorIs(t, badLocation.Validate(), meeting.ErrLocation)

	badURL := valid
	badURL.URL = optioner.Some(url.URL("nope"))
	assert.ErrorIs(t, badURL.Validate(), meeting.ErrURL)
}

func Test_Meeting_Duration_JSON_DTO(t *testing.T) {
	p := organizer()
	link := optioner.Some(url.MustParse("https://example.com/meet"))
	actual := meeting.MustNew(when(), []person.Person{p}, nil, nil, optioner.Some("Room 4B"), link, optioner.None[description.Description]())

	assert.NoError(t, actual.Duration().Validate())
	assert.Contains(t, actual.Duration().String(), "PT1H")

	raw, err := json.Marshal(actual)
	assert.NoError(t, err)

	var decoded meeting.Meeting
	assert.NoError(t, json.Unmarshal(raw, &decoded))
	assert.Equal(t, actual, decoded)

	dto := actual.ToDto()
	assert.Equal(t, []id.ID{p.Id}, dto.Organizers)

	people := resolve.Func[id.ID, person.Person](func(id.ID) (person.Person, error) { return p, nil })
	model, err := dto.ToModel(people)
	assert.NoError(t, err)
	assert.Equal(t, actual, model)

	_, err = dto.ToModel(nil)
	assert.ErrorIs(t, err, resolve.ErrResolve)
}
