package apollo_test

import (
	"encoding/json"
	"errors"
	"reflect"
	"testing"

	laravel "go.laravel.com"
	"go.laravel.com/httpclienttest"
	"go.laravel.com/laraveltest"

	"github.com/jeffersongoncalves/laravel-go-apollo"
)

func newApp(t *testing.T) (*laraveltest.Client, *httpclienttest.Fake) {
	t.Helper()
	client := laraveltest.New(t, laravel.Options{Packages: []laravel.Package{apollo.New()}}, laraveltest.Env(map[string]string{
		"APOLLO_API_KEY": "key",
	}))
	return client, httpclienttest.New(client)
}

func sameJSON(got []byte, want string) bool {
	var a, b any
	return json.Unmarshal(got, &a) == nil && json.Unmarshal([]byte(want), &b) == nil && reflect.DeepEqual(a, b)
}

func TestSearchesAndEnriches(t *testing.T) {
	client, fake := newApp(t)
	fake.Respond("*", httpclienttest.JSON(map[string]any{"people": []any{}}))
	ctx := client.Context()
	a := apollo.From(ctx)
	if _, err := a.SearchPeople(ctx, apollo.PeopleSearch{Titles: []string{"CTO", "VP Engineering"}, EmployeeRanges: []string{"11,50"}}); err != nil {
		t.Fatal(err)
	}
	if _, err := a.EnrichPerson(ctx, apollo.PersonMatch{FirstName: "Ann", Domain: "acme.com"}); err != nil {
		t.Fatal(err)
	}
	if _, err := a.BulkEnrichPeople(ctx, " a@acme.com "); err != nil {
		t.Fatal(err)
	}

	sent := fake.Sent()
	if sent[0].URL != "https://api.apollo.io/api/v1/mixed_people/search" || sent[0].Header.Get("X-Api-Key") != "key" {
		t.Errorf("search = %s %v", sent[0].URL, sent[0].Header)
	}
	if !sameJSON(sent[0].Body, `{"api_key":"key","page":1,"per_page":25,"person_titles":["CTO","VP Engineering"],"organization_num_employees_ranges":["11,50"]}`) {
		t.Errorf("search body = %s", sent[0].Body)
	}
	if !sameJSON(sent[1].Body, `{"api_key":"key","first_name":"Ann","domain":"acme.com"}`) {
		t.Errorf("match body = %s", sent[1].Body)
	}
	if !sameJSON(sent[2].Body, `{"api_key":"key","details":[{"email":"a@acme.com"}]}`) {
		t.Errorf("bulk body = %s", sent[2].Body)
	}
}

func TestErrors(t *testing.T) {
	client, fake := newApp(t)
	fake.Respond("*", httpclienttest.JSON(map[string]any{"error": "Invalid access credentials."}).WithStatus(401))
	ctx := client.Context()
	a := apollo.From(ctx)
	var arg *apollo.ArgumentError
	if _, err := a.EnrichPerson(ctx, apollo.PersonMatch{FirstName: "Ann"}); !errors.As(err, &arg) {
		t.Errorf("first name only = %v", err)
	}
	if _, err := a.EnrichCompany(ctx, ""); !errors.As(err, &arg) {
		t.Errorf("no domain = %v", err)
	}
	if _, err := a.BulkEnrichPeople(ctx); !errors.As(err, &arg) {
		t.Errorf("no emails = %v", err)
	}
	var apiErr *apollo.APIError
	if _, err := a.EnrichCompany(ctx, "acme.com"); !errors.As(err, &apiErr) || apiErr.Status != 401 || apiErr.Message != "Invalid access credentials." {
		t.Errorf("enrich = %v", err)
	}
	if len(fake.Sent()) != 1 {
		t.Errorf("sent %d requests, want 1", len(fake.Sent()))
	}
}
