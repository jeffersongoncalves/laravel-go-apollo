// Package apollo is an Apollo.io API client for Laravel for Go: people and company search,
// person enrichment (single and bulk) and company enrichment.
package apollo

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	laravel "go.laravel.com"
	"go.laravel.com/httpclient"
)

// ArgumentError is a missing required argument; nothing was sent.
type ArgumentError struct{ Message string }

func (e *ArgumentError) Error() string { return "apollo: " + e.Message }

// APIError is a refused call: message, error or the first error's title, the HTTP status and the
// whole JSON body.
type APIError struct {
	Status  int
	Message string
	Body    map[string]any
}

func (e *APIError) Error() string { return "apollo: " + e.Message }

// Result is an API answer.
type Result = map[string]any

// Config holds the package settings.
type Config struct {
	// APIKey is APOLLO_API_KEY.
	APIKey string
	// DefaultPerPage is APOLLO_DEFAULT_PER_PAGE, the page size of searches, default 25.
	DefaultPerPage int
	// APIURL is APOLLO_API_URL, default https://api.apollo.io/api/v1.
	APIURL string
}

// DefaultConfig is the config without env vars.
func DefaultConfig() Config {
	return Config{DefaultPerPage: 25, APIURL: "https://api.apollo.io/api/v1"}
}

// PeopleSearch filters /mixed_people/search. Empty fields aren't sent; Page 0 is 1, PerPage 0
// is DefaultPerPage.
type PeopleSearch struct {
	Page, PerPage int
	Titles        []string
	Locations     []string
	Seniorities   []string
	// EmployeeRanges like "1,10", "11,50".
	EmployeeRanges []string
	Keywords       string
}

// CompanySearch filters /mixed_companies/search.
type CompanySearch struct {
	Page, PerPage  int
	Locations      []string
	EmployeeRanges []string
	Keywords       string
}

// PersonMatch is who to enrich (/people/match): Email, LinkedInURL, or FirstName + Domain.
type PersonMatch struct {
	Email, FirstName, LastName, Domain, LinkedInURL string
}

// Apollo is the API client.
type Apollo struct {
	configure []func(cfg *Config)
	config    Config
}

// New returns the package. configure runs after the env vars.
func New(configure ...func(cfg *Config)) *Apollo {
	cfg := DefaultConfig()
	for _, c := range configure {
		c(&cfg)
	}
	return &Apollo{configure: configure, config: cfg}
}

// WithConfig returns a client for cfg (for use without registering the package).
func WithConfig(cfg Config) *Apollo { return &Apollo{config: cfg} }

// Register reads APOLLO_*.
func (a *Apollo) Register(app *laravel.Registrar) error {
	env := app.Env()
	cfg := DefaultConfig()
	cfg.APIKey = env.String("APOLLO_API_KEY", "")
	cfg.DefaultPerPage = env.Int("APOLLO_DEFAULT_PER_PAGE", cfg.DefaultPerPage)
	cfg.APIURL = env.String("APOLLO_API_URL", cfg.APIURL)
	for _, c := range a.configure {
		c(&cfg)
	}
	a.config = cfg
	app.Services(a)
	return nil
}

// From resolves the registered service.
func From(ctx context.Context) *Apollo { return laravel.ServicesOf[*Apollo](ctx) }

// Post calls any endpoint; the key goes in the body (api_key) and the X-Api-Key header.
func (a *Apollo) Post(ctx context.Context, path string, body map[string]any) (Result, error) {
	payload := map[string]any{"api_key": a.config.APIKey}
	for k, v := range body {
		payload[k] = v
	}
	res, err := httpclient.BaseURL(strings.TrimRight(a.config.APIURL, "/")).
		AcceptJSON().
		Header("X-Api-Key", a.config.APIKey).
		JSON(payload).
		Post(ctx, path)
	if err != nil {
		return nil, err
	}
	var out Result
	_ = json.Unmarshal(res.Body, &out)
	if res.Failed() {
		e := &APIError{Status: res.Status, Message: fmt.Sprintf("Apollo API error (HTTP %d).", res.Status), Body: out}
		if m, ok := out["message"].(string); ok {
			e.Message = m
		} else if m, ok := out["error"].(string); ok {
			e.Message = m
		} else if errs, ok := out["errors"].([]any); ok && len(errs) > 0 {
			if first, ok := errs[0].(map[string]any); ok {
				if title, ok := first["title"].(string); ok {
					e.Message = title
				}
			}
		}
		return nil, e
	}
	return out, nil
}

func (a *Apollo) paging(page, perPage int) map[string]any {
	if page == 0 {
		page = 1
	}
	if perPage == 0 {
		perPage = a.config.DefaultPerPage
	}
	return map[string]any{"page": page, "per_page": perPage}
}

func putList(body map[string]any, key string, values []string) {
	if len(values) > 0 {
		body[key] = values
	}
}

func putText(body map[string]any, key, value string) {
	if value != "" {
		body[key] = value
	}
}

// SearchPeople searches people.
func (a *Apollo) SearchPeople(ctx context.Context, f PeopleSearch) (Result, error) {
	body := a.paging(f.Page, f.PerPage)
	putList(body, "person_titles", f.Titles)
	putList(body, "person_locations", f.Locations)
	putList(body, "person_seniorities", f.Seniorities)
	putList(body, "organization_num_employees_ranges", f.EmployeeRanges)
	putText(body, "q_keywords", f.Keywords)
	return a.Post(ctx, "/mixed_people/search", body)
}

// EnrichPerson enriches one person.
func (a *Apollo) EnrichPerson(ctx context.Context, p PersonMatch) (Result, error) {
	if p.Email == "" && p.LinkedInURL == "" && (p.FirstName == "" || p.Domain == "") {
		return nil, &ArgumentError{Message: `Provide "email", "linkedin_url", or both "first_name" and "domain".`}
	}
	body := map[string]any{}
	putText(body, "email", p.Email)
	putText(body, "first_name", p.FirstName)
	putText(body, "last_name", p.LastName)
	putText(body, "domain", p.Domain)
	putText(body, "linkedin_url", p.LinkedInURL)
	return a.Post(ctx, "/people/match", body)
}

// BulkEnrichPeople enriches up to 10 people by email (/people/bulk_match).
func (a *Apollo) BulkEnrichPeople(ctx context.Context, emails ...string) (Result, error) {
	if len(emails) == 0 {
		return nil, &ArgumentError{Message: `The "emails" array must not be empty.`}
	}
	details := make([]map[string]string, len(emails))
	for i, email := range emails {
		details[i] = map[string]string{"email": strings.TrimSpace(email)}
	}
	return a.Post(ctx, "/people/bulk_match", map[string]any{"details": details})
}

// SearchCompanies searches companies.
func (a *Apollo) SearchCompanies(ctx context.Context, f CompanySearch) (Result, error) {
	body := a.paging(f.Page, f.PerPage)
	putList(body, "organization_locations", f.Locations)
	putList(body, "organization_num_employees_ranges", f.EmployeeRanges)
	putText(body, "q_keywords", f.Keywords)
	return a.Post(ctx, "/mixed_companies/search", body)
}

// EnrichCompany enriches a company by domain.
func (a *Apollo) EnrichCompany(ctx context.Context, domain string) (Result, error) {
	if domain == "" {
		return nil, &ArgumentError{Message: `The "domain" argument must not be empty.`}
	}
	return a.Post(ctx, "/organizations/enrich", map[string]any{"domain": domain})
}
