package readinglist

import (
	"strings"
	"testing"
)

// TestCBLParse verifies standard ComicRack list attributes
// and the preservation of explicit reading order.
func TestCBLParse(t *testing.T) {
	source := `
<ReadingList>
  <Name>Example Crossover</Name>
  <Description>Example reading order</Description>
  <Books>
    <Book Series="Example A" Number="10" Volume="2016" Year="2017">
      <Database Name="cv" Series="123" Issue="456"/>
    </Book>
    <Book Series="Example B" Number="2" Volume="1" Year="2018"/>
  </Books>
</ReadingList>`

	result, err := ParseCBL(strings.NewReader(source))

	if err != nil {
		t.Fatal(err)
	}

	if result.Name != "Example Crossover" ||
		len(result.Entries) != 2 {
		t.Fatalf("Unexpected reading list: %+v", result)
	}

	first := result.Entries[0]
	second := result.Entries[1]

	if first.Position != 1 ||
		second.Position != 2 ||
		first.Comic.Number != "10" ||
		second.Comic.Number != "2" {
		t.Fatal("Reading order changed")
	}

	if first.Comic.StartYear == nil ||
		*first.Comic.StartYear != 2016 ||
		first.Comic.RunVolume != nil {
		t.Fatal("Series start year incorrectly interpreted")
	}

	if second.Comic.RunVolume == nil ||
		*second.Comic.RunVolume != 1 {
		t.Fatal("Numeric volume was not preserved")
	}

	if len(first.Databases) != 1 ||
		first.Databases[0].IssueID != "456" {
		t.Fatal("External comic identity lost")
	}

	if first.Comic.NumberKind != "unknown" {
		t.Fatal("Unverified issue kind invented")
	}
}

// TestCBLUnknownDates verifies missing and invalid dates
// are not replaced with invented publication information.
func TestCBLUnknownDates(t *testing.T) {
	source := `
<ReadingList>
  <Name>Example</Name>
  <Books>
    <Book Series="Example" Number="1" Volume="-1" Year="-1"/>
  </Books>
</ReadingList>`

	result, err := ParseCBL(strings.NewReader(source))

	if err != nil {
		t.Fatal(err)
	}

	comic := result.Entries[0].Comic

	if comic.StartYear != nil ||
		comic.RunVolume != nil ||
		comic.PublicationYear != nil {
		t.Fatal("Unknown dates were invented")
	}
}

// TestCBLRepeatedComic verifies that intentional repeated
// issues retain their distinct reading-list positions.
func TestCBLRepeatedComic(t *testing.T) {
	source := `
<ReadingList>
  <Name>Example</Name>
  <Books>
    <Book Series="Example" Number="1"/>
    <Book Series="Example" Number="1"/>
  </Books>
</ReadingList>`

	result, err := ParseCBL(strings.NewReader(source))

	if err != nil {
		t.Fatal(err)
	}

	if len(result.Entries) != 2 {
		t.Fatal("Repeated reading position discarded")
	}
}

// TestCBLInvalid verifies malformed and unsafe documents
// cannot produce reading-list data.
func TestCBLInvalid(t *testing.T) {
	cases := map[string]string{
		"WrongRoot":     `<Other/>`,
		"EmptyList":     `<ReadingList><Name>Example</Name></ReadingList>`,
		"MissingName":   `<ReadingList><Books><Book Series="A" Number="1"/></Books></ReadingList>`,
		"MissingNumber": `<ReadingList><Name>A</Name><Books><Book Series="A"/></Books></ReadingList>`,
		"Malformed":     `<ReadingList><Name>A</ReadingList>`,
		"MultipleRoots": `<ReadingList/><ReadingList/>`,
		"DTD":           `<!DOCTYPE ReadingList [<!ENTITY test SYSTEM "file:///secret">]><ReadingList/>`,
		"TrailingText":  `<ReadingList/>invalid`,
	}

	for name, source := range cases {
		t.Run(name, func(t *testing.T) {
			if _, err := ParseCBL(
				strings.NewReader(source),
			); err == nil {
				t.Fatal("Invalid CBL accepted")
			}
		})
	}
}

// TestCBLSizeLimit verifies oversized files are rejected.
func TestCBLSizeLimit(t *testing.T) {
	source := strings.Repeat("x", MaxCBLBytes+1)

	if _, err := ParseCBL(
		strings.NewReader(source),
	); err == nil {
		t.Fatal("Oversized CBL accepted")
	}
}

// TestCBLDepthLimit verifies deeply nested XML is rejected.
func TestCBLDepthLimit(t *testing.T) {
	source := "<ReadingList>" +
		strings.Repeat("<Nested>", 40) +
		strings.Repeat("</Nested>", 40) +
		"</ReadingList>"

	if _, err := ParseCBL(
		strings.NewReader(source),
	); err == nil {
		t.Fatal("Excessive XML nesting accepted")
	}
}
