![Laravel Go Apollo](banners/laravel-go-apollo.png)

# Laravel Go Apollo

[![Release](https://img.shields.io/github/v/release/jeffersongoncalves/laravel-go-apollo?style=flat-square)](https://github.com/jeffersongoncalves/laravel-go-apollo/releases)
[![Tests](https://img.shields.io/github/actions/workflow/status/jeffersongoncalves/laravel-go-apollo/tests.yml?branch=main&label=tests&style=flat-square)](https://github.com/jeffersongoncalves/laravel-go-apollo/actions/workflows/tests.yml)
[![License](https://img.shields.io/github/license/jeffersongoncalves/laravel-go-apollo?style=flat-square)](LICENSE.md)

Apollo.io API client for [Laravel for Go](https://go.laravel.com): people and company search, person enrichment (single and bulk) and company enrichment.

Go port of [jeffersongoncalves/laravel-apollo](https://github.com/jeffersongoncalves/laravel-apollo). A refused call is a `*apollo.APIError` (the body's `message`, `error` or first error `title`, the status and the whole body); a missing required argument is a `*apollo.ArgumentError` and sends nothing.

> Laravel for Go is in beta (0.x). This module follows it and may break with it until 1.0.

## Installation

```bash
go get github.com/jeffersongoncalves/laravel-go-apollo
```

```go
import "github.com/jeffersongoncalves/laravel-go-apollo"

laravel.Options{
	Packages: []laravel.Package{apollo.New()},
}
```

## Configuration

| Env | Default | Meaning |
|---|---|---|
| `APOLLO_API_KEY` | | Sent as `api_key` in the body and `X-Api-Key` |
| `APOLLO_DEFAULT_PER_PAGE` | `25` | Page size of searches |
| `APOLLO_API_URL` | `https://api.apollo.io/api/v1` | API base URL |

## Usage

Empty filter fields aren't sent; `Page` 0 is page 1 and `PerPage` 0 is the configured page size.

```go
a := apollo.From(r)

people, err := a.SearchPeople(r, apollo.PeopleSearch{
	Titles:         []string{"CTO", "VP Engineering"},
	EmployeeRanges: []string{"11,50"},
})
companies, err := a.SearchCompanies(r, apollo.CompanySearch{Keywords: "fintech"})

// Email, LinkedInURL, or FirstName + Domain
person, err := a.EnrichPerson(r, apollo.PersonMatch{FirstName: "Ann", Domain: "acme.com"})
a.BulkEnrichPeople(r, "a@acme.com", "b@acme.com") // up to 10
company, err := a.EnrichCompany(r, "acme.com")

// Anything else
result, err := a.Post(r, "/contacts/search", map[string]any{"q_keywords": "ann"})
```

## Testing

```bash
go test ./...
```

## License

The MIT License (MIT). See [LICENSE](LICENSE.md).
